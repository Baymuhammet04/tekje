package request

type CreateBannerRequest struct {
	Type string `json:"type"`
	Media_url string `json:"media_url"`
	Link string `json:"link"`

}