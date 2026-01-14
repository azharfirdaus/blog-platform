package config

import (
	"fmt"
	"os"
)

type MySQLConfig struct {
	User     string
	Password string
	Host     string
	Port     string
	DBName   string
}

func LoadMySQLConfig() (*MySQLConfig, error) {
	cfg := &MySQLConfig{
		User:     os.Getenv("MYSQL_USER"),
		Password: os.Getenv("MYSQL_PASSWORD"),
		Host:     os.Getenv("MYSQL_HOST"),
		Port:     os.Getenv("MYSQL_PORT"),
		DBName:   os.Getenv("MYSQL_DB"),
	}

	// minimal validation
	if cfg.User == "" || cfg.Host == "" || cfg.DBName == "" {
		return nil, fmt.Errorf("missing required mysql environment variables")
	}

	if cfg.Port == "" {
		cfg.Port = "3306"
	}

	return cfg, nil
}

func (c *MySQLConfig) DSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?parseTime=true",
		c.User,
		c.Password,
		c.Host,
		c.Port,
		c.DBName,
	)
}
