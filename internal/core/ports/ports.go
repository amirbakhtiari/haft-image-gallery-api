package ports

import "amirbakhtiari/haft-gallery/internal/core/domain"

type ImageRepository interface {
	Save(image domain.ImageSet) error
	GetAll(search string, sortBy string) ([]domain.ImageSet, error)
}

type ImageService interface {
	CreateImageSet(name, code, fPath, sPath, bPath string) error
	ListImages(search, sortBy string) ([]domain.ImageSet, error)
}
