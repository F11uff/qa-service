package service

import (
    "context"
    "errors"
    "qa-service/internal/domain"
    "qa-service/internal/repository"
    "time"
)

type answerService struct {
    answerReader   repository.AnswerReader
    answerWriter   repository.AnswerWriter
    questionReader repository.QuestionReader
}

func NewAnswerService(
    answerRepo repository.AnswerRepository,
    questionRepo repository.QuestionRepository,
) AnswerService {
    return &answerService{
        answerReader:   answerRepo,
        answerWriter:   answerRepo,
        questionReader: questionRepo,
    }
}

func NewAnswerServiceWithSeparateDeps(
    answerReader repository.AnswerReader,
    answerWriter repository.AnswerWriter,
    questionReader repository.QuestionReader,
) AnswerService {
    return &answerService{
        answerReader:   answerReader,
        answerWriter:   answerWriter,
        questionReader: questionReader,
    }
}

func (s *answerService) CreateAnswer(ctx context.Context, questionID uint, userID, text string) (*domain.Answer, error) {
    if text == "" {
        return nil, errors.New("answer text cannot be empty")
    }

    if userID == "" {
        return nil, errors.New("user ID cannot be empty")
    }

    // Проверяем существование вопроса
    _, err := s.questionReader.FindByID(ctx, questionID)
    if err != nil {
        return nil, errors.New("question not found")
    }

    answer := &domain.Answer{
        QuestionID: questionID,
        UserID:     userID,
        Text:       text,
        CreatedAt:  time.Now(),
    }

    if err := s.answerWriter.Create(ctx, answer); err != nil {
        return nil, err
    }

    return answer, nil
}

func (s *answerService) GetAnswer(ctx context.Context, id uint) (*domain.Answer, error) {
    return s.answerReader.FindByID(ctx, id)
}

func (s *answerService) DeleteAnswer(ctx context.Context, id uint) error {
    return s.answerWriter.Delete(ctx, id)
}