package category

import (
	"context"
	"errors"
	"regexp"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/storage"
)

type Service struct {
	categoryRepo Repository
	store        storage.Storage
}

func NewService(categoryRepo Repository) *Service {
	return &Service{
		categoryRepo: categoryRepo,
	}
}

type CreateCategoryParams struct {
	CategoryName string
	Color        string
	FileName     string
	Icon         string
}

func (s *Service) Create(ctx context.Context, input CreateCategoryParams) (*Category, error) {
	if err := s.validateInput(input); err != nil {
		return nil, err
	}

	// 2. Проверка бизнес-правил (уникальность)
	if err := s.checkUniqueness(ctx, input.CategoryName); err != nil {
		return nil, err
	}

	// 3. Создание категории
	category := &Category{
		CategoryName: input.CategoryName,
		Color:        input.Color,
		Icon:         input.Icon,
		IsActive:     true,
	}

	created, err := s.categoryRepo.Create(ctx, category)
	if err != nil {
		return nil, ErrDatabaseQuery("create category", err)
	}

	return created, nil
}

func (s *Service) GetAll(ctx context.Context) ([]*Category, error) {
	objs, err := s.categoryRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	return objs, nil
}

// UpdateCategoryParams — изменение категории. Пустые поля означают
// «не трогать»: админка может менять только цвет, не присылая остального.
type UpdateCategoryParams struct {
	ID           uint
	CategoryName *string
	Color        *string
	Icon         *string
	IsActive     *bool
}

func (s *Service) ListAll(ctx context.Context) ([]*Category, error) {
	return s.categoryRepo.ListAll(ctx)
}

// Search — категории по части названия, не больше limit штук.
// Пустой запрос и limit 0 равнозначны ListAll.
func (s *Service) Search(ctx context.Context, query string, limit int) ([]*Category, error) {
	return s.categoryRepo.Search(ctx, query, limit)
}

func (s *Service) GetByID(ctx context.Context, id uint) (*Category, error) {
	return s.categoryRepo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, input UpdateCategoryParams) (*Category, error) {
	current, err := s.categoryRepo.GetByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}

	if input.CategoryName != nil && *input.CategoryName != current.CategoryName {
		name := *input.CategoryName
		if name == "" {
			return nil, ErrCategoryNameRequired()
		}
		if len(name) > 64 {
			return nil, ErrCategoryNameTooLong(name)
		}
		if err := s.checkUniqueness(ctx, name); err != nil {
			return nil, err
		}
		current.CategoryName = name
	}

	if input.Color != nil {
		color := *input.Color
		if color == "" {
			return nil, ErrCategoryColorRequired()
		}
		if !s.isValidHexColor(color) {
			return nil, ErrCategoryColorInvalid(color)
		}
		current.Color = color
	}

	if input.Icon != nil {
		current.Icon = *input.Icon
	}
	if input.IsActive != nil {
		current.IsActive = *input.IsActive
	}

	updated, err := s.categoryRepo.Update(ctx, current)
	if err != nil {
		return nil, ErrDatabaseQuery("update category", err)
	}
	return updated, nil
}

// Delete удаляет категорию, если на неё не ссылается ни одна метка.
//
// Занятую категорию не удаляем даже при наличии прав: внешний ключ не даст,
// а метки остались бы без категории. Для вывода из обращения есть is_active.
func (s *Service) Delete(ctx context.Context, id uint) error {
	if _, err := s.categoryRepo.GetByID(ctx, id); err != nil {
		return err
	}

	marks, err := s.categoryRepo.CountMarks(ctx, id)
	if err != nil {
		return ErrDatabaseQuery("count marks by category", err)
	}
	if marks > 0 {
		return ErrCategoryInUse(id, marks)
	}

	if err := s.categoryRepo.Delete(ctx, id); err != nil {
		return ErrDatabaseQuery("delete category", err)
	}
	return nil
}

// validateInput - валидация формата и содержимого данных
func (s *Service) validateInput(input CreateCategoryParams) error {
	// Валидация имени
	if input.CategoryName == "" {
		return ErrCategoryNameRequired()
	}
	if len(input.CategoryName) > 64 {
		return ErrCategoryNameTooLong(input.CategoryName)
	}

	// Валидация цвета
	if input.Color == "" {
		return ErrCategoryColorRequired()
	}
	if !s.isValidHexColor(input.Color) {
		return ErrCategoryColorInvalid(input.Color)
	}

	return nil
}

// checkUniqueness - проверка бизнес-правила уникальности
func (s *Service) checkUniqueness(ctx context.Context, name string) error {
	existing, err := s.categoryRepo.GetByName(ctx, name)
	if err != nil {
		// Проверяем ПО ТИПУ, а не по значению
		var notFoundErr *apperror.NotFoundError
		if !errors.As(err, &notFoundErr) {
			// Это НЕ NotFoundError - значит реальная ошибка БД
			return ErrDatabaseQuery("get category by name", err)
		}
	}
	if existing != nil {
		return ErrCategoryAlreadyExists(name)
	}
	return nil
}

// Вспомогательные методы

func (s *Service) isValidHexColor(color string) bool {
	hexColorRegex := regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
	return hexColorRegex.MatchString(color)
}
