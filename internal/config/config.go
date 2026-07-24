// Package config carrega a configuração da aplicação a partir de variáveis
// de ambiente, permitindo valores distintos por ambiente (development,
// staging, production) sem alterar código.
package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

// Config agrupa toda a configuração da aplicação.
type Config struct {
	Env  string // development | staging | production
	Port string

	DB DBConfig

	SessionSecret string
	SessionMaxAge time.Duration

	MercadoPagoAccessToken string
	MercadoPagoPublicKey   string

	BaseURL string
}

// DBConfig agrupa a configuração de conexão com o MySQL.
type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

// DSN monta a connection string no formato aceito pelo driver
// go-sql-driver/mysql.
func (c DBConfig) DSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&loc=Local",
		c.User, c.Password, c.Host, c.Port, c.Name,
	)
}

// Load lê o arquivo .env (se existir) e depois as variáveis de ambiente,
// retornando a configuração pronta para uso. Variáveis de ambiente já
// definidas no processo têm prioridade sobre o .env.
func Load() (Config, error) {
	_ = godotenv.Load()

	cfg := Config{
		Env:  getEnv("APP_ENV", "development"),
		Port: getEnv("APP_PORT", "3000"),
		DB: DBConfig{
			Host:     getEnv("DB_HOST", "127.0.0.1"),
			Port:     getEnv("DB_PORT", "3306"),
			User:     getEnv("DB_USER", "root"),
			Password: getEnv("DB_PASSWORD", ""),
			Name:     getEnv("DB_NAME", "progress_academy"),
		},
		SessionSecret:          getEnv("SESSION_SECRET", ""),
		MercadoPagoAccessToken: getEnv("MP_ACCESS_TOKEN", ""),
		MercadoPagoPublicKey:   getEnv("MP_PUBLIC_KEY", ""),
		BaseURL:                getEnv("BASE_URL", "http://localhost:3000"),
	}

	maxAge := getEnv("SESSION_MAX_AGE_HOURS", "168") // 7 dias
	hours, err := time.ParseDuration(maxAge + "h")
	if err != nil {
		return Config{}, fmt.Errorf("config: SESSION_MAX_AGE_HOURS inválido: %w", err)
	}
	cfg.SessionMaxAge = hours

	if cfg.Env == "production" && cfg.SessionSecret == "" {
		return Config{}, fmt.Errorf("config: SESSION_SECRET é obrigatório em produção")
	}

	return cfg, nil
}

// IsProduction indica se a aplicação está rodando em ambiente de produção.
func (c Config) IsProduction() bool {
	return c.Env == "production"
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
