package scripts

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/storage"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/errorreport"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

const (
	dumpMagic       = "PGDMP" // every pg_dump custom-format file starts with it
	dumpContentType = "application/octet-stream"
	latestName      = "latest"
	megabyte        = 1 << 20
)

// Backup handles the database backup commands run by deploy/backup.sh:
//
//	backup save <file>          stores a pg_dump custom-format file as <prefix><date-time>.dump, then points <prefix>latest at it
//	backup fetch <key|latest> <file>  writes a stored dump to file (for the restore check, or a real restore)
//	backup fail <reason>        reports a failed backup to Sentry
func Backup(args []string) {
	if len(args) < 2 || !slices.Contains([]string{"save", "fetch", "fail"}, args[0]) ||
		(args[0] == "save" && len(args) != 2) || (args[0] == "fetch" && len(args) != 3) {
		fmt.Println("usage: backup save <file> | backup fetch <key|latest> <file> | backup fail <reason>")
		os.Exit(1)
	}

	c, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Could not load config: %v", err)
	}
	logger.InitLogger()

	flush := errorreport.Init(c, "backup")
	err = runBackup(c, args)
	if err != nil {
		// the calling script stops on a non-zero exit; Sentry tells you by email
		logger.GetLogger().Errorf("backup: %v", err)
		errorreport.CaptureMessage(context.Background(), "database backup: "+err.Error(), map[string]string{"component": "backup"})
	}
	flush()

	if err != nil {
		os.Exit(1)
	}
}

func runBackup(c *config.Config, args []string) error {
	if args[0] == "fail" {
		return errors.New(strings.Join(args[1:], " "))
	}

	storageCfg := c.Storage
	storageCfg.TimeoutSeconds = c.Backup.TimeoutSeconds
	store := storage.NewS3Storage(storageCfg)
	if !store.IsConfigured() {
		return errors.New("file storage is not configured (STORAGE_*)")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(c.Backup.TimeoutSeconds)*time.Second)
	defer cancel()

	if args[0] == "save" {
		data, err := os.ReadFile(args[1])
		if err != nil {
			return fmt.Errorf("saving the backup failed: %w", err)
		}
		key, err := saveDump(ctx, store, c.Backup.Prefix, data, int64(c.Backup.MaxMB)*megabyte, time.Now())
		if err != nil {
			return fmt.Errorf("saving the backup failed: %w", err)
		}
		logger.GetLogger().Infof("backup saved: %s (%d MB)", key, len(data)/megabyte)

		return nil
	}

	out, err := os.Create(args[2])
	if err != nil {
		return fmt.Errorf("fetching the backup failed: %w", err)
	}
	key, err := fetchDump(ctx, store, c.Backup.Prefix, args[1], out)
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("fetching the backup failed: %w", err)
	}
	logger.GetLogger().Infof("backup fetched: %s", key)

	return nil
}

// dumpKey names a dump by the time it was taken (UTC), so names sort by age.
func dumpKey(prefix string, now time.Time) string {
	return prefix + now.UTC().Format("2006-01-02-1504") + ".dump"
}

// checkDump refuses anything that isn't a whole-looking pg_dump file: empty, foreign, or over the size limit.
func checkDump(data []byte, maxBytes int64) error {
	if len(data) == 0 {
		return errors.New("the dump is empty")
	}
	if !bytes.HasPrefix(data, []byte(dumpMagic)) {
		return errors.New("the file is not a pg_dump custom-format dump")
	}
	if int64(len(data)) > maxBytes {
		return fmt.Errorf("the dump is %d MB, over the %d MB limit (BACKUP_MAXMB)", len(data)/megabyte, maxBytes/megabyte)
	}

	return nil
}

// saveDump stores the dump, then points <prefix>latest at it; latest moves only once the dump itself is stored.
func saveDump(
	ctx context.Context, store storage.FileStorage, prefix string, data []byte, maxBytes int64, now time.Time,
) (string, error) {
	if err := checkDump(data, maxBytes); err != nil {
		return "", err
	}

	key := dumpKey(prefix, now)
	if err := store.Put(ctx, key, dumpContentType, data); err != nil {
		return "", errors.New(err.Message)
	}
	if err := store.Put(ctx, prefix+latestName, "text/plain", []byte(key)); err != nil {
		return "", errors.New(err.Message)
	}

	return key, nil
}

// fetchDump writes the dump named by key ("latest" follows the pointer) to w and returns its key.
func fetchDump(ctx context.Context, store storage.FileStorage, prefix, key string, w io.Writer) (string, error) {
	if key == latestName {
		pointer, err := readAll(ctx, store, prefix+latestName)
		if err != nil {
			return "", err
		}
		key = strings.TrimSpace(string(pointer))
	}
	if !strings.HasPrefix(key, prefix) {
		return "", fmt.Errorf("%q is not a backup (backups are under %s)", key, prefix)
	}

	obj, appErr := store.Get(ctx, key)
	if appErr != nil {
		return "", fmt.Errorf("%s: %s", key, appErr.Message)
	}
	defer func() { _ = obj.Body.Close() }()

	if _, err := io.Copy(w, obj.Body); err != nil {
		return "", fmt.Errorf("%s: %w", key, err)
	}

	return key, nil
}

func readAll(ctx context.Context, store storage.FileStorage, key string) ([]byte, error) {
	obj, appErr := store.Get(ctx, key)
	if appErr != nil {
		return nil, fmt.Errorf("%s: %s", key, appErr.Message)
	}
	defer func() { _ = obj.Body.Close() }()

	return io.ReadAll(obj.Body)
}
