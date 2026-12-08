package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/BayCEER/bayeos/bayeos-api/model"
	"github.com/BayCEER/bayeos/bayeos-api/repository"
)

var ErrFavoriteNotFound = errors.New("favorite not found")
var ErrFavoriteConflict = errors.New("favorite already exists")
var ErrFavoriteInvalidKind = errors.New("invalid favorite target")

type FavoriteService interface {
	GetFavorites(ctx context.Context, userID int32, access model.NodeAccess) ([]model.Favorite, error)
	CreateFavorite(ctx context.Context, userID int32, cre model.FavoriteCreate, access model.NodeAccess) (model.Favorite, error)
	DeleteFavorite(ctx context.Context, userID int32, id int32) error
}

type favoriteService struct {
	repo repository.SqlRepo
}

func NewFavoriteService(repo repository.SqlRepo) FavoriteService {
	return &favoriteService{repo: repo}
}

func (s *favoriteService) GetFavorites(ctx context.Context, userID int32, access model.NodeAccess) (favorites []model.Favorite, err error) {
	ctx, span := withServiceSpan(ctx, "favorites.list")
	defer func() { endServiceSpan(span, err) }()
	setUserID(span, userID)

	favorites, err = s.repo.FindFavoritesByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]model.Favorite, 0, len(favorites))
	for _, f := range favorites {
		p, err := access.Permission(ctx, f.ID)
		if err != nil {
			return nil, err
		}
		if !model.Readable(p) {
			continue
		}
		out = append(out, f)
	}
	return out, nil
}

func (s *favoriteService) CreateFavorite(ctx context.Context, userID int32, cre model.FavoriteCreate, access model.NodeAccess) (f model.Favorite, err error) {
	ctx, span := withServiceSpan(ctx, "favorites.create")
	defer func() { endServiceSpan(span, err) }()
	setUserID(span, userID)

	node, err := s.repo.FindNodeByID(ctx, cre.ID)
	if err != nil {
		return model.Favorite{}, fmt.Errorf("node not found: %w", ErrFavoriteNotFound)
	}
	p, err := access.Permission(ctx, node.ID)
	if err != nil {
		return model.Favorite{}, err
	}
	if !model.Readable(p) {
		return model.Favorite{}, fmt.Errorf("node not found: %w", ErrFavoriteNotFound)
	}
	if node.Kind != model.KindFolder && node.Kind != model.KindTimeseries {
		return model.Favorite{}, fmt.Errorf("unsupported node kind: %w", ErrFavoriteInvalidKind)
	}

	f, err = s.repo.CreateFavorite(ctx, userID, cre.ID)
	if err != nil {
		if repository.IsUniqueViolation(err) {
			return model.Favorite{}, ErrFavoriteConflict
		}
		return model.Favorite{}, err
	}
	return f, nil
}

func (s *favoriteService) DeleteFavorite(ctx context.Context, userID int32, id int32) (err error) {
	ctx, span := withServiceSpan(ctx, "favorites.delete")
	defer func() { endServiceSpan(span, err) }()
	setUserID(span, userID)

	if err := s.repo.DeleteFavorite(ctx, userID, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrFavoriteNotFound
		}
		return err
	}
	return nil
}
