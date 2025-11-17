package repository

import (
    "context"
    "qa-service/internal/domain"
)

type QuestionReader interface {
    FindAll(ctx context.Context) ([]domain.Question, error)
    FindByID(ctx context.Context, id uint) (*domain.Question, error)
}

type QuestionWriter interface {
    Create(ctx context.Context, question *domain.Question) error
    Delete(ctx context.Context, id uint) error
}

type QuestionRepository interface {
    QuestionReader
    QuestionWriter
}

type AnswerReader interface {
    FindByID(ctx context.Context, id uint) (*domain.Answer, error)
    FindByQuestionID(ctx context.Context, questionID uint) ([]domain.Answer, error)
}

type AnswerWriter interface {
    Create(ctx context.Context, answer *domain.Answer) error
    Delete(ctx context.Context, id uint) error
}

type AnswerRepository interface {
    AnswerReader
    AnswerWriter
}