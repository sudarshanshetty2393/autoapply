package internal

import (
	"testing"
	"time"

	"github.com/spf13/viper"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan/plantest"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
)

func TestPlanSettings(t *testing.T) {
	viper.Reset()
	var c config.Config
	if _, err := config.LoadConfig(&c); err != nil {
		t.Fatal(err)
	}
	got, err := newPlanSettings(c.Plan, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	all := len(featureenum.Counted) + len(featureenum.Held) + len(featureenum.Switches)
	if len(got.Limits) != all {
		t.Errorf("%d features have limits, want all %d", len(got.Limits), all)
	}
	for f, want := range plantest.Settings().Limits {
		for i := range want {
			if got.Limits[f][i] != want[i] {
				t.Errorf("%s = %v, the tests assume %v", f, got.Limits[f], want)
			}
		}
	}

	for _, wrong := range []string{"1,2", "1,2,x", "1,-2,3", ""} {
		c.Plan.Resumes = wrong
		if _, err := newPlanSettings(c.Plan, time.UTC); err == nil {
			t.Errorf("%q was accepted", wrong)
		}
	}
}
