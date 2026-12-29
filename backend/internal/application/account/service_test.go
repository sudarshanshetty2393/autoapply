package account

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/riverqueue/river"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/roleenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/storage/storagetest"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
)

type jobs struct{ args []river.JobArgs }

func (j *jobs) Enqueue(_ context.Context, args river.JobArgs, _ *river.InsertOpts, _ *gorm.DB) httperror.AppError {
	j.args = append(j.args, args)
	return nil
}

func exec(t *testing.T, tx *gorm.DB, sql string, args ...any) {
	t.Helper()
	if err := tx.Exec(sql, args...).Error; err != nil {
		t.Fatal(err)
	}
}

func TestExportThenDelete(t *testing.T) {
	tx, ctx := testutil.TxDB(t), t.Context()
	files, queued := storagetest.NewMemoryStorage(), &jobs{}
	svc := NewAccountService(repository.NewRepository(tx), files, queued)
	me, other := testutil.CreateUser(t, tx, "leaving@example.test"), testutil.CreateUser(t, tx, "staying@example.test")
	for _, u := range []entity.User{me, other} {
		key := "written/" + u.ID + ".pdf"
		_ = files.Put(ctx, key, "application/pdf", []byte("%PDF of "+u.Email))
		exec(t, tx, `INSERT INTO written_resumes (id, user_id, name, source, template, print_key, created_at, updated_at)
			VALUES (?, ?, '../../my resume', 'text of '||?, 'CLASSIC', ?, now(), now())`, entity.NewID(), u.ID, u.Email, key)
		exec(t, tx, `INSERT INTO sessions (id, user_id, token_hash, expires_at, last_seen_at, created_at, updated_at) VALUES (?, ?, ?, now(), now(), now(), now())`, entity.NewID(), u.ID,
			strings.Repeat("s", 52)+u.ID)
		exec(t, tx, `INSERT INTO payments (id, user_id, product, kind, amount_inr, days, status, test, created_at, updated_at)
			VALUES (?, ?, 'PRO', 'NEW', 499, 30, 'PAID', true, now(), now())`, "PAY"+u.ID, u.ID)
	}

	var buf bytes.Buffer
	if err := svc.Export(ctx, me.ID, &buf); err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	all := ""
	for _, f := range z.File {
		if strings.Contains(f.Name, "..") {
			t.Errorf("unsafe name %q", f.Name)
		}
		r, _ := f.Open()
		body, _ := io.ReadAll(r)
		all += string(body)
		if strings.HasSuffix(f.Name, ".json") && !json.Valid(body) {
			t.Errorf("%s isn't JSON: %s", f.Name, body)
		}
	}
	if !strings.Contains(all, "text of leaving@") || !strings.Contains(all, "%PDF of leaving@") || !strings.Contains(all, "499") {
		t.Error("the copy lacks the user's own data")
	}
	if strings.Contains(all, "staying@") || strings.Contains(all, other.ID) || strings.Contains(all, "ssssss") {
		t.Error("the copy has another user's data or a secret")
	}

	if err := svc.Delete(ctx, me.ID, "staying@example.test"); err == nil {
		t.Fatal("deleted without the right email")
	}
	if err := svc.Delete(ctx, me.ID, " Leaving@example.test "); err != nil {
		t.Fatal(err.Message)
	}
	if len(queued.args) != 1 {
		t.Fatalf("queued %v", queued.args)
	}
	if err := svc.DeleteFiles(ctx, queued.args[0].(queue.DeleteFilesArgs).Keys); err != nil {
		t.Fatal(err.Message)
	}
	if _, err := files.Get(ctx, "written/"+me.ID+".pdf"); err == nil {
		t.Error("the file is still there")
	}
	if _, err := files.Get(ctx, "written/"+other.ID+".pdf"); err != nil {
		t.Error("another user's file is gone")
	}
	for _, table := range userTables(t, tx) {
		var mine int64
		tx.Raw("SELECT count(*) FROM "+table+" WHERE user_id = ?", me.ID).Scan(&mine)
		if mine != 0 {
			t.Errorf("%d rows left in %s", mine, table)
		}
	}
	var kept, theirs int64
	tx.Raw("SELECT count(*) FROM payments WHERE id = ? AND user_id IS NULL", "PAY"+me.ID).Scan(&kept)
	tx.Raw("SELECT count(*) FROM written_resumes WHERE user_id = ?", other.ID).Scan(&theirs)
	if kept != 1 || theirs != 1 {
		t.Errorf("payment records kept %d, the other user's resumes %d", kept, theirs)
	}
}

func TestTheOnlyAdminStays(t *testing.T) {
	tx, ctx := testutil.TxDB(t), t.Context()
	svc := NewAccountService(repository.NewRepository(tx), storagetest.NewMemoryStorage(), &jobs{})
	exec(t, tx, `UPDATE users SET role = 'USER'`)
	boss := testutil.CreateUser(t, tx, "only-boss@example.test")
	exec(t, tx, `UPDATE users SET role = ? WHERE id = ?`, roleenum.ADMIN, boss.ID)
	if err := svc.Delete(ctx, boss.ID, boss.Email); err == nil || err.Message != MsgLastAdmin {
		t.Errorf("the only admin: %v", err)
	}
}

func userTables(t *testing.T, tx *gorm.DB) []string {
	t.Helper()
	var tables []string
	if err := tx.Raw(`SELECT table_name FROM information_schema.columns
		WHERE table_schema = 'public' AND column_name = 'user_id'`).Scan(&tables).Error; err != nil {
		t.Fatal(err)
	}
	return tables
}

// TestEveryTableIsDecidedOn fails when a new table with users' data is in neither list.
func TestEveryTableIsDecidedOn(t *testing.T) {
	known := slices.Clone(repository.NotCopied)
	for _, o := range repository.OwnedTables {
		known = append(known, o.Name)
	}
	for _, table := range userTables(t, testutil.TxDB(t)) {
		if !slices.Contains(known, table) {
			t.Errorf("%s has users' data: add it to repository.OwnedTables or NotCopied", table)
		}
	}
}
