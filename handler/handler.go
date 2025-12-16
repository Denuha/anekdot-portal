package handler

import (
	"anekdot-portal/config"

	"anekdot-portal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/sirupsen/logrus"
)

type handler struct {
	service service.Service
}

func NewHandler(cfg *config.Config, service service.Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) Init(app *fiber.App) {
	app.Use(logger.New(logger.Config{
		Format:     `time="${time}" ${ip}:${port} ${status} - ${latency} ${method} ${path}` + "\n",
		Output:     logrus.StandardLogger().Out,
		TimeFormat: "2006-01-02T15:04:05.000Z",
	}))

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin, Content-Type, Accept",
	}))

	app.Get("/", h.getMainPage)
}
