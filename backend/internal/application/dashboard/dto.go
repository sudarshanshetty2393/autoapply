package dashboard

import (
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/control"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applicationoriginenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applicationstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualreasonenum"
)

// Settings come from env (DASHBOARD_*).
type Settings struct {
	ChartDays       int
	ListItems       int
	DefaultTimezone string
}

type Today struct {
	Matched int64 `json:"matched"`
	Applied int64 `json:"applied"`
	DryRuns int64 `json:"dryRuns"`
	Failed  int64 `json:"failed"`
}

// Waiting counts what needs the user: matches to review, the apply queue, stopped applications, questions.
type Waiting struct {
	Review    int64 `json:"review"`
	Queued    int64 `json:"queued"`
	Queue     int64 `json:"queue"`
	Questions int64 `json:"questions"`
}

type Day struct {
	Date    string `json:"date"`
	Applied int64  `json:"applied"`
	DryRuns int64  `json:"dryRuns"`
}

type ReviewMatch struct {
	Id string `json:"id"`
	// Locked: not opened on a plan that limits matches; then only the kind of work and the cities are set
	Locked  bool     `json:"locked"`
	Kind    string   `json:"kind"`
	Cities  []string `json:"cities"`
	Company string   `json:"company"`
	Title   string   `json:"title"`
	Score   float64  `json:"score"`
	Reason  string   `json:"reason"`
}

type QueueEntry struct {
	Id      string                        `json:"id"`
	Company string                        `json:"company"`
	Title   string                        `json:"title"`
	Reason  manualreasonenum.ManualReason `json:"reason"`
	At      time.Time                     `json:"at"`
}

type RecentApplication struct {
	Id        string                                  `json:"id"`
	Company   string                                  `json:"company"`
	Title     string                                  `json:"title"`
	IsDryRun  bool                                    `json:"isDryRun"`
	Origin    applicationoriginenum.ApplicationOrigin `json:"origin"`
	Status    applicationstatusenum.ApplicationStatus `json:"status"`
	AppliedAt time.Time                               `json:"appliedAt"`
}

type DashboardResponse struct {
	Controls    control.ControlsResponse `json:"controls"`
	NextApplyAt *time.Time               `json:"nextApplyAt" extensions:"x-nullable"`
	Today       Today                    `json:"today"`
	Waiting     Waiting                  `json:"waiting"`
	Days        []Day                    `json:"days"`
	Review      []ReviewMatch            `json:"review"`
	Queue       []QueueEntry             `json:"queue"`
	Recent      []RecentApplication      `json:"recent"`
}
