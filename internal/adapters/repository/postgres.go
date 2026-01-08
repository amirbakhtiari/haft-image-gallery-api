package repository

import (
	"amirbakhtiari/haft-gallery/internal/core/domain"
	"gorm.io/gorm"
)

type PostgresRepository struct {
	db *gorm.DB
}

func NewPostgresRepository(db *gorm.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Save(image domain.ImageSet) error {
	dbModel := FromEntity(image)

	return r.db.Create(&dbModel).Error
}

func (r *PostgresRepository) GetAll(search string, sortBy string) ([]domain.ImageSet, error) {
	var models []ImageModel
	query := r.db.Model(&ImageModel{})

	if search != "" {
		searchTerm := "%" + search + "%"
		query = query.Where("name ILIKE ? OR code ILIKE ?", searchTerm, searchTerm)
	}

	if sortBy == "oldest" {
		query = query.Order("created_at ASC")
	} else {
		query = query.Order("created_at DESC")
	}

	err := query.Find(&models).Error
	if err != nil {
		return nil, err
	}

	var result []domain.ImageSet
	for _, m := range models {
		result = append(result, m.ToEntity())
	}

	return result, nil
}
