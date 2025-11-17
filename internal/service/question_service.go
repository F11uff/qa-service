package service

import (
    "context"
    "errors"
    "qa-service/internal/domain"
    "qa-service/internal/repository"
    "time"
)

type questionService struct {
    questionReader repository.QuestionReader
    questionWriter repository.QuestionWriter
}

func NewQuestionService(questionRepo repository.QuestionRepository) QuestionService {
    return &questionService{
        questionReader: questionRepo,
        questionWriter: questionRepo,
    }
}

func NewQuestionServiceWithSeparateDeps(
    reader repository.QuestionReader,
    writer repository.QuestionWriter,
) QuestionService {
    return &questionService{
        questionReader: reader,
        questionWriter: writer,
    }
}

func (s *questionService) GetAllQuestions(ctx context.Context) ([]domain.Question, error) {
    return s.questionReader.FindAll(ctx)
}

func (s *questionService) GetQuestion(ctx context.Context, id uint) (*domain.Question, error) {
    return s.questionReader.FindByID(ctx, id)
}

func (s *questionService) CreateQuestion(ctx context.Context, text string) (*domain.Question, error) {
    if text == "" {
        return nil, errors.New("question text cannot be empty")
    }

    question := &domain.Question{
        Text:      text,
        CreatedAt: time.Now(),
    }

    if err := s.questionWriter.Create(ctx, question); err != nil {
        return nil, err
    }

    return question, nil
}

func (s *questionService) DeleteQuestion(ctx context.Context, id uint) error {
    return s.questionWriter.Delete(ctx, id)
}