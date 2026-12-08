// Package config reads and validates application configuration from the environment.
package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
)

type Config struct {
	HTTPAddr         string
	DatabaseURL      string
	AdminLogin       string
	AdminPassword    string
	PropertyLocation *time.Location
}

// Load reads environment variables. It does not load .env files.
func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:      os.Getenv("HTTP_ADDR"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		AdminLogin:    strings.TrimSpace(os.Getenv("ADMIN_LOGIN")),
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
	}
	if cfg.AdminLogin == "" {
		return Config{}, fmt.Errorf("ADMIN_LOGIN is required")
	}
	if strings.TrimSpace(cfg.AdminPassword) == "" {
		return Config{}, fmt.Errorf("ADMIN_PASSWORD is required")
	}
	if cfg.HTTPAddr == "" {
		cfg.HTTPAddr = ":8080"
	}
	timezone := os.Getenv("PROPERTY_TIMEZONE")
	if timezone == "" {
		timezone = "Asia/Barnaul"
	}
	location, err := time.LoadLocation(timezone)
	if err != nil {
		return Config{}, fmt.Errorf("invalid PROPERTY_TIMEZONE: %w", err)
	}
	cfg.PropertyLocation = location

	_, port, err := net.SplitHostPort(cfg.HTTPAddr)
	if err != nil {
		return Config{}, fmt.Errorf("HTTP_ADDR must have the form host:port or :port")
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return Config{}, fmt.Errorf("HTTP_ADDR port must be between 1 and 65535")
	}

	if strings.TrimSpace(cfg.DatabaseURL) == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	databaseURL, err := url.Parse(cfg.DatabaseURL)
	if err != nil {
		return Config{}, fmt.Errorf("DATABASE_URL must be a valid PostgreSQL URL")
	}
	if (databaseURL.Scheme != "postgres" && databaseURL.Scheme != "postgresql") ||
		databaseURL.Hostname() == "" || strings.Trim(databaseURL.Path, "/") == "" ||
		databaseURL.Fragment != "" {
		return Config{}, fmt.Errorf("DATABASE_URL must have the form postgres://user:password@host:port/database")
	}
	if port := databaseURL.Port(); port != "" {
		portNumber, err := strconv.Atoi(port)
		if err != nil || portNumber < 1 || portNumber > 65535 {
			return Config{}, fmt.Errorf("DATABASE_URL port must be between 1 and 65535")
		}
	}

	return cfg, nil
}
