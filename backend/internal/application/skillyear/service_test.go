package skillyear

import (
	"context"
	"testing"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
)

func TestSkillYearsReplace(t *testing.T) {
	tx := testutil.TxDB(t)
	user := testutil.CreateUser(t, tx, "skills@example.test")
	repo := repository.NewRepository(tx)
	svc := NewSkillYearService(repo.SkillYearRepository, repo.Transactor, 100)
	ctx := context.Background()

	saved, err := svc.SaveSkillYears(ctx, user.ID, SaveSkillYearsRequest{Items: []SkillYearItem{
		{Skill: "golang", Years: 2}, {Skill: "React", Years: 1.55}, {Skill: "Some Tool", Years: 0.5},
	}})
	if err != nil {
		t.Fatal(err)
	}

	if len(saved) != 3 || saved[0].Skill != "Go" || saved[1].Skill != "React" || saved[1].Years != 1.6 {
		t.Errorf("saved = %+v", saved)
	}

	replaced, _ := svc.SaveSkillYears(ctx, user.ID, SaveSkillYearsRequest{Items: []SkillYearItem{{Skill: "Java", Years: 3}}})
	if len(replaced) != 1 || replaced[0].Skill != "Java" {
		t.Errorf("replaced = %+v", replaced)
	}

	_, err = svc.SaveSkillYears(ctx, user.ID, SaveSkillYearsRequest{Items: []SkillYearItem{{Skill: "Go", Years: 1}, {Skill: "golang", Years: 2}}})
	if err == nil || err.Code != httperror.BAD_REQUEST {
		t.Errorf("duplicate after normalizing = %+v, want 400", err)
	}
}
