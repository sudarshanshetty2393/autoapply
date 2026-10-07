package apply

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/answertypeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applicationoriginenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/questionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/applier"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/storage"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

const (
	reasonExtensionApplied = "applied with the browser extension"
	resumePathPrefix       = "/api/v1/extension/queue/"
)

type ExtensionAnswer struct {
	Question string `json:"question" validate:"required,max=500"`
	Value    string `json:"value" validate:"required,max=5000"`
}

// ExtensionCompleteRequest marks an item applied; answers typed in the form are saved to the answer bank.
type ExtensionCompleteRequest struct {
	Answers []ExtensionAnswer `json:"answers,omitempty" validate:"omitempty,dive"`
}

type FillAnswer struct {
	Key      string `json:"key"`
	Question string `json:"question"`
	Value    string `json:"value"`
}

// FillDataResponse is everything the extension needs to fill the form in the user's browser.
type FillDataResponse struct {
	Item       ManualItemResponse `json:"item"`
	ApplyURL   string             `json:"applyUrl"`
	Profile    map[string]string  `json:"profile"`
	Answers    []FillAnswer       `json:"answers"`
	ResumeURL  string             `json:"resumeUrl"`
	ResumeName string             `json:"resumeName"`
}

func (s *applyService) FillData(ctx context.Context, userId string, id string) (FillDataResponse, httperror.AppError) {
	item, err := s.GetManualItem(ctx, userId, id)
	if err != nil {
		return FillDataResponse{}, err
	}

	profile, err := s.repo.ProfileRepository.GetByUserId(ctx, userId, nil)
	if err != nil {
		return FillDataResponse{}, err
	}
	if profile == nil {
		profile = &entity.Profile{}
	}

	answers, err := s.repo.AnswerRepository.GetAllByUserId(ctx, userId, nil)
	if err != nil {
		return FillDataResponse{}, err
	}

	resp := FillDataResponse{
		Item: item, ApplyURL: item.Job.ApplyURL, Profile: ProfileFields(*profile), Answers: make([]FillAnswer, 0, len(answers)),
		ResumeURL: resumePathPrefix + id + "/resume",
	}

	for _, a := range answers {
		if strings.TrimSpace(a.Value) != "" {
			resp.Answers = append(resp.Answers, FillAnswer{Key: a.Key, Question: a.Question, Value: a.Value})
		}
	}

	if version, err := s.repo.ResumeVersionRepository.GetById(ctx, item.Resume.VersionId, nil); err != nil {
		return FillDataResponse{}, err
	} else if version != nil {
		resp.ResumeName = version.FileName
	}

	return resp, nil
}

// ResumeDownload is a resume file with the name it was uploaded under.
type ResumeDownload struct {
	storage.FileObject
	FileName string
}

// ResumeFile streams the exact resume version chosen for this item.
func (s *applyService) ResumeFile(ctx context.Context, userId string, id string) (ResumeDownload, httperror.AppError) {
	item, err := s.repo.ManualApplyRepository.GetById(ctx, userId, id, nil)
	if err != nil {
		return ResumeDownload{}, err
	}
	if item == nil {
		return ResumeDownload{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgItemNotFound)
	}

	version, err := s.repo.ResumeVersionRepository.GetById(ctx, item.ResumeVersionId, nil)
	if err != nil {
		return ResumeDownload{}, err
	}
	if version == nil {
		return ResumeDownload{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgItemNotFound)
	}

	file, err := s.files.Get(ctx, version.StorageKey)
	if err != nil {
		return ResumeDownload{}, err
	}

	return ResumeDownload{FileObject: file, FileName: version.FileName}, nil
}

// CompleteFromExtension saves the answers typed in the form, then records the application.
func (s *applyService) CompleteFromExtension(
	ctx context.Context, userId string, id string, req ExtensionCompleteRequest,
) (ManualItemResponse, httperror.AppError) {
	if len(req.Answers) > s.settings.MaxNewAnswers {
		return ManualItemResponse{}, httperror.NewHTTPError(httperror.BAD_REQUEST,
			fmt.Sprintf(MsgTooManyAnswers, s.settings.MaxNewAnswers))
	}

	saveAnswers := func(tx *gorm.DB, item entity.ManualApplyItem) httperror.AppError {
		company, err := s.repo.CompanyRepository.GetById(ctx, item.CompanyId, tx)
		if err != nil {
			return err
		}

		name := ""
		if company != nil {
			name = company.Name
		}

		for _, a := range req.Answers {
			if err := s.saveTypedAnswer(ctx, tx, userId, name, a); err != nil {
				return err
			}
		}

		return nil
	}

	return s.closeItemWith(ctx, userId, id, manualstatusenum.APPLIED, matchstatusenum.APPLIED, reasonExtensionApplied,
		applicationoriginenum.EXTENSION, saveAnswers)
}

// saveTypedAnswer stores one answer typed in the form and closes the matching inbox question.
func (s *applyService) saveTypedAnswer(
	ctx context.Context, tx *gorm.DB, userId string, company string, a ExtensionAnswer,
) httperror.AppError {
	value := strings.TrimSpace(a.Value)
	if len(value) > s.maxAnswerLength {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, MsgAnswerTooLong)
	}

	questionKey := QuestionKey(a.Question, company)
	if questionKey == "" || value == "" {
		return nil
	}

	key := answerKeyFor(questionKey)

	question, err := s.repo.UnansweredQuestionRepository.GetByKey(ctx, userId, questionKey, tx)
	if err != nil {
		return err
	}
	if question != nil && question.AnswerKey != nil {
		key = *question.AnswerKey
	}

	answer, err := s.repo.AnswerRepository.GetByKey(ctx, userId, key, tx)
	if err != nil {
		return err
	}
	if answer == nil {
		answer = &entity.Answer{
			UserId: userId, Key: key, Question: questionText(a.Question, company), Type: answertypeenum.TEXT,
			Variants: entity.StringMap{},
		}
	}

	answer.Value = value
	if _, err := s.repo.AnswerRepository.Save(ctx, *answer, tx); err != nil {
		return err
	}

	if question == nil {
		return nil
	}

	now := s.now()
	question.Status, question.AnswerKey, question.AnsweredAt = questionstatusenum.ANSWERED, &key, &now
	_, err = s.repo.UnansweredQuestionRepository.Save(ctx, *question, tx)

	return err
}

// ProfileFields lists every profile value the extension can type into a form.
func ProfileFields(p entity.Profile) map[string]string {
	keys := append([]string{keyPhoneLocal, keyPhoneCountry, keyPreferredName}, profileKeys...)
	fields := make(map[string]string, len(keys))

	for _, k := range keys {
		if v, ok := profileValue(p, k, applier.Field{}); ok && v != "" && v != applier.DeclineValue {
			fields[k] = v
		}
	}

	return fields
}
