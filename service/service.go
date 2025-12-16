package service

import (
	"anekdot-portal/config"
	"anekdot-portal/models"
	"context"
)

type Service struct {
	Anekdot Anekdot
	Client  Client
}

func NewService(cfg *config.Config) Service {
	client := NewClient(cfg.AnekdotURL)
	return Service{
		Anekdot: NewAnekdot(cfg, client),
		Client:  client,
	}
}

type Anekdot interface {
	GetAnekdot(ctx context.Context) (*models.Ankedot, error)
}

type Client interface {
	Login(ctx context.Context, username, pass string) (accessToken, refreshToken string, err error)
	GetAnekdot(ctx context.Context, accessToken string) (*models.Ankedot, error)
}
