package source

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
)

func busyFetcher(retries int, wait time.Duration) *Fetcher {
	return NewFetcher(FetcherConfig{
		UserAgent: "test", Timeout: 5 * time.Second, HostRatePerSecond: 1000, HostBurst: 100, MaxBodyBytes: 1 << 20,
		RespectRobots: true, BusyRetries: retries, BusyWait: wait, BusyMaxWait: wait, DetailReserve: time.Second,
	})
}

func TestRulesTheSiteIsTooBusyToShowAllowNothing(t *testing.T) {
	pages := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/robots.txt" {
			pages++
		}
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	var out any
	if err := busyFetcher(3, time.Minute).GetJSON(context.Background(), srv.URL+"/jobs", &out); !IsBusy(err) || pages != 0 {
		t.Errorf("err = %v after %d page requests, want busy and none", err, pages)
	}
}

func TestABusyWaitLongerThanTheCrawlEndsItAtOnce(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var out any
	if err := busyFetcher(3, time.Minute).GetJSON(ctx, srv.URL+"/jobs", &out); !IsBusy(err) || ctx.Err() != nil {
		t.Errorf("err = %v, want the busy answer with time left to save", err)
	}
}

func TestEightfoldKeepsTheJobsListedBeforeTheSiteGotBusy(t *testing.T) {
	v2, details := 0, 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/robots.txt":
			http.NotFound(w, r)
		case strings.Contains(r.URL.Path, "/v2/"):
			v2++
		case strings.Contains(r.URL.Path, "position_details"):
			details++
		case r.URL.Query().Get("start") == "0":
			jobs := make([]string, eightfoldPageSize)
			for i := range jobs {
				jobs[i] = fmt.Sprintf(`{"id": %d, "name": "Engineer"}`, i+1)
			}
			_, _ = fmt.Fprintf(w, `{"data": {"count": 50, "positions": [%s]}}`, strings.Join(jobs, ","))
		default:
			w.WriteHeader(http.StatusTooManyRequests)
		}
	}))
	defer srv.Close()

	e := NewEightfold(busyFetcher(0, 0), 10, "India")
	e.baseURLFn = func(string) string { return srv.URL }
	token := "careers.acme.com/acme.com"

	records, err := e.FetchJobsKnowing(context.Background(), entity.Company{BoardToken: &token}, map[string]bool{"1": true, "2": true})
	if !errors.Is(err, ErrPartialList) || len(records) != 2 {
		t.Errorf("got %d jobs and %v, want the 2 stored ones as a partial list", len(records), err)
	}
	if v2 != 0 || details != 0 {
		t.Errorf("a busy site was asked %d more times", v2+details)
	}
}
