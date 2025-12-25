package postgres

import (
	"context"
	"errors"

	"github.com/Baymuhammet04/tekje/internal/domain"
	"github.com/Baymuhammet04/tekje/internal/models"
	"github.com/Baymuhammet04/tekje/pkg/connection"
	"github.com/jackc/pgx/v5"
)

var _ BannerRepository = (*bannerRepository)(nil)

type BannerRepository interface {
	Create(ctx context.Context, banner domain.Banner) (int, error)
	Update(ctx context.Context, banner domain.Banner) error
	Delete(ctx context.Context, id int) error
	Get(ctx context.Context, id int) (domain.Banner, error)
	List(ctx context.Context) ([]domain.Banner, error)
}

type bannerRepository struct {
	psqlDB connection.DB
}

func NewBannerRepository(psqlDB connection.DB) *bannerRepository {
	return &bannerRepository{psqlDB: psqlDB}
}

func (b *bannerRepository) Create(ctx context.Context, banner domain.Banner) (int, error) {
	var id int
	query := `INSERT INTO banner (type, media_url, link) VALUES ($1, $2, $3)`
	err := b.psqlDB.QueryRow(ctx, query, banner.Type, banner.MediaURL, banner.Link).Scan(&id)
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (b *bannerRepository) Update(ctx context.Context, banner domain.Banner) error {
	query := `UPDATE banner SET type = $1, media_url = $2, link = $3 WHERE id = $4`
	_, err := b.psqlDB.Exec(ctx, query, banner.Type, banner.MediaURL, banner.Link, banner.ID)
	if err != nil {
		return err
	}

	return nil
}

func (b *bannerRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM banner WHERE id = $1`
	_, err := b.psqlDB.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	return nil
}

func (b *bannerRepository) Get(ctx context.Context, id int) (domain.Banner, error) {
	var dest models.Banner
	query := `SELECT id, type, media_url, link, created_at, updated_at, deleted_at FROM banner WHERE id = $1`
	err := b.psqlDB.Get(ctx, &dest, query, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Banner{}, domain.ErrBannerNotFound
		}

		return domain.Banner{}, err
	}

	return dest.ToDomain(), nil
}

func (b *bannerRepository) List(ctx context.Context) ([]domain.Banner, error) {
	var banner []models.Banner
	query := `SELECT id, type, media_url, link FROM banner WHERE deleted_at IS NULL`

	err := b.psqlDB.Select(ctx, &banner, query)
	if err != nil {
		return nil, err
	}

	result := []domain.Banner{}

	for _, models := range banner {
		result = append(result, models.ToDomain())
	}

	return result, nil
}
