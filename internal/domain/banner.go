package domain

import (
	"time"

	"github.com/Baymuhammet04/tekje/internal/controller/http/v0/response"
)

type Banner struct {
	ID int
	Type string
	MediaURL string
	Link string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

func (b *Banner) ToResponse() response.Banner{
	return response.Banner{
		ID: b.ID,
		Type: b.Type,
		MediaURL: b.MediaURL,
		Link: b.Link,
		CreatedAt: b.CreatedAt,
		UpdatedAt: b.UpdatedAt,
		DeletedAt: b.DeletedAt,
	}
}