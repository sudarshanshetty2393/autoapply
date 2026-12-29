// Package account gives users a copy of their data and deletes their account.
package account

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"path"
	"strings"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/roleenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/storage"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

const (
	MsgNoUser    = "account not found"
	MsgWrongMail = "Type your own email address to confirm."
	MsgLastAdmin = "You're the only admin. Make someone else an admin first."

	readme = "This is what JobStride keeps about you.\n\n" +
		"data/   one file per kind of data (JSON)\n" +
		"files/  your resumes (PDF)\n\n" +
		"Sign-in secrets are left out.\n"
)

type AccountService interface {
	// Export writes a zip with everything kept about the user
	Export(ctx context.Context, userId string, w io.Writer) error
	// Delete removes the account at once; its files go right after
	Delete(ctx context.Context, userId string, email string) httperror.AppError
	// DeleteFiles removes stored files of deleted accounts (job)
	DeleteFiles(ctx context.Context, keys []string) httperror.AppError
}

type accountService struct {
	repo     repository.Repository
	files    storage.FileStorage
	jobQueue queue.JobQueue
}

func NewAccountService(repo repository.Repository, files storage.FileStorage, jobQueue queue.JobQueue) AccountService {
	return &accountService{repo: repo, files: files, jobQueue: jobQueue}
}

func (s *accountService) Export(ctx context.Context, userId string, w io.Writer) error {
	z := zip.NewWriter(w)
	if err := write(z, "README.txt", readme); err != nil {
		return err
	}
	user, appErr := s.repo.UserRepository.GetById(ctx, userId, nil)
	if appErr != nil || user == nil {
		return fmt.Errorf("reading the user failed")
	}
	me := fmt.Sprintf("{\"email\": %q, \"name\": %q, \"joined\": %q}\n", user.Email, deref(user.Name), user.CreatedAt.Format("2006-01-02"))
	if err := write(z, "data/account.json", me); err != nil {
		return err
	}
	for _, t := range repository.OwnedTables {
		if err := s.table(ctx, z, t, userId); err != nil {
			return fmt.Errorf("copying %s: %w", t.Name, err)
		}
	}
	files, appErr := s.repo.AccountRepository.Files(ctx, userId, nil)
	if appErr != nil {
		return fmt.Errorf("%s", appErr.Message)
	}
	missing := []string{}
	for i, f := range files {
		if f.Name == "" {
			continue
		}
		name := fmt.Sprintf("files/%02d-%s", i+1, path.Base(strings.ReplaceAll(f.Name, `\`, "/")))
		if err := s.file(ctx, z, f.Key, name); err != nil {
			logger.GetLogger().WarnCtx(ctx, "a file is missing from the copy of user %s: %v", userId, err)
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		note := "These files could not be read just now. Try again later:\n" + strings.Join(missing, "\n") + "\n"
		if err := write(z, "files/MISSING.txt", note); err != nil {
			return err
		}
	}

	return z.Close()
}

func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}

func write(z *zip.Writer, name string, text string) error {
	f, err := z.Create(name)
	if err != nil {
		return err
	}
	_, err = io.WriteString(f, text)

	return err
}

// table writes a user's rows one at a time, so a long history isn't held in memory.
func (s *accountService) table(ctx context.Context, z *zip.Writer, t repository.OwnedTable, userId string) error {
	f, err := z.Create("data/" + t.Name + ".json")
	if err != nil {
		return err
	}
	before := "[\n"
	err = s.repo.AccountRepository.Rows(ctx, t, userId, func(row []byte) error {
		if _, err := io.WriteString(f, before); err != nil {
			return err
		}
		before = ",\n"
		_, err := f.Write(row)
		return err
	})
	if err != nil {
		return err
	}
	if before == "[\n" {
		_, err = io.WriteString(f, "[]\n")
	} else {
		_, err = io.WriteString(f, "\n]\n")
	}

	return err
}

func (s *accountService) file(ctx context.Context, z *zip.Writer, key string, name string) error {
	obj, appErr := s.files.Get(ctx, key)
	if appErr != nil {
		return fmt.Errorf("%s", appErr.Message)
	}
	defer func() { _ = obj.Body.Close() }()
	f, err := z.Create(name)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, obj.Body)

	return err
}

func (s *accountService) Delete(ctx context.Context, userId string, email string) httperror.AppError {
	err := s.repo.Transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		user, err := s.repo.UserRepository.GetById(ctx, userId, tx)
		if err != nil {
			return err
		}
		if user == nil {
			return httperror.NewHTTPError(httperror.NOT_FOUND, MsgNoUser)
		}
		if !strings.EqualFold(strings.TrimSpace(email), user.Email) {
			return httperror.NewHTTPError(httperror.BAD_REQUEST, MsgWrongMail)
		}
		if err := s.notLastAdmin(ctx, *user, tx); err != nil {
			return err
		}
		files, err := s.repo.AccountRepository.Files(ctx, userId, tx)
		if err != nil {
			return err
		}
		if err := s.repo.AccountRepository.Delete(ctx, *user, tx); err != nil {
			return err
		}
		if len(files) == 0 {
			return nil
		}
		keys := make([]string, 0, len(files))
		for _, f := range files {
			keys = append(keys, f.Key)
		}
		return s.jobQueue.Enqueue(ctx, queue.DeleteFilesArgs{Keys: keys}, nil, tx)
	})
	if err == nil {
		logger.GetLogger().InfoCtx(ctx, "account %s deleted by its user", userId)
	}

	return err
}

func (s *accountService) notLastAdmin(ctx context.Context, user entity.User, tx *gorm.DB) httperror.AppError {
	if user.Role != roleenum.ADMIN {
		return nil
	}
	admins, err := s.repo.UserRepository.CountActiveAdmins(ctx, tx)
	if err != nil {
		return err
	}
	if admins <= 1 {
		return httperror.NewHTTPError(httperror.CONFLICT, MsgLastAdmin)
	}

	return nil
}

func (s *accountService) DeleteFiles(ctx context.Context, keys []string) httperror.AppError {
	var last httperror.AppError
	for _, key := range keys { // a file that is gone already isn't an error, so trying all again is fine
		if err := s.files.Delete(ctx, key); err != nil {
			last = err
		}
	}

	return last
}
