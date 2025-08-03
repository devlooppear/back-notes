package seeders

import (
	"gorm.io/gorm"
	"notes-back/src/helper/logs"
	"notes-back/src/model"
)

func RunSeeders(db *gorm.DB) error {
	logs.Info("Running seeders...")

	var count int64
	if err := db.Model(&model.Client{}).Count(&count).Error; err != nil {
		return err
	}

	if count > 0 {
		logs.Info("Clients already seeded, skipping seeding.")
		return nil
	}

	if err := ClientSeeder(db); err != nil {
		return err
	}

	logs.Info("All seeders executed successfully.")
	return nil
}
