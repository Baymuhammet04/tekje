package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/Baymuhammet04/tekje/internal/domain"
	"github.com/Baymuhammet04/tekje/pkg/connection"
)

var _ BannerRepositoryRedis = (*bannerRepositoryRedis)(nil)

type BannerRepositoryRedis interface {
	Create(ctx context.Context, banner domain.Banner) error
	Delete(ctx context.Context, bannerID int) error
}

type bannerRepositoryRedis struct {
	redisDB connection.Cache
}

func NewBannerRepositoryRedis(redisDB connection.Cache) *bannerRepositoryRedis {
	return &bannerRepositoryRedis{redisDB: redisDB}
}

func (b *bannerRepositoryRedis) Create(ctx context.Context, banner domain.Banner) error {
	key := "banner" + fmt.Sprintf("%d", banner.ID)
	value := fmt.Sprintf("%s: ,%s: ,%s ", banner.Type, banner.MediaURL, banner.Link)
	expiration := 1 * time.Hour * 24

	err := b.redisDB.Set(ctx, key, value, expiration)
	if err != nil {
		return err
	}
	return nil
}

func (b *bannerRepositoryRedis) Delete(ctx context.Context, bannerID int) error{
	key:="category_id"+fmt.Sprintf("%d", bannerID)

	err:=b.redisDB.Del(ctx, key)
	if err!=nil {
		return err
	}

	return nil
}