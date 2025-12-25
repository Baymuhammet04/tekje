package response

import "time"

type CreateBannerResponse struct {
	ID int `json:"id"`
}

type Banner struct {
	ID int `json:"id"`
	Type string `json:"type"`
	MediaURL string `json:"media_url"`
	Link string `json:"link"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}