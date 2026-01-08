package repository

import (
	"amirbakhtiari/haft-gallery/internal/core/domain"
	"time"
)

type ImageModel struct {
	ID        uint   `gorm:"primaryKey"`
	Code      string `gorm:"uniqueIndex;not null"`
	Name      string `gorm:"not null"`
	FrontURL  string `gorm:"column:front_url"`
	SideURL   string `gorm:"column:side_url"`
	BackURL   string `gorm:"column:back_url"`
	CreatedAt time.Time
}

func (m *ImageModel) ToEntity() domain.ImageSet {
	return domain.ImageSet{
		ID:        m.ID,
		Code:      m.Code,
		Name:      m.Name,
		FrontURL:  m.FrontURL,
		SideURL:   m.SideURL,
		BackURL:   m.BackURL,
		CreatedAt: m.CreatedAt,
	}
}

func FromEntity(e domain.ImageSet) ImageModel {
	return ImageModel{
		ID:       e.ID,
		Code:     e.Code,
		Name:     e.Name,
		FrontURL: e.FrontURL,
		SideURL:  e.SideURL,
		BackURL:  e.BackURL,
	}
}
