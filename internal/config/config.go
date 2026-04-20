package config

import (
	"flag"

	"github.com/caarlos0/env/v6"
)

type Config struct {
	RunAddress           string `env:"RUN_ADDRESS"`
	DatabaseURI          string `env:"DATABASE_URI"`
	AccrualSystemAddress string `env:"ACCRUAL_SYSTEM_ADDRESS"`
	JWTSecret            string `env:"JWT_SECRET" envDefault:"secret"`
	JWTExpiration        int    `env:"JWT_EXT" envDefault:"36000"`
	LogLevel             string `env:"LOG_LEVEL" envDefault:"info"`
}

var Cfg Config

func init() {
	flag.StringVar(&Cfg.RunAddress, "a", "localhost:8080", "HTTP server address")
	flag.StringVar(&Cfg.DatabaseURI, "d", "", "PostgreSQL connection URI")
	flag.StringVar(&Cfg.AccrualSystemAddress, "r", "", "Accrual system base URL")
	flag.StringVar(&Cfg.JWTSecret, "j", "", "JWT signing secret")
	flag.IntVar(&Cfg.JWTExpiration, "e", 0, "JWT lifetime in seconds")
}

func Load() {
	if !flag.Parsed() {
		flag.Parse()
	}

	_ = env.Parse(&Cfg)
}
