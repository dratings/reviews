package config

import (
	"net"
	"os"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type EnvConfig struct {
	// HTTP
	HttpHost string `env:"HTTP_HOST,required"`
	HttpPort string `env:"HTTP_PORT,required"`
}

func NewEnvConfig(file string) (Config, error) {
	err := godotenv.Load(file)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}

	var cfg EnvConfig
	err = env.Parse(&cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (c *EnvConfig) HttpAddress() string {
	return net.JoinHostPort(c.HttpHost, c.HttpPort)
}
