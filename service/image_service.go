package service

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/BayCEER/bayeos/bayeos-api/model"
	"github.com/BayCEER/bayeos/bayeos-api/repository"
)

type ImageService interface {
	GetAllImages(ctx context.Context) (model.AllImages, error)
}

type imageService struct {
	sqlRepo repository.SqlRepo
}

func NewImageService(sqlRepo repository.SqlRepo) ImageService {
	return &imageService{sqlRepo: sqlRepo}
}

func (s *imageService) GetAllImages(ctx context.Context) (images model.AllImages, err error) {
	ctx, span := withServiceSpan(ctx, "images.get_all")
	defer func() { endServiceSpan(span, err) }()

	images = model.AllImages{
		Users:  map[int32]model.Image{},
		Groups: map[int32]model.Image{},
	}

	userRows, err := s.sqlRepo.FindAllUserImages(ctx)
	if err != nil {
		return images, fmt.Errorf("failed to load user images: %w", err)
	}
	for _, row := range userRows {
		images.Users[row.UserID] = model.Image{
			ID:       row.UserID,
			MimeType: row.MimeType,
			Data:     base64.StdEncoding.EncodeToString(row.ImageData),
		}
	}

	groupRows, err := s.sqlRepo.FindAllUserGroupImages(ctx)
	if err != nil {
		return images, fmt.Errorf("failed to load user group images: %w", err)
	}
	for _, row := range groupRows {
		images.Groups[row.GroupID] = model.Image{
			ID:       row.GroupID,
			MimeType: row.MimeType,
			Data:     base64.StdEncoding.EncodeToString(row.ImageData),
		}
	}

	return images, nil
}
