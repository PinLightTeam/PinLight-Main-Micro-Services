package category

import (
	"context"
)

// Repository интерфейс для слоя репозитория
type Repository interface {
	Create(ctx context.Context, data *Category) (*Category, error)
	GetByName(ctx context.Context, name string) (*Category, error)
	GetByID(ctx context.Context, id uint) (*Category, error)
	Exist(ctx context.Context, id int) (bool, error)
	GetAll(ctx context.Context) ([]*Category, error)
	// ListAll отдаёт категории вместе с выключенными: админке нужны все,
	// а GetAll фильтрует по is_active для публичного API.
	ListAll(ctx context.Context) ([]*Category, error)
	// Search — то же, но с отбором по названию и ограничением количества.
	// Нужен выпадающему списку: грузить весь справочник ради подсказки
	// незачем. Пустой запрос и limit 0 равнозначны ListAll.
	Search(ctx context.Context, query string, limit int) ([]*Category, error)
	Update(ctx context.Context, data *Category) (*Category, error)
	// Delete физически удаляет категорию. Метки на неё ссылаются,
	// поэтому вызывать можно только после проверки отсутствия ссылок.
	Delete(ctx context.Context, id uint) error
	// CountMarks считает метки категории: удалять занятую нельзя.
	CountMarks(ctx context.Context, id uint) (int64, error)
}
