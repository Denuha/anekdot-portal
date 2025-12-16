package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

func (h *handler) getMainPage(ctx *fiber.Ctx) error {
	anek, err := h.service.Anekdot.GetAnekdot(ctx.UserContext())
	if err != nil {
		return ctx.Status(500).SendString(err.Error())
	}

	err = ctx.Render("index", fiber.Map{
		"Title":    "Fiber Application",
		"Text":     anek.Text,
		"Likes":    anek.Likes,
		"Dislikes": anek.Dislikes,
	}, "layout")
	if err != nil {
		logrus.Errorln(err)
	}
	return err
	// return ctx.Status(200).Render("1", anek)
}
