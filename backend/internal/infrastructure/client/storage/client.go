package storage

import (
	"bytes"
	"context"
	"errors"
	"io"
	"regexp"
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

// FileStorage stores files by key. The S3 implementation (Backblaze B2) is used in the app;
// storagetest.MemoryStorage is used in tests.
type FileStorage interface {
	IsConfigured() bool
	Put(ctx context.Context, key string, contentType string, data []byte) httperror.AppError
	Get(ctx context.Context, key string) (FileObject, httperror.AppError)
	Delete(ctx context.Context, key string) httperror.AppError
}

type s3Storage struct {
	client  *s3.Client
	bucket  string
	timeout time.Duration
	ready   bool
}

const defaultRegion = "us-east-1"

// b2Region reads the region from a Backblaze endpoint (https://s3.<region>.backblazeb2.com).
var b2Region = regexp.MustCompile(`^https?://s3\.([a-z0-9-]+)\.backblazeb2\.com`)

// NewS3Storage builds a client for S3-compatible storage (Backblaze B2). Missing settings give a
// storage that reports IsConfigured() == false and refuses every call with 503.
func NewS3Storage(cfg config.StorageConfig) FileStorage {
	ready := cfg.Endpoint != "" && cfg.AccessKeyId != "" && cfg.SecretAccessKey != "" && cfg.Bucket != ""

	region := cfg.Region
	if region == "" {
		region = defaultRegion
		if m := b2Region.FindStringSubmatch(cfg.Endpoint); m != nil {
			region = m[1]
		}
	}

	client := s3.New(s3.Options{
		Region:       region,
		BaseEndpoint: aws.String(cfg.Endpoint),
		Credentials:  credentials.NewStaticCredentialsProvider(cfg.AccessKeyId, cfg.SecretAccessKey, ""),
		UsePathStyle: true,
		// send checksums only when the API requires them; not every S3-compatible store accepts the new headers
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
	})

	return &s3Storage{
		client:  client,
		bucket:  cfg.Bucket,
		timeout: time.Duration(cfg.TimeoutSeconds) * time.Second,
		ready:   ready,
	}
}

func (r *s3Storage) IsConfigured() bool {
	return r.ready
}

func (r *s3Storage) Put(ctx context.Context, key string, contentType string, data []byte) httperror.AppError {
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

func (r *s3Storage) Get(ctx context.Context, key string) (FileObject, httperror.AppError) {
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

func (r *s3Storage) Delete(ctx context.Context, key string) httperror.AppError {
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
