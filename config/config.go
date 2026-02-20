package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPPort             string
	DBURL                string
	ScannersWorkerCnt    string
	ScannersBufferSize   string
	ProcessorsWorkerCnt  string
	ProcessorsBufferSize string
	UpdateTimeoutMin     string
	InputDir             string
	OutputDir            string
	LogLevel             string
}

func Load() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Print("No env. file found, using enviroment variables")

	}

	return &Config{
		HTTPPort:             getEnv("HTTP_PORT", "8080"),
		DBURL:                getDBURL(),
		ScannersWorkerCnt:    getEnv("SCANNERS_WORKER_CNT", "1"),
		ScannersBufferSize:   getEnv("SCANNERS_BUFFER_SIZE", "1000"),
		ProcessorsWorkerCnt:  getEnv("PROCESSORS_WORKER_CNT", "5"),
		ProcessorsBufferSize: getEnv("PROCESSORS_BUFFER_SIZE", "1000"),
		UpdateTimeoutMin:     getEnv("UPDATE_TIMEOUT_MIN", "5"),
		InputDir:             getEnv("INPUT_DIR", "/data/input/"),
		OutputDir:            getEnv("OUTPUT_DIR", "/data/output/"),
		LogLevel:             getEnv("LOG_LEVEL", "info"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return defaultValue
}

func getDBURL() string {
	if dbURL := os.Getenv("PG_DB_URL"); dbURL != "" {
		return dbURL
	}

	host := getEnv("PG_DB_HOST", "localhost")
	port := getEnv("PG_DB_PORT", "5434")
	user := getEnv("PG_DB_USER", "postgres")
	password := getEnv("PG_DB_PASSWORD", "password")
	dbname := getEnv("PG_DB_NAME", "geonotify_db")

	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		user, password, host, port, dbname)
}
