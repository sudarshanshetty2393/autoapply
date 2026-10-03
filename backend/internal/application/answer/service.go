package answer

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/answertypeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

var keyPattern = regexp.MustCompile(`^[a-z0-9_]{2,50}$`)

type AnswerService interface {
	ListAnswers(ctx context.Context, userId string) ([]AnswerResponse, httperror.AppError)
	SaveAnswer(ctx context.Context, userId string, req SaveAnswerRequest) (AnswerResponse, httperror.AppError)
	DeleteAnswer(ctx context.Context, userId string, key string) httperror.AppError
}

type answerService struct {
	answerRepo      repository.AnswerRepository
	maxAnswerLength int
}

func NewAnswerService(answerRepo repository.AnswerRepository, maxAnswerLength int) AnswerService {
	return &answerService{
		answerRepo:      answerRepo,
		maxAnswerLength: maxAnswerLength,
	}
}

// ListAnswers returns the answer bank, creating the default questions for a new user.
func (s *answerService) ListAnswers(ctx context.Context, userId string) ([]AnswerResponse, httperror.AppError) {
	count, err := s.answerRepo.CountByUserId(ctx, userId, nil)
	if err != nil {
		return nil, err
	}

	if count == 0 {
		defaults := make([]entity.Answer, 0, len(DefaultAnswers))
		for _, d := range DefaultAnswers {
			defaults = append(defaults, entity.Answer{UserId: userId, Key: d.Key, Question: d.Question, Type: d.Type, Variants: entity.StringMap{}})
		}

		if err := s.answerRepo.CreateMany(ctx, defaults, nil); err != nil {
			return nil, err
		}

		logger.GetLogger().InfoCtx(ctx, "created %d default answers for user %s", len(defaults), userId)
	}

	answers, err := s.answerRepo.GetAllByUserId(ctx, userId, nil)
	if err != nil {
		return nil, err
	}

	resp := make([]AnswerResponse, 0, len(answers))
	for _, a := range answers {
		resp = append(resp, toAnswerResponse(a))
	}

	return resp, nil
}

// SaveAnswer creates or updates the answer with req.Key.
func (s *answerService) SaveAnswer(ctx context.Context, userId string, req SaveAnswerRequest) (AnswerResponse, httperror.AppError) {
	if err := s.validate(&req); err != nil {
		return AnswerResponse{}, err
	}

	existing, err := s.answerRepo.GetByKey(ctx, userId, req.Key, nil)
	if err != nil {
		return AnswerResponse{}, err
	}

	answer := entity.Answer{UserId: userId, Key: req.Key}
	if existing != nil {
		answer = *existing
	}

	answer.Question = req.Question
	answer.Type = req.Type
	answer.Options = req.Options
	answer.Value = req.Value
	answer.Variants = entity.StringMap(req.Variants)

	saved, err := s.answerRepo.Save(ctx, answer, nil)
	if err != nil {
		return AnswerResponse{}, err
	}

	return toAnswerResponse(saved), nil
}

func (s *answerService) DeleteAnswer(ctx context.Context, userId string, key string) httperror.AppError {
	deleted, err := s.answerRepo.DeleteByKey(ctx, userId, key, nil)
	if err != nil {
		return err
	}

	if !deleted {
		return httperror.NewHTTPError(httperror.NOT_FOUND, MsgAnswerNotFound)
	}

	return nil
}

func (s *answerService) validate(req *SaveAnswerRequest) httperror.AppError {
	req.Key = strings.TrimSpace(req.Key)
	req.Value = strings.TrimSpace(req.Value)

	if !keyPattern.MatchString(req.Key) {
		return badRequest("key must be 2-50 characters of a-z, 0-9 and _")
	}

	if len(req.Value) > s.maxAnswerLength {
		return badRequest(fmt.Sprintf("value must be at most %d characters", s.maxAnswerLength))
	}

	switch req.Type {
	case answertypeenum.YES_NO:
		req.Options = []string{AnswerYes, AnswerNo}
		if req.Value != "" && req.Value != AnswerYes && req.Value != AnswerNo {
			return badRequest("value must be Yes or No")
		}
	case answertypeenum.CHOICE:
		if len(req.Options) < 2 || len(req.Options) > MaxOptions {
			return badRequest(fmt.Sprintf("options must have 2-%d entries", MaxOptions))
		}
		if req.Value != "" && !slices.Contains(req.Options, req.Value) {
			return badRequest("value must be one of the options")
		}
	default:
		req.Options = []string{}
	}

	if len(req.Variants) > MaxVariants {
		return badRequest(fmt.Sprintf("at most %d variants", MaxVariants))
	}

	for tag, text := range req.Variants {
		if strings.TrimSpace(tag) == "" || len(tag) > MaxVariantKeyLen {
			return badRequest(fmt.Sprintf("variant names must be 1-%d characters", MaxVariantKeyLen))
		}
		if len(text) > s.maxAnswerLength {
			return badRequest(fmt.Sprintf("variant %q must be at most %d characters", tag, s.maxAnswerLength))
		}
	}

	if req.Variants == nil {
		req.Variants = map[string]string{}
	}

	return nil
}

func toAnswerResponse(a entity.Answer) AnswerResponse {
	options := []string(a.Options)
	if options == nil {
		options = []string{}
	}

	variants := map[string]string(a.Variants)
	if variants == nil {
		variants = map[string]string{}
	}

	return AnswerResponse{
		Key:       a.Key,
		Question:  a.Question,
		Type:      a.Type,
		Options:   options,
		Value:     a.Value,
		Variants:  variants,
		UpdatedAt: a.UpdatedAt,
	}
}

func badRequest(message string) httperror.AppError {
	return httperror.NewHTTPError(httperror.BAD_REQUEST, message)
}
