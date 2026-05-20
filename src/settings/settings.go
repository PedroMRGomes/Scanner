package settings

import "os"

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}

var (
	DATABASE_USER = getEnv("DATABASE_USER", "scanner_user")
	DATABASE_PASS = getEnv("DATABASE_PASS", "scanner_pass")
	DATABASE_HOST = getEnv("DATABASE_HOST", "localhost:8400")
	DATABASE_NAME = getEnv("DATABASE_NAME", "scanner_db")
	DATABASE_SSL  = getEnv("DATABASE_SSL", "sslmode=disable")

	TEST_DATABASE_USER = getEnv("TEST_DATABASE_USER", "scanner_user_test")
	TEST_DATABASE_PASS = getEnv("TEST_DATABASE_PASS", "scanner_pass_test")
	TEST_DATABASE_HOST = getEnv("TEST_DATABASE_HOST", "localhost:8400")
	TEST_DATABASE_NAME = getEnv("TEST_DATABASE_NAME", "scanner_db_test")
	TEST_DATABASE_SSL  = getEnv("TEST_DATABASE_SSL", "sslmode=disable")
)