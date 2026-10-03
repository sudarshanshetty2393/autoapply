package profile

import (
	"context"
	"testing"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
)

func ptr[T any](v T) *T { return &v }

func TestProfileSaveAndPartialUpdate(t *testing.T) {
	tx := testutil.TxDB(t)
	user := testutil.CreateUser(t, tx, "profile@example.test")
	svc := NewProfileService(repository.NewRepository(tx).ProfileRepository)
	ctx := context.Background()

	empty, err := svc.GetProfile(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if empty.UpdatedAt != nil || *empty.Diversity.Ethnicity != PreferNotToSay || empty.Location.PreferredCities == nil {
		t.Errorf("empty profile = %+v", empty)
	}

	_, err = svc.SaveProfile(ctx, user.ID, ProfileRequest{
		Personal: &PersonalSection{
			FullName: ptr("Sudarshan Shetty"), Email: ptr("s@example.test"),
			Phone: &Phone{CountryCode: "+91", Number: "9876543210"},
		},
		Employment:   &EmploymentSection{TotalExperience: &Experience{Years: 2, Months: 6}},
		Compensation: &CompensationSection{CurrentCtcLpa: ptr(12.5), NoticePeriodDays: ptr(30)},
	})
	if err != nil {
		t.Fatal(err)
	}

	// second save only sends location: other sections must stay
	saved, err := svc.SaveProfile(ctx, user.ID, ProfileRequest{
		Location: &LocationSection{CurrentCity: ptr("Bengaluru"), PreferredCities: []string{"Bengaluru", "Pune"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	if *saved.Personal.FullName != "Sudarshan Shetty" || saved.Personal.Phone.Number != "9876543210" {
		t.Errorf("personal lost: %+v", saved.Personal)
	}
	if e := saved.Employment.TotalExperience; e == nil || e.Years != 2 || e.Months != 6 {
		t.Errorf("experience = %+v", e)
	}
	if *saved.Compensation.CurrentCtcLpa != 12.5 || *saved.Location.CurrentCity != "Bengaluru" || len(saved.Location.PreferredCities) != 2 {
		t.Errorf("saved = %+v", saved)
	}
	if saved.UpdatedAt == nil {
		t.Error("updatedAt should be set after saving")
	}

	var stored struct{ PhoneNumber string }
	tx.Raw("SELECT phone_number FROM profiles WHERE user_id = ?", user.ID).Scan(&stored)
	if stored.PhoneNumber != "9876543210" {
		t.Errorf("stored phone = %q (no encryption expected)", stored.PhoneNumber)
	}
}
