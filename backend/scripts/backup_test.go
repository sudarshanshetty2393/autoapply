package scripts

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/storage/storagetest"
)

const testPrefix = "backups/db/"

func TestDumpKeySortsByTime(t *testing.T) {
	at := time.Date(2026, 12, 14, 21, 5, 0, 0, time.FixedZone("IST", 5*3600+1800))
	if got := dumpKey(testPrefix, at); got != "backups/db/2026-12-14-1535.dump" {
		t.Fatalf("key = %q", got)
	}
}

func TestCheckDump(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		max  int64
		want string
	}{
		{"empty", nil, 100, "empty"},
		{"not a dump", []byte("-- plain SQL"), 100, "not a pg_dump"},
		{"too big", []byte("PGDMP" + strings.Repeat("x", 200)), 100, "over the"},
		{"good", []byte("PGDMP\x01\x0f"), 100, ""},
	}
	for _, c := range cases {
		err := checkDump(c.data, c.max)
		if c.want == "" && err != nil {
			t.Errorf("%s: unexpected error %v", c.name, err)
		}
		if c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: error %v, want it to mention %q", c.name, err, c.want)
		}
	}
}

func TestSaveThenFetchLatest(t *testing.T) {
	ctx := context.Background()
	store := storagetest.NewMemoryStorage()
	first := []byte("PGDMP first")
	second := []byte("PGDMP second")

	if _, err := saveDump(ctx, store, testPrefix, first, 1<<20, time.Date(2026, 12, 13, 21, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	key, err := saveDump(ctx, store, testPrefix, second, 1<<20, time.Date(2026, 12, 14, 21, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	got, err := fetchDump(ctx, store, testPrefix, "latest", &out)
	if err != nil || got != key || !bytes.Equal(out.Bytes(), second) {
		t.Fatalf("latest = %q %q %v, want %q", got, out.String(), err, key)
	}

	out.Reset()
	if _, err := fetchDump(ctx, store, testPrefix, "backups/db/2026-12-13-2100.dump", &out); err != nil || !bytes.Equal(out.Bytes(), first) {
		t.Fatalf("older dump = %q %v", out.String(), err)
	}
}

func TestRefusedDumpLeavesLatestAlone(t *testing.T) {
	ctx := context.Background()
	store := storagetest.NewMemoryStorage()
	good := []byte("PGDMP good")
	if _, err := saveDump(ctx, store, testPrefix, good, 1<<20, time.Now()); err != nil {
		t.Fatal(err)
	}

	if _, err := saveDump(ctx, store, testPrefix, []byte("pg_dump: error: connection failed"), 1<<20, time.Now()); err == nil {
		t.Fatal("a failed dump was accepted")
	}

	var out bytes.Buffer
	if _, err := fetchDump(ctx, store, testPrefix, "latest", &out); err != nil || !bytes.Equal(out.Bytes(), good) {
		t.Fatalf("latest moved: %q %v", out.String(), err)
	}
}

func TestFetchOnlyBackups(t *testing.T) {
	store := storagetest.NewMemoryStorage()
	store.Objects["resumes/someone.pdf"] = []byte("PGDMP")

	var out bytes.Buffer
	if _, err := fetchDump(context.Background(), store, testPrefix, "resumes/someone.pdf", &out); err == nil {
		t.Fatal("fetched a file outside the backups")
	}
	if _, err := fetchDump(context.Background(), store, testPrefix, "latest", &out); err == nil {
		t.Fatal("fetched latest when there is no backup")
	}
}
