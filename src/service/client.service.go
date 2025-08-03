package service

import (
	"errors"
	"fmt"
	"notes-back/src/config/database"
	"notes-back/src/dto"
	"notes-back/src/helper/logs"
	"notes-back/src/model"
	"notes-back/src/repository"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func CreateClient(client *model.Client) error {

	existing, err := repository.FindByUsernameOrEmail(client.Username, client.Email)
	if err == nil {

		logs.Warning("Username or email already taken: " + existing.Username + " / " + existing.Email)
		return errors.New("username or email already taken")
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {

		logs.Error("Error checking existing client: " + err.Error())
		return err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(client.Password), bcrypt.DefaultCost)
	if err != nil {
		logs.Error("Error hashing password: " + err.Error())
		return err
	}
	client.Password = string(hashedPassword)

	if err := database.DB.Create(client).Error; err != nil {
		logs.Error("Error creating client: " + err.Error())
		return err
	}

	logs.Info("Created new client: " + client.Username)
	return nil
}

func GetClientByID(id uint) (*model.Client, error) {
	var client model.Client
	err := database.DB.Preload("Notes").First(&client, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			logs.Warning(fmt.Sprintf("Client not found with ID: %d", id))
			return nil, nil
		}
		logs.Error("Error fetching client by ID: " + err.Error())
		return nil, err
	}
	return &client, nil
}

func GetAllClients(page, limit int) (*dto.PaginatedResult[model.Client], error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	var clients []model.Client
	offset := (page - 1) * limit

	var totalCount int64
	if err := database.DB.Model(&model.Client{}).Count(&totalCount).Error; err != nil {
		logs.Error("Error counting clients: " + err.Error())
		return nil, err
	}

	err := database.DB.Preload("Notes").
		Limit(limit).
		Offset(offset).
		Find(&clients).Error
	if err != nil {
		logs.Error("Error fetching paginated clients: " + err.Error())
		return nil, err
	}

	hasNext := int64(page*limit) < totalCount

	return &dto.PaginatedResult[model.Client]{
		Data: clients,
		Meta: dto.PaginationMeta{
			TotalCount:  totalCount,
			CurrentPage: page,
			Limit:       limit,
			HasNextPage: hasNext,
		},
	}, nil
}

func UpdateClient(id uint, updates map[string]interface{}) error {
	if _, exists := updates["password"]; exists {
		delete(updates, "password")
		logs.Warning("Password update attempted via Update - ignoring")
	}
	updates["updated_at"] = gorm.Expr("CURRENT_TIMESTAMP")

	result := database.DB.Model(&model.Client{}).Where("id = ?", id).Updates(updates)
	if result.Error != nil {
		logs.Error("Error updating client: " + result.Error.Error())
		return result.Error
	}
	if result.RowsAffected == 0 {
		logs.Warning("No client updated with ID: " + string(id))
		return errors.New("client not found")
	}

	logs.Info("Updated client with ID: " + string(id))
	return nil
}

func DeleteClient(id uint) error {
	result := database.DB.Delete(&model.Client{}, id)
	if result.Error != nil {
		logs.Error("Error deleting client: " + result.Error.Error())
		return result.Error
	}
	if result.RowsAffected == 0 {
		logs.Warning("No client deleted with ID: " + string(id))
		return errors.New("client not found")
	}

	logs.Info("Deleted client with ID: " + string(id))
	return nil
}

func VerifyPassword(hashedPwd, plainPwd string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPwd), []byte(plainPwd))
	if err != nil {
		logs.Warning("Password verification failed")
		return false
	}
	return true
}
