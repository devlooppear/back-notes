package database

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"notes-back/src/helper/logs"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open("db.sqlite"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed while trying to connect with DB: ", err)
	}

	logs.Info("Success to connect with DB!")

	if err := ensureMigrationsTable(); err != nil {
		log.Fatal("Failed to ensure migrations table: ", err)
	}

	err = runMigrations(DB, "src/config/database/migrations")
	if err != nil {
		log.Fatal("Migration error: ", err)
	}
}

func ensureMigrationsTable() error {
	sqlDB, err := DB.DB()
	if err != nil {
		return fmt.Errorf("could not get raw sql.DB: %w", err)
	}

	_, err = sqlDB.Exec(`
		CREATE TABLE IF NOT EXISTS MIGRATIONS (
			ID INTEGER PRIMARY KEY AUTOINCREMENT,
			NAME TEXT NOT NULL UNIQUE,
			APPLIED_AT DATETIME DEFAULT CURRENT_TIMESTAMP
		);
	`)
	if err != nil {
		return fmt.Errorf("failed to create MIGRATIONS table: %w", err)
	}

	return nil
}

func runMigrations(db *gorm.DB, migrationsDir string) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("could not get raw sql.DB: %w", err)
	}

	files, err := os.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("could not read migrations directory: %w", err)
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].Name() < files[j].Name()
	})

	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".sql") {
			continue
		}

		filename := file.Name()

		var count int
		err := db.Raw("SELECT COUNT(1) FROM MIGRATIONS WHERE NAME = ?", filename).Scan(&count).Error
		if err != nil {
			return fmt.Errorf("failed to check migration record for %s: %w", filename, err)
		}

		if count > 0 {
			logs.Info("Skipping already applied migration: " + filename)
			continue
		}

		path := filepath.Join(migrationsDir, filename)
		logs.Info("Running migration: " + filename)

		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", filename, err)
		}

		_, err = sqlDB.Exec(string(content))
		if err != nil {
			return fmt.Errorf("failed to execute migration %s: %w", filename, err)
		}

		err = db.Exec("INSERT INTO MIGRATIONS (NAME) VALUES (?)", filename).Error
		if err != nil {
			return fmt.Errorf("failed to record migration %s: %w", filename, err)
		}

		logs.Info("Migration applied: " + filename)
	}

	logs.Info("All migrations applied successfully.")
	return nil
}
