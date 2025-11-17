package repository

import (
    "context"
    "qa-service/internal/domain"
    "gorm.io/gorm"
)

type answerRepo struct {
    db *gorm.DB
}

func NewAnswerRepository(db *gorm.DB) AnswerRepository {
    return &answerRepo{db: db}
}

func (r *answerRepo) Create(ctx context.Context, answer *domain.Answer) error {
    return r.db.WithContext(ctx).Create(answer).Error
}

func (r *answerRepo) FindByID(ctx context.Context, id uint) (*domain.Answer, error) {
    var answer domain.Answer
    err := r.db.WithContext(ctx).First(&answer, id).Error
    if err != nil {
        return nil, err
    }
    return &answer, nil
}

func (r *answerRepo) Delete(ctx context.Context, id uint) error {
    return r.db.WithContext(ctx).Delete(&domain.Answer{}, id).Error
}

func (r *answerRepo) FindByQuestionID(ctx context.Context, questionID uint) ([]domain.Answer, error) {
    var answers []domain.Answer
    err := r.db.WithContext(ctx).Where("question_id = ?", questionID).Find(&answers).Error
    return answers, err
}