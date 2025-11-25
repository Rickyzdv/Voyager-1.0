// internal/service/contact_message_service.go
package service

import (
	"backend/internal/models"
	"backend/internal/repository"
)

type ContactMessageService struct {
	repo *repository.ContactMessageRepository
}

func NewContactMessageService(repo *repository.ContactMessageRepository) *ContactMessageService {
	return &ContactMessageService{repo: repo}
}

type CreateContactInput struct {
	Name          string
	Email         string
	Subject       string
	Message       string
	AcceptsPolicy bool
}

func (s *ContactMessageService) Create(input CreateContactInput) (*models.ContactMessage, error) {
	msg := &models.ContactMessage{
		Name:          input.Name,
		Email:         input.Email,
		Subject:       input.Subject,
		Message:       input.Message,
		AcceptsPolicy: input.AcceptsPolicy,
	}

	if err := s.repo.Create(msg); err != nil {
		return nil, err
	}

	return msg, nil
}
