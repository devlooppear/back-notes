package seeders

import (
	"fmt"

	"notes-back/src/helper/logs"
	"notes-back/src/model"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func ClientSeeder(db *gorm.DB, counts ...int) error {
	count := 1

	if len(counts) > 0 && counts[0] > 1 {
		count = counts[0]
	}

	logs.Info(fmt.Sprintf("Seeding %d clients...", count))

	if count == 1 {
		password := "securepassword123"

		hashedPass, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("failed to hash password: %w", err)
		}

		client := model.Client{
			Username: "peterparker",
			Email:    "peter.parker@example.com",
			Password: string(hashedPass),
		}

		if err := db.Create(&client).Error; err != nil {
			return fmt.Errorf("failed to seed default client: %w", err)
		}

		logs.Info(fmt.Sprintf("Seeded default client %s (%s)", client.Username, client.Email))

	} else {
		// Uncomment and import factories when you want to seed multiple clients

		// for i := 0; i < count; i++ {
		// 	client := factories.ClientFactory()
		//
		// 	if err := db.Create(&client).Error; err != nil {
		// 		return fmt.Errorf("failed to seed client %d: %w", i+1, err)
		// 	}
		//
		// 	logs.Info(fmt.Sprintf("Seeded client %s (%s)", client.Username, client.Email))
		// }
	}

	logs.Info("Finished seeding clients.")
	return nil
}
