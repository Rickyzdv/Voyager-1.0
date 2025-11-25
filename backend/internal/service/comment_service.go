package service

import (
	"context"
	"errors"

	"backend/internal/models"
	"backend/internal/repository"
)

type CommentService struct {
	repo *repository.CommentRepository
}

func NewCommentService(repo *repository.CommentRepository) *CommentService {
	return &CommentService{repo: repo}
}

func (s *CommentService) ListByExperience(experienceID uint) ([]models.Comment, error) {
	return s.repo.ListByExperience(experienceID)
}

// Crea un comentario nuevo para una experiencia
func (s *CommentService) CreateComment(ctx context.Context, userID, experienceID uint, content string) (*models.Comment, error) {
	if content == "" {
		return nil, errors.New("content is required")
	}

	comment := &models.Comment{
		UserID:       userID,
		ExperienceID: experienceID,
		Content:      content,
	}

	if err := s.repo.Create(ctx, comment); err != nil {
		return nil, err
	}

	return comment, nil
}
