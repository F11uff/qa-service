package handler


import (
    "context"
    "qa-service/internal/domain"
)

type QuestionReaderService interface {
    GetAllQuestions(ctx context.Context) ([]domain.Question, error)
    GetQuestion(ctx context.Context, id uint) (*domain.Question, error)
}

type QuestionWriterService interface {
    CreateQuestion(ctx context.Context, text string) (*domain.Question, error)
    DeleteQuestion(ctx context.Context, id uint) error
}

type AnswerReaderService interface {
    GetAnswer(ctx context.Context, id uint) (*domain.Answer, error)
}

type AnswerWriterService interface {
    CreateAnswer(ctx context.Context, questionID uint, userID, text string) (*domain.Answer, error)
    DeleteAnswer(ctx context.Context, id uint) error
}