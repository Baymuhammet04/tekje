package controller

import (
	"errors"
	"log"
	"strconv"

	"github.com/Baymuhammet04/tekje/internal/controller/http/v0/request"
	"github.com/Baymuhammet04/tekje/internal/controller/http/v0/response"
	"github.com/Baymuhammet04/tekje/internal/domain"
	"github.com/Baymuhammet04/tekje/internal/usecase"
	"github.com/Baymuhammet04/tekje/pkg/httphelper"
	"github.com/gofiber/fiber/v2"
)

var _ BannerController = (*bannerController)(nil)

type BannerController interface {
	CreateBanner(c *fiber.Ctx) error
	UpdateBanner(c *fiber.Ctx) error
	DeleteBanner(c *fiber.Ctx) error
	GetBanner(c *fiber.Ctx) error
	ListBanner(c *fiber.Ctx) error
}

type bannerController struct {
	uc usecase.BannerUC
}

func NewBannerController(uc usecase.BannerUC) *bannerController {
	return &bannerController{uc: uc}
}

// CreateBanner godoc
// @Summary 		Create a new banner
// @Description 	Creates a new banner with the provided details
// @Tags 			banners
// @Accept 			json
// @Produce 		json
// @Param 			banner 	body 		request.CreateBannerRequest 	true 	"Banner details"
// @Success 		200
// @Router 			/banners [post]
func (h *bannerController) CreateBanner(c *fiber.Ctx) error {
	var req request.CreateBannerRequest
	err := c.BodyParser(&req)
	if err != nil {
		return httphelper.WriteJSONError(c, httphelper.BadRequest(err.Error()))
	}

	banner := domain.Banner{
		Type:     req.Type,
		MediaURL: req.Media_url,
		Link:     req.Link,
	}

	_, err = h.uc.Create(c.Context(), banner)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	return c.SendStatus(fiber.StatusOK)
}

func (h *bannerController) UpdateBanner(c *fiber.Ctx) error {
	bannerIDStr := c.Params("banner_id")
	bannerID, err := strconv.Atoi(bannerIDStr)
	if err != nil {
		return httphelper.WriteJSONError(c, httphelper.BadRequest(err.Error()))
	}

	var req request.CreateBannerRequest
	err = c.BodyParser(&req)
	if err != nil {
		return c.Status(400).JSON(httphelper.BadRequest(err.Error()))
	}

	banner := domain.Banner{
		ID:       bannerID,
		Type:     req.Type,
		MediaURL: req.Media_url,
		Link:     req.Link,
	}

	err = h.uc.Update(c.Context(), banner)
	if err != nil {
		if errors.Is(err, domain.ErrBannerNotFound) {
			return c.Status(404).JSON(httphelper.NotFound(err.Error()))
		}
		log.Printf("Internal Server Error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(httphelper.InternalServerError(err.Error()))
	}

	return c.SendStatus(200)
}

func (h *bannerController) DeleteBanner(c *fiber.Ctx) error {
	BannerIDStr := c.Params("banner_id")
	bannerID, err := strconv.Atoi(BannerIDStr)

	if err != nil {
		return c.Status(400).JSON(httphelper.BadRequest(err.Error()))
	}

	err = h.uc.Delete(c.Context(), bannerID)
	if err != nil {
		if errors.Is(err, domain.ErrBannerNotFound) {
			return c.Status(404).JSON(httphelper.BadRequest(err.Error()))
		}

		log.Printf("Internal Server Error", err)
		return c.Status(500).JSON(httphelper.InternalServerError(err.Error()))
	}

	return c.SendStatus(204)
}

func (h *bannerController) GetBanner(c *fiber.Ctx) error {
	BannerIDStr := c.Params("banner_id")
	bannerID, err := strconv.Atoi(BannerIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(httphelper.BadRequest(err.Error()))
	}

	banner, err := h.uc.Get(c.Context(), bannerID)
	if err != nil {
		if errors.Is(err, domain.ErrBannerNotFound) {
			return c.Status(404).JSON(httphelper.NotFound(err.Error()))
		}

		log.Printf("Internal Server Error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(httphelper.InternalServerError(err.Error()))
	}

	return c.Status(fiber.StatusOK).JSON(banner.ToResponse())
}

func (h *bannerController) ListBanner(c *fiber.Ctx) error {
	banner, err := h.uc.List(c.Context())
	if err != nil {
		log.Printf("failed to lis banners :%v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(httphelper.InternalServerError(err.Error()))
	}

	response := []response.Banner{}

	for _, models := range banner {
		response = append(response, models.ToResponse())
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
