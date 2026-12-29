package site

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/pkg/place"
)

const (
	placesShown = 3
	hoursPerDay = 24
	thousand    = 1000
	hundred     = 100
	daysInMonth = 30
)

// number writes a count the Indian way: 1,23,456.
func number(n int) string {
	if n < thousand {
		return strconv.Itoa(n)
	}
	out := fmt.Sprintf("%03d", n%thousand)
	for n /= thousand; n > 0; n /= hundred {
		if n < hundred {
			return strconv.Itoa(n) + "," + out
		}
		out = fmt.Sprintf("%02d,%s", n%hundred, out)
	}

	return out
}

func counted(n int, one string, many string) string {
	if n == 1 {
		return "1 " + one
	}

	return number(n) + " " + many
}

func whereText(cities []string) string {
	names := make([]string, 0, placesShown)
	for _, c := range cities[:min(placesShown, len(cities))] {
		names = append(names, place.CityLabel(c))
	}
	text := strings.Join(names, ", ")
	if more := len(cities) - len(names); more > 0 {
		text += fmt.Sprintf(" and %d more", more)
	}
	if text == "" {
		return "India"
	}

	return text
}

func modeText(mode string) string {
	switch mode {
	case remote:
		return "Remote"
	case "HYBRID":
		return "Hybrid"
	}

	return ""
}

func yearsText(from *int, to *int) string {
	switch {
	case from == nil:
		return ""
	case to != nil && *to > *from:
		return fmt.Sprintf("%d–%d years", *from, *to)
	case *from == 0:
		return "Freshers welcome"
	case *from == 1:
		return "1+ year"
	}

	return fmt.Sprintf("%d+ years", *from)
}

func agoText(t time.Time, now time.Time) string {
	switch days := int(now.Sub(t).Hours() / hoursPerDay); {
	case days <= 0:
		return "Today"
	case days == 1:
		return "Yesterday"
	case days < daysInMonth:
		return fmt.Sprintf("%d days ago", days)
	}

	return "Over a month ago"
}

func cityName(key string) string {
	if key == "" {
		return "India"
	}

	return place.CityLabel(key)
}

// heading is a page's name: "Kafka jobs in Pune", "Jobs at Razorpay in India".
func (p *page) heading() string {
	switch p.kind {
	case company:
		return "Jobs at " + p.name + " in India"
	case everything:
		return "Jobs in " + cityName(p.city)
	}

	return p.name + " jobs in " + cityName(p.city)
}

// title is the heading with the city's other name, for the search result.
func (p *page) title() string {
	if other := otherNames[p.city]; other != "" {
		return p.heading() + " (" + other + ")"
	}

	return p.heading()
}

func list(names []string) string {
	switch n := len(names); n {
	case 0:
		return ""
	case 1:
		return names[0]
	default:
		return strings.Join(names[:n-1], ", ") + " and " + names[n-1]
	}
}
