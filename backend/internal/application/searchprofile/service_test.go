package searchprofile

import (
	"context"
	"strings"
	"testing"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan/plantest"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
)

type recordingListener struct{ calls int }

func (r *recordingListener) SearchSettingsChanged(context.Context, string) httperror.AppError {
	r.calls++
	return nil
}

func testSettings() Settings {
	return Settings{
		DefaultName: "My search", DefaultJobCategories: []string{"BACKEND"}, DefaultTargetRoles: []string{"SDE-1", "Backend Engineer"},
		DefaultExcludedTitleWords: []string{"Senior", "Lead"}, DefaultUnknownSalaryRule: "REVIEW",
		DefaultExperienceBand: "JUNIOR", DefaultPlaces: []string{"CITY:bengaluru"},
		DefaultWorkModes:     []string{"ONSITE", "HYBRID", "REMOTE"},
		DefaultFreshnessDays: 7, DefaultApplyMode: "REVIEW_FIRST", DefaultAutoApplyMinScore: 80, DefaultMinMatchScore: 60,
		DefaultWeights: Weights{Role: 30, MustHave: 40, NiceToHave: 15, Similarity: 15},
		MaxListItems:   50, MaxFreshnessDays: 90,
	}
}

func ptr[T any](v T) *T { return &v }

func TestCreateUsesDefaultsAndValidates(t *testing.T) {
	tx := testutil.TxDB(t)
	user := testutil.CreateUser(t, tx, "search@example.test")
	listener := &recordingListener{}
	svc := NewSearchProfileService(repository.NewRepository(tx).SearchProfileRepository, listener,
		plantest.With(tx, plantest.Only(featureenum.SEARCHES, 2)), testSettings())
	ctx := context.Background()

	created, err := svc.CreateSearchProfile(ctx, user.ID, SearchProfileRequest{
		Name: ptr("Backend 18+ Bengaluru"), MinCtcLpa: ptr(18.0),
		RequiredSkills: &[]string{"java", "golang", "Java"}, WorkModes: &[]string{"hybrid", "remote"},
		JobCategories: &[]string{"backend", "finance", "Backend"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if created.FreshnessDays != 7 || created.MinMatchScore != 60 || created.ApplyMode != "REVIEW_FIRST" ||
		created.Weights.MustHave != 40 || len(created.TargetRoles) != 2 {
		t.Errorf("defaults not applied: %+v", created)
	}
	if len(created.RequiredSkills) != 2 || created.RequiredSkills[1] != "Go" || created.WorkModes[0] != "HYBRID" {
		t.Errorf("lists not cleaned: %v %v", created.RequiredSkills, created.WorkModes)
	}
	if strings.Join(created.JobCategories, ",") != "BACKEND,FINANCE" {
		t.Errorf("job categories not cleaned: %v", created.JobCategories)
	}
	if listener.calls != 1 {
		t.Errorf("listener calls = %d", listener.calls)
	}

	updated, err := svc.UpdateSearchProfile(ctx, user.ID, created.Id, SearchProfileRequest{MaxCtcLpa: ptr(40.0), FreshnessDays: ptr(14)})
	if err != nil || *updated.MaxCtcLpa != 40 || updated.FreshnessDays != 14 || updated.MinCtcLpa != 18 {
		t.Fatalf("update = %+v %+v", updated, err)
	}

	cleared, _ := svc.UpdateSearchProfile(ctx, user.ID, created.Id, SearchProfileRequest{MaxCtcLpa: ptr(0.0)})
	if cleared.MaxCtcLpa != nil {
		t.Errorf("maxCtcLpa 0 should clear it")
	}

	bad := []SearchProfileRequest{
		{Weights: &Weights{Role: 50, MustHave: 50, NiceToHave: 10}},
		{MinCtcLpa: ptr(30.0), MaxCtcLpa: ptr(20.0)},
		{ExperienceMinYears: ptr(5), ExperienceMaxYears: ptr(2)},
		{WorkModes: &[]string{"OFFICE"}},
		{FreshnessDays: ptr(0)},
		{ApplyMode: ptr("YOLO")},
		{Tier1CompanyIds: &[]string{"C1"}, BlockedCompanyIds: &[]string{"C1"}},
		{ExperienceBand: ptr("VETERAN")},
		{Places: &[]string{"MARS"}},
		{JobCategories: &[]string{}},
		{JobCategories: &[]string{"ASTRONAUT"}},
		{JobCategories: &[]string{"OTHER"}},
	}
	for _, req := range bad {
		if _, err := svc.UpdateSearchProfile(ctx, user.ID, created.Id, req); err == nil || err.Code != httperror.BAD_REQUEST {
			t.Errorf("update %+v = %+v, want 400", req, err)
		}
	}

	_, _ = svc.CreateSearchProfile(ctx, user.ID, SearchProfileRequest{})
	_, err = svc.CreateSearchProfile(ctx, user.ID, SearchProfileRequest{})
	if err == nil || err.Code != httperror.PAYMENT_REQUIRED {
		t.Errorf("third profile = %+v, want 402", err)
	}

	other := testutil.CreateUser(t, tx, "search-other@example.test")
	if _, err := svc.GetSearchProfile(ctx, other.ID, created.Id); err == nil || err.Code != httperror.NOT_FOUND {
		t.Errorf("other user read = %+v, want 404", err)
	}
}

func TestTitlesAreOptionalAndPlacesAreChecked(t *testing.T) {
	tx := testutil.TxDB(t)
	svc := NewSearchProfileService(repository.NewRepository(tx).SearchProfileRepository, &recordingListener{},
		plantest.New(tx), testSettings())
	user := testutil.CreateUser(t, tx, "places@example.test")
	ctx := context.Background()

	created, err := svc.CreateSearchProfile(ctx, user.ID, SearchProfileRequest{
		TargetRoles: &[]string{}, Places: &[]string{"city:Bangalore", "REMOTE_INDIA", "COUNTRY:sg", "CITY:bengaluru"},
		ExperienceBand: ptr("fresher"), IncludeInternships: ptr(true),
	})
	if err != nil {
		t.Fatalf("a search with no extra titles must save: %v", err)
	}
	if len(created.TargetRoles) != 0 || strings.Join(created.Places, ",") != "CITY:bengaluru,REMOTE_INDIA,COUNTRY:SG" ||
		created.ExperienceBand == nil || *created.ExperienceBand != "FRESHER" || created.ExperienceMaxYears != 1 || !created.IncludeInternships {
		t.Errorf("created = %+v", created)
	}

	if _, err := svc.UpdateSearchProfile(ctx, user.ID, created.Id, SearchProfileRequest{Places: &[]string{"CITY:Atlantis"}}); err == nil {
		t.Error("an unknown city must be refused")
	}

	// typing a years range by hand clears the band
	updated, err := svc.UpdateSearchProfile(ctx, user.ID, created.Id, SearchProfileRequest{ExperienceMaxYears: ptr(4)})
	if err != nil || updated.ExperienceBand != nil || updated.ExperienceMaxYears != 4 {
		t.Errorf("updated = %+v %v", updated, err)
	}
}
