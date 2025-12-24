package controller

import "github.com/gofiber/fiber/v2"

func MapRoutes(r fiber.Router, bh BannerController){
	r.Post("/banners", bh.CreateBanner)
	r.Put("/banners/:banner_id", bh.UpdateBanner)
	r.Delete("/banners/:banner_id", bh.DeleteBanner)
	r.Get("banners/:banner_id", bh.GetBanner)
	r.Get("/banners", bh.ListBanner)
}