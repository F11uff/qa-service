package service

import (
    "context"
    "qa-service/internal/domain"
)

type QuestionReader interface {
    GetAllQuestions(ctx context.Context) ([]domain.Question, error)
    GetQuestion(ctx context.Context, id uint) (*domain.Question, error)
}

type QuestionWriter interface {
    CreateQuestion(ctx context.Context, text string) (*domain.Question, error)
    DeleteQuestion(ctx context.Context, id uint) error
}

type QuestionService interface {
    QuestionReader
    QuestionWriter
}

type AnswerReader interface {
    GetAnswer(ctx context.Context, id uint) (*domain.Answer, error)
}

type AnswerWriter interface {
    CreateAnswer(ctx context.Context, questionID uint, userID, text string) (*domain.Answer, error)
    DeleteAnswer(ctx context.Context, id uint) error
}

type AnswerService interface {
    AnswerReader
    AnswerWriter
}