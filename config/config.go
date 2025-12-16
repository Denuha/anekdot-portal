package config

import "github.com/kelseyhightower/envconfig"

type Config struct {
	Port       int    `envconfig:"PORT" required:"true"`
	AnekdotURL string `envconfig:"ANEKDOT_URL" required:"true"`
	Username   string `envconfig:"ANEKDOT_USERNAME" required:"true"`
	Password   string `envconfig:"ANEKDOT_PASSWORD" required:"true"`
}

func NewConfig() (*Config, error) {
	var conf Config
	err := envconfig.Process("", &conf)
	if err != nil {
		return nil, err
	}
	return &conf, err
}
