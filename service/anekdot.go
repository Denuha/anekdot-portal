package service

import (
	"anekdot-portal/config"
	"anekdot-portal/models"
	"context"
	"sync"

	"github.com/sirupsen/logrus"
)

type anekdot struct {
	token  *token
	client Client
	config *config.Config
}

func NewAnekdot(cfg *config.Config, client Client) *anekdot {
	t := NewToken(client)
	err := t.Update(context.Background(), cfg.Username, cfg.Password)
	if err != nil {
		logrus.Panic(err)
	}
	return &anekdot{
		client: client,
		config: cfg,
		token:  t,
	}
}

func (a *anekdot) GetAnekdot(ctx context.Context) (*models.Ankedot, error) {
	accessToken, _ := a.token.GetToken()
	var anek *models.Ankedot
	anek, err := a.client.GetAnekdot(ctx, accessToken)
	if err != nil {
		// if strings.Contains(err.Error(), "403") {
		err = a.token.Update(ctx, a.config.Username, a.config.Password)
		if err != nil {
			return nil, err
		}

		accessToken, _ := a.token.GetToken()
		anek, err = a.client.GetAnekdot(ctx, accessToken)
		if err != nil {
			return nil, err
		}

		// } else {
		// return "", err
		// }
	}
	return anek, nil
}

type token struct {
	client       Client
	accessToken  string
	refreshToken string
	mu           sync.RWMutex
}

func NewToken(client Client) *token {
	t := token{
		client: client,
	}

	return &t
}

func (t *token) SetToken(accessToken, refreshToken string) {
	t.mu.Lock()
	logrus.Println("SetToken()")

	t.accessToken = accessToken
	t.refreshToken = refreshToken

	t.mu.Unlock()
}

func (t *token) GetToken() (accessToken, refreshToken string) {
	t.mu.Lock()

	a, r := t.accessToken, t.refreshToken
	t.mu.Unlock()

	return a, r
}

func (t *token) Update(ctx context.Context, username, pass string) error {
	logrus.Println("Update() Login")
	access, refresh, err := t.client.Login(ctx, username, pass)
	if err != nil {
		return err
	}

	t.SetToken(access, refresh)
	return nil
}
