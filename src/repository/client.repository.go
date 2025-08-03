package repository

import (
	"notes-back/src/config/database"
	"notes-back/src/model"
)

func FindByUsernameOrEmail(username, email string) (*model.Client, error) {
	var client model.Client
	err := database.DB.Where("USERNAME = ? OR EMAIL = ?", username, email).First(&client).Error
	return &client, err
}
