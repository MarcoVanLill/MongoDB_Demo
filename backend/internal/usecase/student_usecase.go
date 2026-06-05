package usecase

import (
	"context"
	"strings"
	"time"

	"github.com/marcovanlill/mongodb-demo/backend/internal/domain"
)

type StudentRepository interface {
	Create(ctx context.Context, student *domain.Student) (*domain.Student, error)
	List(ctx context.Context) ([]domain.Student, error)
	GetByID(ctx context.Context, id string) (*domain.Student, error)
	Update(ctx context.Context, id string, student *domain.Student) (*domain.Student, error)
	Delete(ctx context.Context, id string) error
}

type StudentUsecase interface {
	CreateStudent(ctx context.Context, input StudentInput) (*domain.Student, error)
	ListStudents(ctx context.Context) ([]domain.Student, error)
	GetStudentByID(ctx context.Context, id string) (*domain.Student, error)
	UpdateStudent(ctx context.Context, id string, input StudentInput) (*domain.Student, error)
	DeleteStudent(ctx context.Context, id string) error
}

type StudentInput struct {
	StudentNumber string
	FirstName     string
	LastName      string
	Email         string
	Course        string
	YearLevel     int
}

type studentUsecase struct {
	repository StudentRepository
	timeout    time.Duration
}

func NewStudentUsecase(repository StudentRepository) StudentUsecase {
	return &studentUsecase{
		repository: repository,
		timeout:    5 * time.Second,
	}
}

func (u *studentUsecase) CreateStudent(ctx context.Context, input StudentInput) (*domain.Student, error) {
	// The use case owns validation and normalization instead of pushing that into handlers or Mongo code.
	normalizedInput, err := normalizeAndValidate(input)
	if err != nil {
		return nil, err
	}

	// Timeouts keep requests from hanging indefinitely if a database call stalls.
	timeoutCtx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	now := time.Now().UTC()
	student := &domain.Student{
		StudentNumber: normalizedInput.StudentNumber,
		FirstName:     normalizedInput.FirstName,
		LastName:      normalizedInput.LastName,
		Email:         normalizedInput.Email,
		Course:        normalizedInput.Course,
		YearLevel:     normalizedInput.YearLevel,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	return u.repository.Create(timeoutCtx, student)
}

func (u *studentUsecase) ListStudents(ctx context.Context) ([]domain.Student, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	return u.repository.List(timeoutCtx)
}

func (u *studentUsecase) GetStudentByID(ctx context.Context, id string) (*domain.Student, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	return u.repository.GetByID(timeoutCtx, id)
}

func (u *studentUsecase) UpdateStudent(ctx context.Context, id string, input StudentInput) (*domain.Student, error) {
	normalizedInput, err := normalizeAndValidate(input)
	if err != nil {
		return nil, err
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	// CreatedAt stays untouched; only the mutable fields and UpdatedAt change during an update.
	student := &domain.Student{
		StudentNumber: normalizedInput.StudentNumber,
		FirstName:     normalizedInput.FirstName,
		LastName:      normalizedInput.LastName,
		Email:         normalizedInput.Email,
		Course:        normalizedInput.Course,
		YearLevel:     normalizedInput.YearLevel,
		UpdatedAt:     time.Now().UTC(),
	}

	return u.repository.Update(timeoutCtx, id, student)
}

func (u *studentUsecase) DeleteStudent(ctx context.Context, id string) error {
	timeoutCtx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	return u.repository.Delete(timeoutCtx, id)
}

func normalizeAndValidate(input StudentInput) (StudentInput, error) {
	// MongoDB is flexible, but the API still enforces a clean and consistent student shape.
	normalized := StudentInput{
		StudentNumber: strings.TrimSpace(input.StudentNumber),
		FirstName:     strings.TrimSpace(input.FirstName),
		LastName:      strings.TrimSpace(input.LastName),
		Email:         strings.ToLower(strings.TrimSpace(input.Email)),
		Course:        strings.TrimSpace(input.Course),
		YearLevel:     input.YearLevel,
	}

	if normalized.StudentNumber == "" ||
		normalized.FirstName == "" ||
		normalized.LastName == "" ||
		normalized.Email == "" ||
		normalized.Course == "" ||
		normalized.YearLevel < 1 {
		return StudentInput{}, domain.ErrInvalidStudentData
	}

	return normalized, nil
}
