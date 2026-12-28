package job

import (
	"context"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

const MsgJobNotFound = "job not found"

type JobResponse struct {
	Id             string                  `json:"id"`
	CompanyId      string                  `json:"companyId"`
	CompanyName    string                  `json:"companyName"`
	Title          string                  `json:"title"`
	Department     *string                 `json:"department" extensions:"x-nullable"`
	Locations      []string                `json:"locations"`
	WorkMode       *string                 `json:"workMode" extensions:"x-nullable"`
	ExperienceText *string                 `json:"experienceText" extensions:"x-nullable"`
	SalaryMin      *float64                `json:"salaryMin" extensions:"x-nullable"`
	SalaryMax      *float64                `json:"salaryMax" extensions:"x-nullable"`
	SalaryCurrency *string                 `json:"salaryCurrency" extensions:"x-nullable"`
	PostedAt       *time.Time              `json:"postedAt" extensions:"x-nullable"`
	ApplyURL       string                  `json:"applyUrl"`
	ATS            atsenum.ATS             `json:"ats"`
	Status         jobstatusenum.JobStatus `json:"status"`
	JdText         string                  `json:"jdText"`
	FirstSeenAt    time.Time               `json:"firstSeenAt"`
	ClosedAt       *time.Time              `json:"closedAt" extensions:"x-nullable"`
}

type JobService interface {
	GetJob(ctx context.Context, userId string, id string) (JobResponse, httperror.AppError)
}

type jobService struct {
	jobRepo     repository.JobRepository
	companyRepo repository.CompanyRepository
	plans       plan.Gate
}

func NewJobService(jobRepo repository.JobRepository, companyRepo repository.CompanyRepository, plans plan.Gate) JobService {
	return &jobService{
		jobRepo:     jobRepo,
		companyRepo: companyRepo,
		plans:       plans,
	}
}

func (s *jobService) GetJob(ctx context.Context, userId string, id string) (JobResponse, httperror.AppError) {
	job, err := s.jobRepo.GetById(ctx, id, nil)
	if err != nil {
		return JobResponse{}, err
	}

	if job == nil {
		return JobResponse{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgJobNotFound)
	}
	if err := s.plans.Show(ctx, userId, featureenum.JOB_VIEWS, id); err != nil {
		return JobResponse{}, err
	}

	company, err := s.companyRepo.GetById(ctx, job.CompanyId, nil)
	if err != nil {
		return JobResponse{}, err
	}

	name := ""
	if company != nil {
		name = company.Name
	}

	locations := []string(job.Locations)
	if locations == nil {
		locations = []string{}
	}

	return JobResponse{
		Id: job.ID, CompanyId: job.CompanyId, CompanyName: name, Title: job.Title, Department: job.Department,
		Locations: locations, WorkMode: job.WorkMode, ExperienceText: job.ExperienceText, SalaryMin: job.SalaryMin,
		SalaryMax: job.SalaryMax, SalaryCurrency: job.SalaryCurrency, PostedAt: job.PostedAt, ApplyURL: job.ApplyURL,
		ATS: job.ATS, Status: job.Status, JdText: job.JdText, FirstSeenAt: job.FirstSeenAt, ClosedAt: job.ClosedAt,
	}, nil
}
