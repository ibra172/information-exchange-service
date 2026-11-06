// Package config загружает и проверяет настройки приложения из переменных окружения.
package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"time"
)

// Config хранит настройки HTTP-сервера, подключения к PostgreSQL и завершения работы.
// Файл .env загружается Docker Compose или оболочкой перед локальным запуском;
// сам пакет читает только переменные окружения.
type Config struct {
	Port                   string
	ShutdownTimeout        time.Duration
	ReadHeaderTimeout      time.Duration
	ReadTimeout            time.Duration
	WriteTimeout           time.Duration
	IdleTimeout            time.Duration
	PostgresHost           string
	PostgresPort           string
	PostgresUser           string
	PostgresPassword       string
	PostgresDatabase       string
	PostgresConnectTimeout time.Duration
	PostgresQueryTimeout   time.Duration
}

// New загружает настройки, подставляет значения по умолчанию и проверяет
// обязательные параметры, диапазоны портов и положительные значения таймаутов.
// Ошибка содержит имя некорректного параметра без раскрытия пароля.
func New() (Config, error) {
	cfg := Config{
		Port:             env("HTTP_PORT", ":8080"),
		PostgresHost:     env("POSTGRES_HOST", "localhost"),
		PostgresPort:     env("POSTGRES_PORT", "5432"),
		PostgresUser:     env("POSTGRES_USER", "threats"),
		PostgresPassword: os.Getenv("POSTGRES_PASSWORD"),
		PostgresDatabase: os.Getenv("POSTGRES_DB"),
	}
	if cfg.PostgresPassword == "" {
		return Config{}, fmt.Errorf("POSTGRES_PASSWORD is required")
	}
	if cfg.PostgresDatabase == "" {
		return Config{}, fmt.Errorf("POSTGRES_DB is required")
	}
	_, port, err := net.SplitHostPort(cfg.Port)
	if err != nil || !validPort(port) {
		return Config{}, fmt.Errorf("HTTP_PORT must be a listen address such as :8080")
	}
	if !validPort(cfg.PostgresPort) {
		return Config{}, fmt.Errorf("POSTGRES_PORT must be between 1 and 65535")
	}
	for _, setting := range []struct {
		name, fallback string
		target         *time.Duration
	}{
		{"SHUTDOWN_TIMEOUT", "10s", &cfg.ShutdownTimeout},
		{"HTTP_READ_HEADER_TIMEOUT", "5s", &cfg.ReadHeaderTimeout},
		{"HTTP_READ_TIMEOUT", "10s", &cfg.ReadTimeout},
		{"HTTP_WRITE_TIMEOUT", "10s", &cfg.WriteTimeout},
		{"HTTP_IDLE_TIMEOUT", "60s", &cfg.IdleTimeout},
		{"POSTGRES_CONNECT_TIMEOUT", "10s", &cfg.PostgresConnectTimeout},
		{"POSTGRES_QUERY_TIMEOUT", "3s", &cfg.PostgresQueryTimeout},
	} {
		value, err := time.ParseDuration(env(setting.name, setting.fallback))
		if err != nil || value <= 0 {
			return Config{}, fmt.Errorf("%s must be a positive duration, for example 3s", setting.name)
		}
		*setting.target = value
	}
	return cfg, nil
}

// DatabaseURL собирает строку подключения к PostgreSQL.
// Логин и пароль экранируются, поэтому символы @, / и : не нарушают формат URL.
func (cfg Config) DatabaseURL() string {
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.PostgresUser, cfg.PostgresPassword),
		Host:   net.JoinHostPort(cfg.PostgresHost, cfg.PostgresPort),
		Path:   "/" + cfg.PostgresDatabase,
	}
	query := url.Values{"sslmode": {"disable"}}
	u.RawQuery = query.Encode()
	return u.String()
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func validPort(value string) bool {
	port, err := strconv.Atoi(value)
	return err == nil && port >= 1 && port <= 65535
}
