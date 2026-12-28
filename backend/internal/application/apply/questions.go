package apply

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"

	"github.com/lib/pq"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/answertypeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualreasonenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/questionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/applier"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

const (
	answerKeyWords   = 5
	answerKeyHashLen = 6
	thisCompany      = "this company"
	yesNoOptions     = 2
)

// recordQuestions adds each unanswerable required field to the inbox (or bumps its count).
func (s *applyService) recordQuestions(ctx context.Context, tx *gorm.DB, in parkInput) (pq.StringArray, httperror.AppError) {
	ids := pq.StringArray{}

	for _, f := range in.missing {
		label := f.Label
		if label == "" {
			label = strings.TrimSpace(f.Name + " " + f.ElementId)
		}
		if len(label) > s.settings.MaxQuestionLength {
			label = label[:s.settings.MaxQuestionLength]
		}

		key := QuestionKey(label, in.companyName)
		if key == "" {
			continue
		}

		q, err := s.repo.UnansweredQuestionRepository.GetByKey(ctx, in.match.UserId, key, tx)
		if err != nil {
			return nil, err
		}

		if q == nil {
			q = &entity.UnansweredQuestion{UserId: in.match.UserId, QuestionKey: key, Label: label}
		} else {
			q.Occurrences++
		}

		q.Status, q.FieldKind = questionstatusenum.OPEN, string(f.Kind)
		if len(f.Options) > 0 {
			q.Options = f.Options
		}
		if q.Occurrences == 0 {
			q.Occurrences = 1
		}
		q.LastJobId, q.LastCompanyName = &in.job.ID, &in.companyName

		saved, err := s.repo.UnansweredQuestionRepository.Save(ctx, *q, tx)
		if err != nil {
			return nil, err
		}

		if !slices.Contains(ids, saved.ID) {
			ids = append(ids, saved.ID)
		}
	}

	return ids, nil
}

func (s *applyService) ListQuestions(
	ctx context.Context, userId string, req ListQuestionsRequest,
) ([]QuestionResponse, httperror.AppError) {
	status := questionstatusenum.OPEN
	if req.Status != "" {
		status = questionstatusenum.QuestionStatus(req.Status)
	}

	questions, err := s.repo.UnansweredQuestionRepository.List(ctx, userId, status, s.settings.MaxListItems, nil)
	if err != nil {
		return nil, err
	}

	resp := make([]QuestionResponse, 0, len(questions))
	for _, q := range questions {
		resp = append(resp, toQuestionResponse(q))
	}

	return resp, nil
}

// AnswerQuestion saves the answer to the answer bank (reused on every future form) and
// puts every queue item that was only waiting on answered questions back in the queue.
func (s *applyService) AnswerQuestion(
	ctx context.Context, userId string, id string, req AnswerQuestionRequest,
) (AnswerQuestionResponse, httperror.AppError) {
	value := strings.TrimSpace(req.Value)
	if len(value) > s.maxAnswerLength {
		return AnswerQuestionResponse{}, httperror.NewHTTPError(httperror.BAD_REQUEST, MsgAnswerTooLong)
	}

	var (
		question entity.UnansweredQuestion
		requeued int
	)

	err := s.repo.Transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		q, err := s.repo.UnansweredQuestionRepository.GetById(ctx, userId, id, tx)
		if err != nil {
			return err
		}
		if q == nil {
			return httperror.NewHTTPError(httperror.NOT_FOUND, MsgQuestionNotFound)
		}

		if len(q.Options) > 0 {
			option, ok := applier.PickOption(q.Options, value)
			if !ok || applier.NormalizeText(option) != applier.NormalizeText(value) {
				return httperror.NewHTTPError(httperror.BAD_REQUEST, MsgAnswerNotAnOption)
			}
			value = option
		}

		if err := s.saveToAnswerBank(ctx, tx, q, value); err != nil {
			return err
		}

		now := s.now()
		q.Status, q.AnsweredAt = questionstatusenum.ANSWERED, &now
		if question, err = s.repo.UnansweredQuestionRepository.Save(ctx, *q, tx); err != nil {
			return err
		}

		requeued, err = s.requeueWaiting(ctx, tx, userId, q.ID)
		return err
	})
	if err != nil {
		return AnswerQuestionResponse{}, err
	}

	logger.GetLogger().InfoCtx(ctx, "user %s answered question %s; %d applications back in the queue", userId, id, requeued)

	return AnswerQuestionResponse{Question: toQuestionResponse(question), Requeued: requeued}, nil
}

func (s *applyService) saveToAnswerBank(ctx context.Context, tx *gorm.DB, q *entity.UnansweredQuestion, value string) httperror.AppError {
	key := answerKeyFor(q.QuestionKey)
	if q.AnswerKey != nil {
		key = *q.AnswerKey
	}

	answer, err := s.repo.AnswerRepository.GetByKey(ctx, q.UserId, key, tx)
	if err != nil {
		return err
	}

	if answer == nil {
		company := ""
		if q.LastCompanyName != nil {
			company = *q.LastCompanyName
		}
		answer = &entity.Answer{
			UserId: q.UserId, Key: key, Question: questionText(q.Label, company), Type: answerTypeOf(q.Options),
			Options: q.Options, Variants: entity.StringMap{},
		}
	}

	answer.Value = value
	if _, err := s.repo.AnswerRepository.Save(ctx, *answer, tx); err != nil {
		return err
	}

	q.AnswerKey = &key

	return nil
}

// requeueWaiting moves NEEDS_INPUT items whose questions are now all answered back to the apply queue.
func (s *applyService) requeueWaiting(ctx context.Context, tx *gorm.DB, userId string, questionId string) (int, httperror.AppError) {
	items, err := s.repo.ManualApplyRepository.GetWaitingOn(ctx, userId, questionId, tx)
	if err != nil {
		return 0, err
	}

	requeued := 0
	for _, item := range items {
		questions, err := s.repo.UnansweredQuestionRepository.GetByIds(ctx, userId, item.QuestionIds, tx)
		if err != nil {
			return 0, err
		}

		if slices.ContainsFunc(questions, func(q entity.UnansweredQuestion) bool { return q.Status != questionstatusenum.ANSWERED }) {
			continue
		}

		if !s.settings.BotEnabled {
			// no bot to try again: the job stays in the list, its answers ready for the extension
			item.Reason, item.Detail = manualreasonenum.APPROVED, detailApproved
			if _, err := s.repo.ManualApplyRepository.Save(ctx, item, tx); err != nil {
				return 0, err
			}
			continue
		}

		now := s.now()
		item.Status, item.ResolvedAt = manualstatusenum.REQUEUED, &now
		if _, err := s.repo.ManualApplyRepository.Save(ctx, item, tx); err != nil {
			return 0, err
		}

		moved, err := s.repo.UserJobMatchRepository.UpdateStatus(ctx, item.MatchId,
			[]matchstatusenum.MatchStatus{matchstatusenum.NEEDS_INPUT}, matchstatusenum.QUEUED, nil, tx)
		if err != nil {
			return 0, err
		}
		if moved {
			requeued++
		}
	}

	return requeued, nil
}

// answerKeyFor makes a stable answer-bank key from the question, e.g. "q_how_did_you_hear_about_3fa2c1".
func answerKeyFor(questionKey string) string {
	words := strings.Fields(questionKey)
	if len(words) > answerKeyWords {
		words = words[:answerKeyWords]
	}

	sum := sha256.Sum256([]byte(questionKey))

	return "q_" + strings.Join(words, "_") + "_" + hex.EncodeToString(sum[:])[:answerKeyHashLen]
}

// questionText stores the question without the company's name so it matches other companies' forms.
func questionText(label string, company string) string {
	if company == "" {
		return label
	}

	idx := strings.Index(strings.ToLower(label), strings.ToLower(company))
	if idx < 0 {
		return label
	}

	return label[:idx] + thisCompany + label[idx+len(company):]
}

func answerTypeOf(options []string) answertypeenum.AnswerType {
	if len(options) == 0 {
		return answertypeenum.TEXT
	}

	yes, yesOk := applier.PickOption(options, answerYes)
	no, noOk := applier.PickOption(options, answerNo)
	if len(options) == yesNoOptions && yesOk && noOk && yes != no {
		return answertypeenum.YES_NO
	}

	return answertypeenum.CHOICE
}

func toQuestionResponse(q entity.UnansweredQuestion) QuestionResponse {
	options := []string(q.Options)
	if options == nil {
		options = []string{}
	}

	return QuestionResponse{
		Id: q.ID, Label: q.Label, FieldKind: q.FieldKind, Options: options, Status: q.Status, Occurrences: q.Occurrences,
		LastCompany: q.LastCompanyName, AnswerKey: q.AnswerKey, UpdatedAt: q.UpdatedAt,
	}
}
