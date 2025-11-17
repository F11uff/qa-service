package config

import "github.com/caarlos0/env/v9"

type Config struct {
    DBHost     string `env:"DB_HOST" envDefault:"localhost"`
    DBPort     string `env:"DB_PORT" envDefault:"5432"`
    DBUser     string `env:"DB_USER" envDefault:"postgres"`
    DBPassword string `env:"DB_PASSWORD" envDefault:"postgres"`
    DBName     string `env:"DB_NAME" envDefault:"postgres"`
    ServerPort string `env:"SERVER_PORT" envDefault:"8080"`
    LogLevel   string `env:"LOG_LEVEL" envDefault:"info"`
}

func Load() (*Config, error) {
    cfg := &Config{}
    if err := env.Parse(cfg); err != nil {
        return nil, err
    }
    return cfg, nil
}