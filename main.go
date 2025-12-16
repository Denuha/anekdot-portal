package main

import (
	"anekdot-portal/config"
	"anekdot-portal/handler"
	"anekdot-portal/service"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
	"github.com/sirupsen/logrus"
)

func main() {
	// config URL, logopass
	cfg, err := config.NewConfig()
	if err != nil {
		logrus.Panic(err)
	}

	engine := html.New("views", ".html")

	srv := fiber.New(fiber.Config{
		BodyLimit:                50 * 1024 * 1024,
		EnableSplittingOnParsers: true,
		ReadBufferSize:           1024 * 15,
		Views:                    engine,
	})

	service := service.NewService(cfg)

	handler.NewHandler(cfg, service).Init(srv)
	go func() {
		err = srv.Listen(fmt.Sprintf(":%d", cfg.Port))
		if err != nil {
			logrus.Fatal(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	<-quit

	if err := srv.Shutdown(); err != nil {
		logrus.Fatal("Server forced to shutdown:", err)
	}
}
