package usecase

import (
	"context"

	"github.com/Baymuhammet04/tekje/internal/domain"
	"github.com/Baymuhammet04/tekje/internal/repository/postgres"
	"github.com/Baymuhammet04/tekje/internal/repository/redis"

)

var _ BannerUC = (*bannerUC)(nil)

type BannerUC interface {
	Create(ctx context.Context, banner domain.Banner) (int, error)
	Update(ctx context.Context, banner domain.Banner) error
	Delete(ctx context.Context, bannerID int) error
	Get(ctx context.Context, bannerID int) (domain.Banner, error)
	List(ctx context.Context) ([]domain.Banner, error)
}

type bannerUC struct {
	repo postgres.BannerRepository
	redis redis.BannerRepositoryRedis
}

func NewBannerUC(repo postgres.BannerRepository, redis redis.BannerRepositoryRedis) *bannerUC{
	return &bannerUC{repo: repo, redis: redis}
}

func (uc *bannerUC) Create(ctx context.Context, banner domain.Banner) (int, error) {
	id, err:=uc.repo.Create(ctx, banner) 
	if err!= nil {
		return 0, err
	}

	banner.ID = id
	err=uc.redis.Create(ctx, banner)
	if err!=nil {
		return 0, err
	}

	return id, nil
}

func (uc *bannerUC) Update(ctx context.Context, banner domain.Banner) error{
	err:=uc.repo.Update(ctx, banner)
	if err!=nil {
		return err
	}

	return nil
}

func (uc *bannerUC) Delete(ctx context.Context, bannerID int) error{
	err:=uc.repo.Delete(ctx, bannerID)
	if err!=nil {
		return err
	}

	err=uc.redis.Delete(ctx,bannerID)
	if err!=nil{
		return err
	}

	return nil
}

func (uc *bannerUC) Get(ctx context.Context, bannerID int) (domain.Banner, error){
	banner, err:=uc.repo.Get(ctx, bannerID)
	if err!=nil {
		return domain.Banner{}, err
	}

	return banner, nil
}

func (uc *bannerUC) List(ctx context.Context) ([]domain.Banner, error) {
	banner, err:=uc.repo.List(ctx)
	if err!= nil {
		return nil, err
	}

	return banner, nil
}