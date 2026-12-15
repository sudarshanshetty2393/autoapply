package entity

import (
	"testing"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/tailorstateenum"
)

// Only a tailored resume the user approved the match with, and that is printed, is ever sent.
func TestTailoredFileOnlyWhenApprovedAndPrinted(t *testing.T) {
	key := "tailored/u/m.pdf"
	tailored := JSON[TailoredResume]{Val: &TailoredResume{FileName: "Arjun-Mehta-Backend-Engineer.pdf"}}
	for _, state := range []tailorstateenum.TailorState{tailorstateenum.PROPOSED, tailorstateenum.PRINTING, tailorstateenum.FAILED} {
		m := UserJobMatch{Tailored: tailored, TailoredKey: &key, TailoredState: &state}
		if _, _, ok := m.TailoredFile(); ok {
			t.Errorf("a %s tailored resume would be sent", state)
		}
	}
	ready := tailorstateenum.READY
	if _, _, ok := (UserJobMatch{Tailored: tailored, TailoredState: &ready}).TailoredFile(); ok {
		t.Error("sent without a printed file")
	}
	if k, name, ok := (UserJobMatch{Tailored: tailored, TailoredKey: &key, TailoredState: &ready}).TailoredFile(); !ok ||
		k != key || name != "Arjun-Mehta-Backend-Engineer.pdf" {
		t.Errorf("an approved, printed tailored resume isn't sent: %q %q %v", k, name, ok)
	}

	// made from another version than the match now uses: not sent
	moved := UserJobMatch{Tailored: tailored, TailoredKey: &key, TailoredState: &ready, ResumeVersionId: "v2"}
	if _, _, ok := moved.TailoredFile(); ok {
		t.Error("a tailored resume made from another version would be sent")
	}
}
