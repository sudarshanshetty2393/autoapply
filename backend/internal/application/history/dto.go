package history

import (
	"context"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applicationoriginenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applicationstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

// Settings come from HISTORY_* env settings.
type Settings struct {
	MaxExportRows   int
	StatsDays       int
	MaxNoteLength   int
	DefaultTimezone string
}

// Controls is what history needs from the master switch (auto-stop on an offer).
type Controls interface {
	GetOrCreate(ctx context.Context, userId string) (entity.UserControls, httperror.AppError)
	StopWithReason(ctx context.Context, userId string, reason string) httperror.AppError
}

// RecordInput is one finished application: from an attempt, or finished by hand.
type RecordInput struct {
	Match         entity.UserJobMatch
	Job           entity.Job
	Company       entity.Company
	AttemptId     *string
	Answers       entity.FilledAnswers
	ScreenshotKey *string
	IsDryRun      bool
	Origin        applicationoriginenum.ApplicationOrigin
}

type ListApplicationsRequest struct {
	Company  string `form:"company" validate:"omitempty,max=100"`
	Status   string `form:"status" validate:"omitempty,oneof=APPLIED VIEWED ASSESSMENT INTERVIEW OFFER REJECTED NO_RESPONSE"`
	ResumeId string `form:"resumeId" validate:"omitempty,max=32"`
	From     string `form:"from" validate:"omitempty,datetime=2006-01-02"`
	To       string `form:"to" validate:"omitempty,datetime=2006-01-02"`
	DryRun   string `form:"dryRun" validate:"omitempty,oneof=true false"`
	Page     int    `form:"page" validate:"omitempty,gte=1"`
	PageSize int    `form:"pageSize" validate:"omitempty,gte=1,lte=200"`
}

type ChangeStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=APPLIED VIEWED ASSESSMENT INTERVIEW OFFER REJECTED NO_RESPONSE"`
	Note   string `json:"note,omitempty" validate:"omitempty,max=500"`
}

type StatsRequest struct {
	Days   int    `form:"days" validate:"omitempty,gte=1,lte=365"`
	DryRun string `form:"dryRun" validate:"omitempty,oneof=true false"`
}

type ResumeRef struct {
	Id        string `json:"id"`
	Name      string `json:"name"`
	VersionId string `json:"versionId"`
	VersionNo int    `json:"versionNo"`
	// Tailored: the resume sent was this version tailored for the job (approved by the user)
	Tailored bool `json:"tailored"`
}

type ApplicationResponse struct {
	Id              string                                  `json:"id"`
	Company         string                                  `json:"company"`
	JobTitle        string                                  `json:"jobTitle"`
	Locations       string                                  `json:"locations"`
	Source          string                                  `json:"source"`
	ApplyURL        string                                  `json:"applyUrl"`
	Status          applicationstatusenum.ApplicationStatus `json:"status"`
	Origin          applicationoriginenum.ApplicationOrigin `json:"origin"`
	IsDryRun        bool                                    `json:"isDryRun"`
	MatchScore      *float64                                `json:"matchScore" extensions:"x-nullable"`
	CtcListed       *string                                 `json:"ctcListed" extensions:"x-nullable"`
	CtcEstimateLpa  *float64                                `json:"ctcEstimateLpa" extensions:"x-nullable"`
	Resume          ResumeRef                               `json:"resume"`
	AppliedAt       time.Time                               `json:"appliedAt"`
	StatusChangedAt time.Time                               `json:"statusChangedAt"`
}

type ApplicationListResponse struct {
	Applications []ApplicationResponse `json:"applications"`
	Total        int64                 `json:"total"`
	Page         int                   `json:"page"`
	PageSize     int                   `json:"pageSize"`
}

type EventResponse struct {
	FromStatus *string   `json:"fromStatus" extensions:"x-nullable"`
	ToStatus   string    `json:"toStatus"`
	Note       *string   `json:"note" extensions:"x-nullable"`
	At         time.Time `json:"at"`
}

type ApplicationDetailResponse struct {
	ApplicationResponse
	JobId   string  `json:"jobId"`
	MatchId *string `json:"matchId" extensions:"x-nullable"`
	// MatchStatus is the match's status now, e.g. APPLIED after the job was applied to by hand
	MatchStatus         *string               `json:"matchStatus" extensions:"x-nullable"`
	MatchReason         *string               `json:"matchReason" extensions:"x-nullable"`
	Tier                int                   `json:"tier"`
	JdSnapshot          string                `json:"jdSnapshot"`
	Answers             []entity.FilledAnswer `json:"answers"`
	ConfirmationText    *string               `json:"confirmationText" extensions:"x-nullable"`
	HasScreenshotBefore bool                  `json:"hasScreenshotBefore"`
	HasScreenshotAfter  bool                  `json:"hasScreenshotAfter"`
	Timeline            []EventResponse       `json:"timeline"`
}

type DayCount struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

type RateRow struct {
	Key          string  `json:"key"`
	Name         string  `json:"name"`
	Total        int64   `json:"total"`
	Responded    int64   `json:"responded"`
	ResponseRate float64 `json:"responseRate"`
}

type StatsResponse struct {
	Days         int        `json:"days"`
	DryRun       bool       `json:"dryRun"`
	Total        int64      `json:"total"`
	Responded    int64      `json:"responded"`
	ResponseRate float64    `json:"responseRate"`
	PerDay       []DayCount `json:"perDay"`
	PerResume    []RateRow  `json:"perResume"`
	PerTier      []RateRow  `json:"perTier"`
}
