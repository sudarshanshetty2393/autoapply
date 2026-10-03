package history

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/lib/pq"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applicationoriginenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applicationstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/crawlstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/resumestateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/storage/storagetest"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
)

type fakeControls struct {
	autoStop bool
	stopped  string
}

func (c *fakeControls) GetOrCreate(_ context.Context, userId string) (entity.UserControls, httperror.AppError) {
	return entity.UserControls{UserId: userId, AutoStopOnOffer: c.autoStop, Timezone: "Asia/Kolkata"}, nil
}

func (c *fakeControls) StopWithReason(_ context.Context, _ string, reason string) httperror.AppError {
	c.stopped = reason
	return nil
}

type fixture struct {
	svc      *historyService
	tx       *gorm.DB
	controls *fakeControls
	user     entity.User
	in       RecordInput
}

func setup(t *testing.T) *fixture {
	t.Helper()

	tx := testutil.TxDB(t)
	repo := repository.NewRepository(tx)
	f := &fixture{tx: tx, controls: &fakeControls{autoStop: true}, user: testutil.CreateUser(t, tx, "history@example.test")}
	f.svc = NewHistoryService(repo, f.controls, storagetest.NewMemoryStorage(), Settings{
		MaxExportRows: 100, StatsDays: 30, MaxNoteLength: 500, DefaultTimezone: "Asia/Kolkata",
	}).(*historyService)

	token := "histco"
	company := entity.Company{
		Name: "HistCo", Slug: "histco-" + entity.NewID(), CareersURL: "https://x", ATS: atsenum.LEVER, BoardToken: &token,
		IsActive: true, CrawlStatus: crawlstatusenum.OK,
	}
	must(t, tx.Create(&company).Error)

	resume := entity.Resume{
		UserId: f.user.ID, Name: "Backend", RoleTags: pq.StringArray{"Backend"}, Skills: pq.StringArray{"Go"},
		IsActive: true, State: resumestateenum.CONFIRMED,
	}
	must(t, tx.Create(&resume).Error)
	version := entity.ResumeVersion{
		ResumeId: resume.ID, UserId: f.user.ID, VersionNo: 2, StorageKey: "k", FileName: "a.pdf",
		ContentType: "application/pdf", Sha256: strings.Repeat("a", 64), Status: "CONFIRMED", ExtractionStatus: "DONE",
	}
	must(t, tx.Create(&version).Error)

	now := time.Now()
	min, max, inr := 2000000.0, 3000000.0, "INR"
	job := entity.Job{
		CompanyId: company.ID, Source: atsenum.LEVER, ExternalId: entity.NewID(), Title: "Backend Engineer",
		Locations: pq.StringArray{"Bengaluru", "Remote"}, PostedAt: &now, JdText: "Build payments in Go", JdHash: strings.Repeat("c", 64),
		ApplyURL: "https://jobs/h", ATS: atsenum.LEVER, DedupHash: entity.NewID(), Status: jobstatusenum.OPEN, FirstSeenAt: now, LastSeenAt: now,
		SalaryMin: &min, SalaryMax: &max, SalaryCurrency: &inr,
	}
	must(t, tx.Create(&job).Error)

	f.in = RecordInput{
		Match: entity.UserJobMatch{
			BaseModel: entity.BaseModel{ID: "m1"}, UserId: f.user.ID, ResumeId: resume.ID, ResumeVersionId: version.ID,
			Score: 81.5, Reason: "Backend resume: 3/4 must-haves", Tier: 1, CtcSource: "LISTED",
		},
		Job: job, Company: company, Origin: applicationoriginenum.AUTO,
		Answers: entity.FilledAnswers{{Label: "Email", Value: "a@x.test", Source: "profile"}},
	}

	return f
}

func must(t *testing.T, err any) {
	t.Helper()
	switch e := err.(type) {
	case nil:
	case error:
		if e != nil {
			t.Fatal(e)
		}
	case httperror.AppError:
		if e != nil {
			t.Fatal(e.Message)
		}
	}
}

func TestRecordListAndStatusFlow(t *testing.T) {
	f := setup(t)
	ctx := context.Background()

	real, err := f.svc.Record(ctx, f.tx, f.in)
	must(t, err)

	dryIn := f.in
	dryIn.IsDryRun = true
	dry, err := f.svc.Record(ctx, f.tx, dryIn)
	must(t, err)

	list, err := f.svc.ListApplications(ctx, f.user.ID, ListApplicationsRequest{DryRun: "false", Company: "hist"})
	must(t, err)
	if list.Total != 1 || list.Applications[0].Id != real.ID || list.Applications[0].Resume.VersionNo != 2 {
		t.Fatalf("list = %+v", list)
	}

	today := time.Now().In(time.FixedZone("IST", 5*3600+1800)).Format(dateLayout)
	byDate, err := f.svc.ListApplications(ctx, f.user.ID, ListApplicationsRequest{From: today, To: today})
	must(t, err)
	if byDate.Total != 2 {
		t.Fatalf("today = %d", byDate.Total)
	}

	detail, err := f.svc.GetApplication(ctx, f.user.ID, real.ID)
	must(t, err)
	if detail.JdSnapshot != "Build payments in Go" || detail.CtcListed == nil || *detail.CtcListed != "INR 20 LPA-30 LPA" ||
		len(detail.Answers) != 1 || len(detail.Timeline) != 1 || detail.Locations != "Bengaluru | Remote" {
		t.Fatalf("detail = %+v (ctc %v)", detail, detail.CtcListed)
	}

	if _, err := f.svc.ChangeStatus(ctx, f.user.ID, dry.ID, ChangeStatusRequest{Status: "INTERVIEW"}); err == nil || err.Code != httperror.CONFLICT {
		t.Fatalf("a dry run can't change status, got %v", err)
	}

	_, err = f.svc.ChangeStatus(ctx, f.user.ID, real.ID, ChangeStatusRequest{Status: "INTERVIEW", Note: "round 1 on Monday"})
	must(t, err)
	if f.controls.stopped != "" {
		t.Fatal("an interview must not stop applying")
	}

	detail, err = f.svc.ChangeStatus(ctx, f.user.ID, real.ID, ChangeStatusRequest{Status: "OFFER"})
	must(t, err)
	if detail.Status != applicationstatusenum.OFFER || len(detail.Timeline) != 3 || *detail.Timeline[1].Note != "round 1 on Monday" {
		t.Fatalf("timeline = %+v", detail.Timeline)
	}
	if !strings.Contains(f.controls.stopped, "HistCo") {
		t.Fatalf("an offer should stop applying, stop reason %q", f.controls.stopped)
	}

	stats, err := f.svc.GetStats(ctx, f.user.ID, StatsRequest{})
	must(t, err)
	if stats.Total != 1 || stats.Responded != 1 || stats.ResponseRate != 100 || len(stats.PerDay) != 1 ||
		stats.PerResume[0].Name != "Backend" || stats.PerTier[0].Name != "Tier 1" {
		t.Fatalf("stats = %+v", stats)
	}

	rows, err := f.svc.ExportCSV(ctx, f.user.ID, ListApplicationsRequest{})
	must(t, err)
	if len(rows) != 3 || rows[0][0] != "applied_at" || rows[1][1] != "HistCo" {
		t.Fatalf("csv = %v", rows)
	}
}
