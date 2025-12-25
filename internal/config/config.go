package config

import (
	"os"
	"sync"

	"fmt"
	"log"
	"strconv"

	"github.com/joho/godotenv"
)

type TekjeConfig struct {
	Postgres PostgresConfig
	Redis    RedisConfig
}

type PostgresConfig struct {
	User     string
	Password string
	Host     string
	Port     string
	DBName   string
}

type RedisConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	Db       int
}

var once sync.Once
var cfg *TekjeConfig

func LoadConfig() *TekjeConfig {
	once.Do(func() {
		_ = godotenv.Load()
		cfg = &TekjeConfig{
			Postgres: PostgresConfig{
				User:     getEnv("POSTGRES_USER", ""),
				Password: getEnv("POSTGRES_PASSWORD", ""),
				Host:     getEnv("POSTGRES_HOST", ""),
				Port:     getEnv("POSTGRES_PORT", ""),
				DBName:   getEnv("POSTGRES_DB", ""),
			},
			Redis: RedisConfig{
				Host:     getEnv("REDIS_HOST", ""),
				Port:     getEnv("REDIS_PORT", ""),
				Username: getEnv("REDIS_USER", ""),
				Password: getEnv("REDIS_PASSWORD", ""),
				Db:       getEnvAsInt("REDIS_DB", 0),
			},
		}
	})
	return cfg

}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)

	if value == "" {
		return defaultValue
	}
	return value
}

func (p *PostgresConfig) GenerateDSN() string {
	return "postgres://" + p.User + ":" + p.Password + "@" + p.Host + ":" + p.Port + "/" + p.DBName + "?sslmode=disable"
}

func getEnvAsInt(key string, defaultValue int) int {
	strValue := getEnv(key, "")
	if strValue == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(strValue)
	if err != nil {
		log.Printf("Warning: Invalid integer value for %s, using default: %v\n", key, defaultValue)
		return defaultValue
	}
	return value
}

func (r *RedisConfig) GenerateDSN() string {
	return fmt.Sprintf("%s:%s", r.Host, r.Port)
}
