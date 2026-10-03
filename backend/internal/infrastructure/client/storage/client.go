package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

// FileObject is a stored file opened for reading. The caller must close Body.
type FileObject struct {
	Body        io.ReadCloser
	SizeBytes   int64
	ContentType string
}

// FileStorage stores files by key. The R2 implementation is used in the app;
// storagetest.MemoryStorage is used in tests.
type FileStorage interface {
	IsConfigured() bool
	Put(ctx context.Context, key string, contentType string, data []byte) httperror.AppError
	Get(ctx context.Context, key string) (FileObject, httperror.AppError)
	Delete(ctx context.Context, key string) httperror.AppError
}

type r2Storage struct {
	client  *s3.Client
	bucket  string
	timeout time.Duration
	ready   bool
}

// NewR2Storage builds a Cloudflare R2 client (S3 API). Missing credentials give a
// storage that reports IsConfigured() == false and refuses every call with 503.
func NewR2Storage(cfg config.StorageConfig) FileStorage {
	ready := cfg.R2AccountId != "" && cfg.R2AccessKeyId != "" && cfg.R2SecretAccessKey != "" && cfg.R2Bucket != ""

	endpoint := cfg.R2Endpoint
	if endpoint == "" {
		endpoint = fmt.Sprintf("https://%s.r2.cloudflarestorage.com", cfg.R2AccountId)
	}

	client := s3.New(s3.Options{
		Region:       "auto",
		BaseEndpoint: aws.String(endpoint),
		Credentials:  credentials.NewStaticCredentialsProvider(cfg.R2AccessKeyId, cfg.R2SecretAccessKey, ""),
		UsePathStyle: true,
	})

	return &r2Storage{
		client:  client,
		bucket:  cfg.R2Bucket,
		timeout: time.Duration(cfg.TimeoutSeconds) * time.Second,
		ready:   ready,
	}
}

func (r *r2Storage) IsConfigured() bool {
	return r.ready
}

func (r *r2Storage) Put(ctx context.Context, key string, contentType string, data []byte) httperror.AppError {
	if !r.ready {
		return notConfigured()
	}

	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	_, err := r.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(r.bucket),
		Key:           aws.String(key),
		Body:          bytes.NewReader(data),
		ContentType:   aws.String(contentType),
		ContentLength: aws.Int64(int64(len(data))),
	})
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "r2 put %s failed: %v", key, err)
		return httperror.NewHTTPError(httperror.BAD_GATEWAY, "file storage is unavailable, try again")
	}

	return nil
}

func (r *r2Storage) Get(ctx context.Context, key string) (FileObject, httperror.AppError) {
	if !r.ready {
		return FileObject{}, notConfigured()
	}

	out, err := r.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(r.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		var noKey *types.NoSuchKey
		if errors.As(err, &noKey) {
			return FileObject{}, httperror.NewHTTPError(httperror.NOT_FOUND, "file not found")
		}

		logger.GetLogger().ErrorCtx(ctx, "r2 get %s failed: %v", key, err)

		return FileObject{}, httperror.NewHTTPError(httperror.BAD_GATEWAY, "file storage is unavailable, try again")
	}

	return FileObject{
		Body:        out.Body,
		SizeBytes:   aws.ToInt64(out.ContentLength),
		ContentType: aws.ToString(out.ContentType),
	}, nil
}

func (r *r2Storage) Delete(ctx context.Context, key string) httperror.AppError {
	if !r.ready {
		return notConfigured()
	}

	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	if _, err := r.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(r.bucket),
		Key:    aws.String(key),
	}); err != nil {
		logger.GetLogger().ErrorCtx(ctx, "r2 delete %s failed: %v", key, err)
		return httperror.NewHTTPError(httperror.BAD_GATEWAY, "file storage is unavailable, try again")
	}

	return nil
}

func notConfigured() httperror.AppError {
	return httperror.NewHTTPError(httperror.SERVICE_UNAVAILABLE, "file storage is not configured")
}
