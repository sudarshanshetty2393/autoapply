package customvalidator

import "testing"

type sampleRequest struct {
	Email  string  `json:"email" validate:"required,email"`
	Name   string  `json:"name" validate:"notblank"`
	MinCtc int     `json:"minCtc" validate:"gte=0"`
	Note   *string `json:"note" validate:"omitempty,notblank"`
	Nested nested  `json:"nested"`
}

type nested struct {
	City string `json:"city" label:"current city" validate:"required"`
}

func TestValidateStructMessages(t *testing.T) {
	cv := NewCustomValidator()
	blank := "   "
	req := sampleRequest{Email: "nope", Name: " ", MinCtc: -1, Note: &blank}

	err := cv.ValidateStruct(&req)
	if err == nil {
		t.Fatal("expected validation error")
	}

	got := ConvertValidationErrorsGeneric(err, &req)
	want := "email must be a valid email, name must not be blank, minCtc must be greater than or equal to 0, " +
		"note must not be blank, current city is required"

	if got != want {
		t.Errorf("message =\n  %q\nwant\n  %q", got, want)
	}
}

func TestValidateStructValidAndNonStruct(t *testing.T) {
	cv := NewCustomValidator()
	req := sampleRequest{Email: "a@b.co", Name: "Asha", Nested: nested{City: "Pune"}}

	if err := cv.ValidateStruct(&req); err != nil {
		t.Errorf("valid request: %v", err)
	}

	if err := cv.ValidateStruct(&[]string{"x"}); err != nil {
		t.Errorf("slice should be skipped: %v", err)
	}

	var nilReq *sampleRequest
	if err := cv.ValidateStruct(nilReq); err != nil {
		t.Errorf("nil pointer should be skipped: %v", err)
	}
}

type queryRequest struct {
	Status string `form:"status" validate:"omitempty,oneof=PENDING ACCEPTED"`
}

func TestQueryParamLabel(t *testing.T) {
	cv := NewCustomValidator()
	req := queryRequest{Status: "MAYBE"}

	err := cv.ValidateStruct(&req)
	if got := ConvertValidationErrorsGeneric(err, &req); got != "status must be one of the allowed values" {
		t.Errorf("message = %q", got)
	}
}

type formatRequest struct {
	Code string `json:"countryCode" validate:"startswith=+"`
	Num  string `json:"number" validate:"numeric"`
	Date string `json:"dateOfBirth" validate:"datetime=2006-01-02"`
}

func TestFormatMessages(t *testing.T) {
	req := formatRequest{Code: "91", Num: "12ab", Date: "14/05/1999"}

	err := NewCustomValidator().ValidateStruct(&req)
	want := "countryCode must start with +, number must contain only digits, dateOfBirth must be a date in the format YYYY-MM-DD"

	if got := ConvertValidationErrorsGeneric(err, &req); got != want {
		t.Errorf("got %q", got)
	}
}
