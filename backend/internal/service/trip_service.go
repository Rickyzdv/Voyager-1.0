package service

import (
	"backend/internal/models"
	"backend/internal/repository"
	"errors"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"
)

var (
	ErrTripNotFound = errors.New("trip no encontrado")
)

type TripService struct {
	repo *repository.TripRepository
}

type TripListOptions struct {
	Sort   string
	UserID *uint
	Tag    string
}

func NewTripService(repo *repository.TripRepository) *TripService {
	return &TripService{repo: repo}
}

func (s *TripService) GetAll() ([]models.Trip, error) {
	return s.List(TripListOptions{})
}

func (s *TripService) List(opts TripListOptions) ([]models.Trip, error) {
	// Si el sort es "popular", no ordenamos en SQL, solo por fecha si viene "recent".
	baseSort := opts.Sort
	if opts.Sort == "popular" {
		baseSort = "" // sin ORDER BY en SQL
	}

	trips, err := s.repo.List(baseSort, opts.UserID, opts.Tag)
	if err != nil {
		return nil, err
	}

	// Orden extra en memoria
	switch opts.Sort {
	case "popular":
		sort.Slice(trips, func(i, j int) bool {
			return trips[i].FavoritesCount > trips[j].FavoritesCount
		})
	case "recent":
		// Ya vienen ordenados por created_at DESC desde el repo.
	}

	return trips, nil
}

func (s *TripService) GetByID(id uint) (*models.Trip, error) {
	trip, err := s.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTripNotFound
		}
		return nil, err
	}
	return trip, nil
}

func (s *TripService) GetByUserID(userID uint) ([]models.Trip, error) {
	return s.repo.GetByUserID(userID)
}

// ===========================================
// Inputs
// ===========================================

type CreateTripInput struct {
	PlaceID uint

	Title       string
	Description string
	StartDate   *time.Time
	EndDate     *time.Time

	Tags           string
	BudgetLevel    string
	CoverImagePath *string
}

type UpdateTripInput struct {
	PlaceID *uint

	Title       *string
	Description *string
	StartDate   *time.Time
	EndDate     *time.Time
	Tags        *string
	BudgetLevel *string
}

// ===========================================
// Create
// ===========================================

func (s *TripService) Create(userID uint, input CreateTripInput) (*models.Trip, error) {
	if input.PlaceID == 0 {
		return nil, errors.New("place_id es obligatorio")
	}

	trip := &models.Trip{
		UserID:      userID,
		PlaceID:     input.PlaceID,
		Title:       input.Title,
		Description: input.Description,

		Tags:        input.Tags,
		BudgetLevel: input.BudgetLevel,
	}

	if input.StartDate != nil {
		trip.StartDate = *input.StartDate
	}

	if input.EndDate != nil {
		trip.EndDate = *input.EndDate
	}

	if input.CoverImagePath != nil {
		trip.CoverImagePath = *input.CoverImagePath
	}

	// Calcular duración si tenemos ambas fechas
	if input.StartDate != nil && input.EndDate != nil {
		start := truncateToDate(*input.StartDate)
		end := truncateToDate(*input.EndDate)

		if end.Before(start) {
			return nil, errors.New("end_date must be after or equal to start_date")
		}

		diff := end.Sub(start)
		days := int(diff.Hours()/24) + 1 // inclusivo
		trip.DurationDays = days
	}

	if err := s.repo.Create(trip); err != nil {
		return nil, err
	}

	return trip, nil
}

// ===========================================
// Delete
// ===========================================

func (s *TripService) Delete(userID, id uint) error {
	if err := s.repo.DeleteByIDAndUser(id, userID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrTripNotFound
		}
		return err
	}
	return nil
}

// ===========================================
// Update cover image
// ===========================================

func (s *TripService) UpdateCoverImage(userID, tripID uint, imagePath string) (*models.Trip, error) {
	trip, err := s.repo.GetByID(tripID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTripNotFound
		}
		return nil, err
	}

	// Solo el dueño puede cambiar la imagen
	if trip.UserID != userID {
		return nil, ErrTripNotFound
	}

	trip.CoverImagePath = imagePath

	if err := s.repo.Update(trip); err != nil {
		return nil, err
	}

	return trip, nil
}

// ===========================================
// Update
// ===========================================

func (s *TripService) Update(userID, id uint, input UpdateTripInput) (*models.Trip, error) {
	trip, err := s.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTripNotFound
		}
		return nil, err
	}

	// Solo el dueño puede editar
	if trip.UserID != userID {
		return nil, ErrTripNotFound
	}

	// Campos opcionales
	if input.PlaceID != nil {
		trip.PlaceID = *input.PlaceID
	}
	if input.Title != nil {
		trip.Title = *input.Title
	}
	if input.Description != nil {
		trip.Description = *input.Description
	}
	if input.StartDate != nil {
		trip.StartDate = truncateToDate(*input.StartDate)
	}
	if input.EndDate != nil {
		trip.EndDate = truncateToDate(*input.EndDate)
	}
	if input.Tags != nil {
		trip.Tags = strings.TrimSpace(*input.Tags)
	}
	if input.BudgetLevel != nil {
		trip.BudgetLevel = strings.TrimSpace(*input.BudgetLevel)
	}

	// Recalcular duración si hay ambas fechas
	trip.DurationDays = 0
	if !trip.StartDate.IsZero() && !trip.EndDate.IsZero() {
		start := truncateToDate(trip.StartDate)
		end := truncateToDate(trip.EndDate)

		if end.Before(start) {
			return nil, errors.New("end_date must be after or equal to start_date")
		}

		diff := end.Sub(start)
		days := int(diff.Hours()/24) + 1
		trip.DurationDays = days
	}

	if err := s.repo.Update(trip); err != nil {
		return nil, err
	}

	return trip, nil
}

func truncateToDate(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}
