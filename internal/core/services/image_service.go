package services

import (
	"amirbakhtiari/haft-gallery/internal/core/domain"
	"amirbakhtiari/haft-gallery/internal/core/ports"
)

type imageService struct {
	repo ports.ImageRepository
}

func NewImageService(repo ports.ImageRepository) ports.ImageService {
	return &imageService{
		repo: repo,
	}
}

func (s *imageService) CreateImageSet(name, code, fPath, sPath, bPath string) error {
	newImageSet := domain.ImageSet{
		Name:     name,
		Code:     code,
		FrontURL: fPath,
		SideURL:  sPath,
		BackURL:  bPath,
	}

	return s.repo.Save(newImageSet)
}

func (s *imageService) ListImages(search, sortBy string) ([]domain.ImageSet, error) {
	return s.repo.GetAll(search, sortBy)
}
