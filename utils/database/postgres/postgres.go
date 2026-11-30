package postgres

import (
	"fmt"
	"log"
	"wakaf/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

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
		config.DB_HOST,
		config.DB_USERNAME,
		config.DB_PASSWORD,
		config.DB_NAME,
		config.DB_PORT,
		sslmode,
	)

	db, err := gorm.Open(postgres.Open(connection), &gorm.Config{})
	if err != nil {
		log.Fatal("Error initialize connection Postgres: ", err)
	}
	return db
}
