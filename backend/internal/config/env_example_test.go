package config

import (
	"bufio"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

var envLine = regexp.MustCompile(`^([A-Z0-9_]+)=`)

// TestEnvExampleMatchesConfig keeps .env.example complete: every config setting is
// listed there, and every key there is a real setting (no typos).
func TestEnvExampleMatchesConfig(t *testing.T) {
	if _, err := LoadConfig(&Config{}); err != nil {
		t.Fatal(err)
	}

	configKeys := map[string]bool{}
	for _, key := range viper.AllKeys() {
		configKeys[strings.ToUpper(strings.ReplaceAll(key, ".", "_"))] = true
	}

	f, err := os.Open("../../.env.example")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	exampleKeys := map[string]bool{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if m := envLine.FindStringSubmatch(scanner.Text()); m != nil {
			exampleKeys[m[1]] = true
		}
	}

	var missing, unknown []string
	for k := range configKeys {
		if !exampleKeys[k] {
			missing = append(missing, k)
		}
	}
	for k := range exampleKeys {
		if !configKeys[k] {
			unknown = append(unknown, k)
		}
	}
	sort.Strings(missing)
	sort.Strings(unknown)

	if len(missing) > 0 {
		t.Errorf("config settings missing from .env.example: %v", missing)
	}
	if len(unknown) > 0 {
		t.Errorf(".env.example keys that are not config settings: %v", unknown)
	}
}
