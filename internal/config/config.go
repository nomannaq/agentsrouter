// Package config loads the relay's configuration from the environment.
package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	Env         string `env:"APP_ENV" envDefault:"dev"`
	Role        string `env:"ROLE" envDefault:"all"`
	HTTPAddr    string `env:"HTTP_ADDR" envDefault:":8080"`
	DatabaseURL string `env:"CORE_DATABASE_URL,required"`
	DBMaxConns  int32  `env:"DB_MAX_CONNS" envDefault:"20"`
}

func Load() (Config, error) {
	var c Config
	if err := env.Parse(&c); err != nil {
		return c, fmt.Errorf("config: %w", err)
	}
	switch c.Role {
	case "api", "worker", "all":
	default:
		return c, fmt.Errorf("config: ROLE must be api, worker or all, got %q", c.Role)
	}
	return c, nil
}
