package config

import (
	"errors"
	"fmt"

	"github.com/ardanlabs/conf/v3"
)

func Load(prefix string) (Config, error) {
	var cfg Config

	help, err := conf.Parse(prefix, &cfg)
	if err != nil {
		if errors.Is(err, conf.ErrHelpWanted) {
			return Config{}, fmt.Errorf("%s", help)
		}
		return Config{}, fmt.Errorf("parsing config: %w", err)
	}

	return cfg, nil
}
