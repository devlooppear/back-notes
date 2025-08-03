package seeders

import (
    "gorm.io/gorm"
    "notes-back/src/helper/logs"
)

func RunSeeders(db *gorm.DB) error {
    logs.Info("Running seeders...")

    if err := ClientSeeder(db); err != nil {
        return err
    }

    logs.Info("All seeders executed successfully.")
    return nil
}
