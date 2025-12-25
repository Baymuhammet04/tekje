package models

import (
	"time"

	"github.com/Baymuhammet04/tekje/internal/domain"
)

type Banner struct {
	ID int `db:"id"`
	Type string `db:"type"`
	MediaURL string `db:"media_url"`
	Link string `db:"link"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
	DeletedAt *time.Time `db:"deleted_at"`
}

func (b *Banner) ToDomain() domain.Banner{
	return domain.Banner{
		ID: b.ID,
		Type: b.Type,
		MediaURL: b.MediaURL,
		Link: b.Link,
		CreatedAt: b.CreatedAt,
		UpdatedAt: b.UpdatedAt,
		DeletedAt: b.DeletedAt,
	}
}
