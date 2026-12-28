package plan

import "github.com/sudarshanshetty2393/autoapply/backend/pkg/place"

// KindSoftware is a software job whose title names no kind of work.
const KindSoftware = "SOFTWARE"

// KindOf is the kind of work a locked job shows in place of its title: a job category, KindSoftware or "".
func KindOf(kinds []string, software bool) string {
	switch {
	case len(kinds) > 0:
		return kinds[0]
	case software:
		return KindSoftware
	default:
		return ""
	}
}

// CityLabels are the cities a locked job shows (a posting's own words for its place can name the company).
func CityLabels(keys []string) []string {
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		out = append(out, place.CityLabel(k))
	}

	return out
}
