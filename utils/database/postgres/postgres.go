package postgres

import (
	"fmt"
	"log"
	"strings"
	"wakaf/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// quoteDSNValue escapes a value for use in a libpq keyword/value connection
// string (e.g. "key='value'"). This is required whenever a value such as the
// database password may itself contain a space, single quote, or backslash
// -- without quoting, a space silently truncates the value at that point
// and corrupts every keyword that follows it.
func quoteDSNValue(value string) string {
	escaped := strings.ReplaceAll(value, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `'`, `\'`)
	return "'" + escaped + "'"
}

// InitDBPostgres connects to a Postgres-compatible database (e.g. Supabase).
// Supabase requires SSL, so sslmode defaults to "require" unless DB_SSLMODE
// is set explicitly (e.g. "disable" for a local Postgres during development).
func InitDBPostgres(config *config.AppConfig) *gorm.DB {

	sslmode := config.DB_SSLMODE
	if sslmode == "" {
		sslmode = "require"
	}

	connection := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=%s TimeZone=Asia/Jakarta",
		quoteDSNValue(config.DB_HOST),
		quoteDSNValue(config.DB_USERNAME),
		quoteDSNValue(config.DB_PASSWORD),
		quoteDSNValue(config.DB_NAME),
		config.DB_PORT,
		quoteDSNValue(sslmode),
	)

	db, err := gorm.Open(postgres.Open(connection), &gorm.Config{})
	if err != nil {
		log.Fatal("Error initialize connection Postgres: ", err)
	}
	return db
}
