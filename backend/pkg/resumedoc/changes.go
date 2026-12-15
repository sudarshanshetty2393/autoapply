package resumedoc

import (
	"fmt"
	"slices"
	"strings"
)

const leadingSkills = 4 // skills named in "Skills reordered: … first"

// Changes describes, in plain words, how after differs from before: what the user reviews before using a tailored
// resume. It is worked out from the two documents, not written by the AI.
func Changes(before, after Doc) []string {
	out := []string{}
	if strings.TrimSpace(before.Summary) != strings.TrimSpace(after.Summary) {
		if before.Summary == "" {
			out = append(out, "Summary added")
		} else {
			out = append(out, "Summary reworded")
		}
	}

	changed, total := 0, 0
	a := after.Bullets()
	for i, b := range before.Bullets() {
		total++
		if i < len(a) && strings.TrimSpace(a[i]) != strings.TrimSpace(b) {
			changed++
		}
	}
	if changed > 0 {
		out = append(out, fmt.Sprintf("%d of %d bullets reworded", changed, total))
	}

	n := min(leadingSkills, len(after.Skills))
	if n > 0 && !slices.Equal(before.Skills[:min(n, len(before.Skills))], after.Skills[:n]) {
		out = append(out, "Skills reordered: "+strings.Join(after.Skills[:n], ", ")+" first")
	}
	if len(out) == 0 {
		out = append(out, "No changes: the resume already fits this job")
	}

	return out
}
