package maintenance

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
)

func TestCleanup(t *testing.T) {
	tx := testutil.TxDB(t)
	repo := repository.NewRepository(tx)
	user := testutil.CreateUser(t, tx, "cleanup@example.test")
	now := time.Now()
	old := now.Add(-60 * 24 * time.Hour)

	rows := []any{
		&entity.Session{UserId: user.ID, TokenHash: "old-" + entity.NewID(), ExpiresAt: old, LastSeenAt: old},
		&entity.Session{UserId: user.ID, TokenHash: "live-" + entity.NewID(), ExpiresAt: now.Add(time.Hour), LastSeenAt: now},
		&entity.Notification{UserId: user.ID, Channel: "TELEGRAM", Kind: "SUMMARY", Text: "old", Status: "SENT"},
		&entity.Notification{UserId: user.ID, Channel: "TELEGRAM", Kind: "SUMMARY", Text: "new", Status: "SENT"},
		&entity.ExtensionToken{UserId: user.ID, Name: "old", TokenHash: entity.NewID(), ExpiresAt: old},
		&entity.ExtensionToken{UserId: user.ID, Name: "live", TokenHash: entity.NewID(), ExpiresAt: now.Add(time.Hour)},
	}
	for _, r := range rows {
		if err := tx.Create(r).Error; err != nil {
			t.Fatal(err)
		}
	}

	// the BaseModel hook stamps created_at, so age the old notification afterwards
	if err := tx.Exec("UPDATE notifications SET created_at = ? WHERE user_id = ? AND text = 'old'", now.Add(-200*24*time.Hour), user.ID).Error; err != nil {
		t.Fatal(err)
	}

	svc := NewMaintenanceService(repo, nil, Settings{SessionKeep: 7 * 24 * time.Hour, NotificationKeep: 90 * 24 * time.Hour, TokenKeep: 30 * 24 * time.Hour})
	result, err := svc.Cleanup(context.Background())
	if err != nil {
		t.Fatal(err.Message)
	}

	// other tests' rows may be cleaned too; ours must be among them
	if result.Sessions < 1 || result.Notifications < 1 || result.Tokens < 1 {
		t.Fatalf("result = %+v", result)
	}

	var left int64
	tx.Model(&entity.Session{}).Where("user_id = ?", user.ID).Count(&left)
	if left != 1 {
		t.Fatalf("sessions left %d", left)
	}
	tx.Unscoped().Model(&entity.ExtensionToken{}).Where("user_id = ?", user.ID).Count(&left)
	if left != 1 {
		t.Fatalf("tokens left %d", left)
	}
}

func TestCleanupDeletesOldUnusedClosedJobs(t *testing.T) {
	tx := testutil.TxDB(t)
	repo := repository.NewRepository(tx)
	user := testutil.CreateUser(t, tx, "jobs-cleanup@example.test")
	now := time.Now()
	old, recent := now.Add(-30*24*time.Hour), now.Add(-3*24*time.Hour)

	company := entity.Company{Name: "CleanCo", Slug: "cleanco-" + entity.NewID(), CareersURL: "https://x", ATS: "GREENHOUSE", IsActive: true, CrawlStatus: "OK"}
	must(t, tx.Create(&company).Error)

	job := func(title string, status string, closedAt *time.Time, hash string) entity.Job {
		j := entity.Job{
			CompanyId: company.ID, Source: "GREENHOUSE", ExternalId: entity.NewID(), Title: title, JdText: "jd", JdHash: hash,
			ApplyURL: "https://x", ATS: "GREENHOUSE", DedupHash: entity.NewID(), Status: jobstatus(status),
			FirstSeenAt: old, LastSeenAt: old, ClosedAt: closedAt,
		}
		must(t, tx.Create(&j).Error)
		return j
	}
	gone := job("old unused", "CLOSED", &old, strings.Repeat("1", 64))
	matched := job("old with a match", "CLOSED", &old, strings.Repeat("2", 64))
	fresh := job("closed recently", "CLOSED", &recent, strings.Repeat("3", 64))
	open := job("still open", "OPEN", nil, strings.Repeat("4", 64))

	resume := entity.Resume{UserId: user.ID, Name: "R", IsActive: true, State: "CONFIRMED"}
	must(t, tx.Create(&resume).Error)
	version := entity.ResumeVersion{
		ResumeId: resume.ID, UserId: user.ID, VersionNo: 1, StorageKey: "k", FileName: "r.pdf", ContentType: "application/pdf",
		Sha256: strings.Repeat("a", 64), Status: "CONFIRMED", ExtractionStatus: "DONE",
	}
	must(t, tx.Create(&version).Error)
	must(t, tx.Create(&entity.UserJobMatch{
		UserId: user.ID, JobId: matched.ID, CompanyId: company.ID, SearchProfileId: "sp", ResumeId: resume.ID, ResumeVersionId: version.ID,
		ScoreBreakdown: entity.StringMap{}, Status: "EXPIRED", DedupHash: matched.DedupHash, CtcSource: "UNKNOWN", ResumePick: "SCORE",
	}).Error)
	must(t, tx.Create(&entity.SkippedJob{UserId: user.ID, JobId: gone.ID, SearchProfileId: "sp", Stage: "TITLE", Reason: "r"}).Error)

	// a reading for the deleted job's description goes; the open job's stays
	for _, h := range []string{gone.JdHash, open.JdHash} {
		must(t, tx.Exec("INSERT INTO jd_analyses (id, created_at, updated_at, jd_hash, role_category, must_have_skills, nice_to_have_skills, seniority, domain, provider, model) "+
			"VALUES (?, now(), now(), ?, 'BACKEND', '{}', '{}', 'MID', '', 'groq', 'm')", entity.NewID(), h).Error)
	}

	svc := NewMaintenanceService(repo, nil, Settings{
		SessionKeep: time.Hour, NotificationKeep: time.Hour, TokenKeep: time.Hour, ClosedJobKeep: 14 * 24 * time.Hour, JobDeleteBatch: 500,
	})
	result, err := svc.Cleanup(context.Background())
	if err != nil {
		t.Fatal(err.Message)
	}
	if result.Jobs < 1 || result.Analyses < 1 {
		t.Fatalf("result = %+v", result)
	}

	exists := func(table string, id string) bool {
		var n int64
		tx.Table(table).Where("id = ?", id).Count(&n)
		return n == 1
	}
	if exists("jobs", gone.ID) {
		t.Error("an old closed job nothing points to should be deleted")
	}
	for _, j := range []entity.Job{matched, fresh, open} {
		if !exists("jobs", j.ID) {
			t.Errorf("%q should be kept", j.Title)
		}
	}

	var skips, readings int64
	tx.Table("skipped_jobs").Where("job_id = ?", gone.ID).Count(&skips)
	tx.Table("jd_analyses").Where("jd_hash IN ?", []string{gone.JdHash, open.JdHash}).Count(&readings)
	if skips != 0 || readings != 1 {
		t.Errorf("skip records left %d (want 0), readings left %d (want 1, the open job's)", skips, readings)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func jobstatus(s string) jobstatusenum.JobStatus { return jobstatusenum.JobStatus(s) }

func TestCleanupKeepsTheSkipLogSmallAndTrimsOldJobTexts(t *testing.T) {
	tx := testutil.TxDB(t)
	repo := repository.NewRepository(tx)
	user := testutil.CreateUser(t, tx, "diet@example.test")
	now := time.Now()

	company := entity.Company{Name: "DietCo", Slug: "dietco-" + entity.NewID(), CareersURL: "https://x", ATS: "GREENHOUSE", IsActive: true, CrawlStatus: "OK"}
	must(t, tx.Create(&company).Error)

	filler := "About DietCo\n" + strings.Repeat("DietCo has a long and proud history of serving customers across many countries.\n", 8) +
		"\nResponsibilities\n" + strings.Repeat("• Build backend services in Go and own them in production.\n", 8) +
		"\nBenefits\n• Medical insurance\n• Free lunch\n"
	addJob := func(text string, trimmed bool) entity.Job {
		j := entity.Job{
			CompanyId: company.ID, Source: "GREENHOUSE", ExternalId: entity.NewID(), Title: "Engineer", JdText: text, JdHash: entity.NewID(),
			JdTrimmed: trimmed, ApplyURL: "https://x", ATS: "GREENHOUSE", DedupHash: entity.NewID(), Status: "OPEN",
			FirstSeenAt: now, LastSeenAt: now,
		}
		must(t, tx.Create(&j).Error)
		return j
	}
	untrimmed := addJob(filler, false)
	alreadyTrimmed := addJob(filler, true)

	skip := func(jobId string, stage string, age time.Duration) {
		s := entity.SkippedJob{UserId: user.ID, JobId: jobId, SearchProfileId: "sp-" + entity.NewID(), Stage: stage, Reason: "r"}
		must(t, tx.Create(&s).Error)
		must(t, tx.Exec("UPDATE skipped_jobs SET updated_at = ? WHERE id = ?", now.Add(-age), s.ID).Error)
	}
	skip(untrimmed.ID, "EXPERIENCE", 10*24*time.Hour) // old: goes
	skip(untrimmed.ID, "EXPERIENCE", time.Hour)       // recent: stays
	for i := range 3 {                                // title examples: only the newest 2 stay
		skip(alreadyTrimmed.ID, "TITLE", time.Duration(i+1)*time.Minute)
	}

	if err := repo.SkippedJobRepository.AddCounts(context.Background(), []repository.SkipCount{
		{UserId: user.ID, SearchProfileId: "sp", Day: now.AddDate(0, 0, -40), Reason: "old reason", Jobs: 9},
		{UserId: user.ID, SearchProfileId: "sp", Day: now, Reason: `title contains "Senior"`, Jobs: 3},
		{UserId: user.ID, SearchProfileId: "sp", Day: now, Reason: `title contains "Senior"`, Jobs: 2},
	}, nil); err != nil {
		t.Fatal(err.Message)
	}

	svc := NewMaintenanceService(repo, nil, Settings{
		SessionKeep: time.Hour, NotificationKeep: time.Hour, TokenKeep: time.Hour, ClosedJobKeep: 3 * 24 * time.Hour, JobDeleteBatch: 500,
		SkipKeep: 7 * 24 * time.Hour, TitleSkipSamples: 2, SkipCountKeep: 30 * 24 * time.Hour, TrimBatch: 100000,
	})
	result, err := svc.Cleanup(context.Background())
	if err != nil {
		t.Fatal(err.Message)
	}
	if result.Skips < 2 || result.TrimmedTexts < 1 {
		t.Fatalf("result = %+v", result)
	}

	var stages []string
	tx.Raw("SELECT stage FROM skipped_jobs WHERE user_id = ? ORDER BY stage", user.ID).Scan(&stages)
	if strings.Join(stages, ",") != "EXPERIENCE,TITLE,TITLE" {
		t.Errorf("skips left %v; want the recent one and the 2 newest title examples", stages)
	}

	counts, cerr := repo.SkippedJobRepository.Counts(context.Background(), user.ID, "", time.Time{}, nil)
	if cerr != nil {
		t.Fatal(cerr.Message)
	}
	if len(counts) != 1 || counts[0].Jobs != 5 || counts[0].Reason != `title contains "Senior"` {
		t.Errorf("counts = %+v; want the day's two additions summed and the 40-day-old one gone", counts)
	}

	var texts []struct {
		ID        string
		JdText    string
		JdTrimmed bool
	}
	tx.Raw("SELECT id, jd_text, jd_trimmed FROM jobs WHERE id IN ?", []string{untrimmed.ID, alreadyTrimmed.ID}).Scan(&texts)
	for _, j := range texts {
		switch j.ID {
		case untrimmed.ID:
			if !j.JdTrimmed || strings.Contains(j.JdText, "proud history") || strings.Contains(j.JdText, "Medical") || !strings.Contains(j.JdText, "Build backend services") {
				t.Errorf("old text should lose its filler and keep the job: %+v", j)
			}
		case alreadyTrimmed.ID:
			if j.JdText != filler {
				t.Error("a text already trimmed at crawl time is not touched again")
			}
		}
	}
}
