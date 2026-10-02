package httperror

import "testing"

func TestNewHTTPError(t *testing.T) {
	err := NewHTTPError(NOT_FOUND, "resume not found")

	if err.Code != NOT_FOUND || err.Message != "resume not found" {
		t.Errorf("NewHTTPError = %+v, want 404 resume not found", err)
	}

	if msg := (*HTTPError)(err).Error(); msg != "resume not found" {
		t.Errorf("Error() = %q, want resume not found", msg)
	}
}

func TestGetErrorCode(t *testing.T) {
	cases := map[int]string{
		BAD_REQUEST:           "BAD_REQUEST",
		NOT_FOUND:             "NOT_FOUND",
		TOO_MANY_REQUESTS:     "TOO_MANY_REQUESTS",
		INTERNAL_SERVER_ERROR: "INTERNAL_SERVER_ERROR",
		SERVICE_UNAVAILABLE:   "SERVICE_UNAVAILABLE",
		799:                   "Unknown Status Code",
	}

	for code, want := range cases {
		if got := GetErrorCode(code); got != want {
			t.Errorf("GetErrorCode(%d) = %q, want %q", code, got, want)
		}
	}
}
