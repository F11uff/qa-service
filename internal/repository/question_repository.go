package repository

import (
    "context"
    "qa-service/internal/domain"
    "gorm.io/gorm"
)

type questionRepo struct {
    db *gorm.DB
}

func NewQuestionRepository(db *gorm.DB) QuestionRepository {
    return &questionRepo{db: db}
}

func (r *questionRepo) FindAll(ctx context.Context) ([]domain.Question, error) {
    var questions []domain.Question
    err := r.db.WithContext(ctx).Find(&questions).Error
    return questions, err
}

func (r *questionRepo) FindByID(ctx context.Context, id uint) (*domain.Question, error) {
    var question domain.Question
    err := r.db.WithContext(ctx).Preload("Answers").First(&question, id).Error
    if err != nil {
        return nil, err
    }
    return &question, nil
}

func (r *questionRepo) Create(ctx context.Context, question *domain.Question) error {
    return r.db.WithContext(ctx).Create(question).Error
}

func (r *questionRepo) Delete(ctx context.Context, id uint) error {
    return r.db.WithContext(ctx).Delete(&domain.Question{}, id).Error
}