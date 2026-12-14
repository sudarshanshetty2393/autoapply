package repository_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/lib/pq"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/crawlstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
)

func TestSkillDemandCountsEachJobOnce(t *testing.T) {
	tx := testutil.TxDB(t)
	ctx := context.Background()
	repo := repository.NewSkillDemandRepository(tx)
	user := testutil.CreateUser(t, tx, "demand@example.test")
	other := testutil.CreateUser(t, tx, "demand-other@example.test")

	company := entity.Company{
		Name: "Acme", Slug: "acme-demand", CareersURL: "https://example.test/acme", ATS: atsenum.GREENHOUSE,
		IsActive: true, CrawlStatus: crawlstatusenum.OK,
	}
	if err := tx.Create(&company).Error; err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	// two jobs with the same skill list are still two jobs
	skills := [][]string{{"Java", "Docker", "Java"}, {"Java", "AWS"}, {"Java", "AWS"}, {"Go", "Docker"}}
	for i, must := range skills {
		hash := fmt.Sprintf("demand-%d", i)
		if err := tx.Create(&entity.JDAnalysis{JdHash: hash, RoleCategory: "BACKEND", MustHaveSkills: pq.StringArray(must)}).Error; err != nil {
			t.Fatal(err)
		}
		job := entity.Job{
			CompanyId: company.ID, Source: atsenum.GREENHOUSE, ExternalId: hash, Title: "Backend Engineer", JdHash: hash, DedupHash: hash,
			Status: jobstatusenum.OPEN, FirstSeenAt: now,
		}
		if err := tx.Create(&job).Error; err != nil {
			t.Fatal(err)
		}
		owner := user.ID
		if i == 3 {
			owner = other.ID // someone else's match doesn't count for this user
		}
		if err := tx.Create(&entity.UserJobMatch{UserId: owner, JobId: job.ID, CompanyId: company.ID, DedupHash: hash}).Error; err != nil {
			t.Fatal(err)
		}
	}

	rows, total, err := repo.ForMatches(ctx, user.ID, now.Add(-time.Hour), 10, nil)
	if err != nil || total != 3 {
		t.Fatalf("total = %d, %v", total, err)
	}
	got := map[string]int{}
	for _, r := range rows {
		got[r.Skill] = r.Jobs
	}
	if got["Java"] != 3 || got["Docker"] != 1 || got["AWS"] != 2 || got["Go"] != 0 || rows[0].Skill != "Java" {
		t.Errorf("rows = %+v", rows)
	}

	byKind, kindTotal, err := repo.ForCategories(ctx, []string{"BACKEND"}, 100, 10, nil)
	if err != nil || kindTotal < 4 {
		t.Fatalf("by kind: total = %d, %v", kindTotal, err)
	}
	if len(byKind) == 0 {
		t.Error("no skills by kind of work")
	}
}
