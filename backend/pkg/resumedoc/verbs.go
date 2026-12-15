package resumedoc

import "strings"

// actionVerbs are the past-tense action verbs a resume bullet opens with.
var actionVerbs = map[string]bool{}

func init() {
	for _, v := range strings.Fields(`achieved added analysed analyzed architected automated boosted built
	collaborated completed configured contributed converted coordinated created cut debugged decreased defined delivered
	deployed designed developed devised directed drove eliminated enabled engineered enhanced established evaluated
	executed expanded extended facilitated fixed generated grew guided identified implemented improved increased
	initiated integrated introduced launched led maintained managed mentored migrated modelled modeled monitored optimised
	optimized organised organized owned partnered performed planned presented prototyped published raised rebuilt reduced
	refactored redesigned replaced researched resolved restructured reviewed revamped saved scaled secured set shipped
	simplified solved spearheaded standardised standardized streamlined strengthened supported taught tested trained
	transformed tuned upgraded used won wrote handled processed served handled accelerated authored ran wrote created
	documented investigated diagnosed audited benchmarked containerized containerised orchestrated provisioned`) {
		actionVerbs[v] = true
	}
}

// irregular present → past forms of action verbs that don't take -ed
var irregular = map[string]string{
	"build": "built", "lead": "led", "drive": "drove", "grow": "grew", "write": "wrote", "run": "ran", "cut": "cut",
	"set": "set", "win": "won", "teach": "taught",
}

// IsActionVerb reports whether a word is a form of a resume action verb: "Built", "Builds", "Building", "Manages".
func IsActionVerb(word string) bool {
	w := strings.ToLower(word)
	if actionVerbs[w] {
		return true
	}
	for _, suffix := range []string{"ing", "es", "s"} {
		stem, ok := strings.CutSuffix(w, suffix)
		if !ok || stem == "" {
			continue
		}
		if actionVerbs[irregular[stem]] || actionVerbs[stem+"ed"] || actionVerbs[stem+"d"] || actionVerbs[stem+"e"+"d"] ||
			(len(stem) > 1 && stem[len(stem)-1] == stem[len(stem)-2] && actionVerbs[stem+"ed"]) {
			return true
		}
	}

	return false
}
