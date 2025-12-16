package service

import (
	"anekdot-portal/models"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/sirupsen/logrus"
)

type client struct {
	url        string
	httpClient *http.Client
}

func NewClient(url string) *client {
	return &client{
		url: url,
		httpClient: &http.Client{
			Timeout: time.Minute,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{
					InsecureSkipVerify: true,
				},
			},
		},
	}
}

type loginResp struct {
	ErrText  string `json:"error_text"`
	HasError bool   `json:"has_error"`
	Resp     struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	} `json:"resp"`
}

func (c *client) Login(ctx context.Context, username, pass string) (accessToken, refreshToken string, err error) {
	values := map[string]string{
		"username": username,
		"password": pass,
		"realm":    "api",
	}
	json_data, err := json.Marshal(values)
	if err != nil {
		return "", "", err
	}

	req, err := http.NewRequest("POST", fmt.Sprintf("%s/api/v1/auth/login", c.url),
		bytes.NewBuffer(json_data))
	if err != nil {
		return "", "", err
	}
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Accept", "*/*")

	req = req.WithContext(ctx)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", err
	}

	got := loginResp{}
	err = json.Unmarshal(b, &got)
	if err != nil {
		return "", "", err
	}

	if resp.StatusCode != http.StatusOK {
		logrus.Errorln(got.ErrText)
		return "", "", fmt.Errorf("anekdot-service returns status code %d", resp.StatusCode)
	}

	return got.Resp.AccessToken, got.Resp.RefreshToken, nil
}

type anekdotResp struct {
	ErrText  string         `json:"error_text"`
	HasError bool           `json:"has_error"`
	Resp     models.Ankedot `json:"resp"`
}

func (c *client) GetAnekdot(ctx context.Context, accessToken string) (*models.Ankedot, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/anekdot/random", c.url), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Accept", "*/*")
	req.Header.Add("Authorization", "Bearer "+accessToken)

	req = req.WithContext(ctx)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	got := anekdotResp{}
	err = json.Unmarshal(b, &got)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		logrus.Errorln(got.ErrText)
		return nil, fmt.Errorf("anekdot-service returns status code %d", resp.StatusCode)
	}

	return &got.Resp, nil
}
