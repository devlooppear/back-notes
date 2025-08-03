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

// CreateClient creates a new client after checking for existing username/email.
// @Summary Create a new client
// @Description Create a client with username, email and password.
// @Tags Clients
// @Accept json
// @Produce json
// @Param client body model.Client true "Client info"
// @Success 200 {string} string "Created successfully"
// @Failure 400 {object} map[string]string "Username or email already taken"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /clients [post]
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

// GetClientByID fetches a client by their ID.
// @Summary Get client by ID
// @Description Retrieve client including notes by client ID.
// @Tags Clients
// @Produce json
// @Param id path int true "Client ID"
// @Success 200 {object} model.Client
// @Failure 404 {object} map[string]string "Client not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /clients/{id} [get]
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

// GetAllClients returns paginated clients.
// @Summary Get paginated clients list
// @Description Get clients with pagination support.
// @Tags Clients
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} dto.PaginatedResult[model.Client]
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /clients [get]
func GetAllClients(page, limit int) (*dto.PaginatedResult[model.Client], error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit
	var clients []model.Client
	var totalCount int64

	if err := database.DB.Model(&model.Client{}).Count(&totalCount).Error; err != nil {
		logs.Error("Error counting clients: " + err.Error())
		return nil, err
	}

	err := database.DB.Preload("Notes").Limit(limit).Offset(offset).Find(&clients).Error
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

// UpdateClient updates client fields except password.
// @Summary Update client info
// @Description Update client details except password.
// @Tags Clients
// @Accept json
// @Param id path int true "Client ID"
// @Param updates body map[string]interface{} true "Fields to update"
// @Success 200 {string} string "Updated successfully"
// @Failure 404 {object} map[string]string "Client not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /clients/{id} [patch]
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
		logs.Warning(fmt.Sprintf("No client updated with ID: %d", id))
		return errors.New("client not found")
	}

	logs.Info(fmt.Sprintf("Updated client with ID: %d", id))
	return nil
}

// DeleteClient deletes a client by ID.
// @Summary Delete client
// @Description Delete client by ID.
// @Tags Clients
// @Param id path int true "Client ID"
// @Success 200 {string} string "Deleted successfully"
// @Failure 404 {object} map[string]string "Client not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /clients/{id} [delete]
func DeleteClient(id uint) error {
	result := database.DB.Delete(&model.Client{}, id)
	if result.Error != nil {
		logs.Error("Error deleting client: " + result.Error.Error())
		return result.Error
	}
	if result.RowsAffected == 0 {
		logs.Warning(fmt.Sprintf("No client deleted with ID: %d", id))
		return errors.New("client not found")
	}

	logs.Info(fmt.Sprintf("Deleted client with ID: %d", id))
	return nil
}

// VerifyPassword checks if a plaintext password matches the hashed one.
// @Summary Verify client password
// @Description Verify plaintext password against hashed password.
// @Tags Clients
// @Param hashedPwd query string true "Hashed password"
// @Param plainPwd query string true "Plain text password"
// @Success 200 {boolean} bool
// @Failure 400 {string} string "Bad request"
// @Router /clients/verify-password [get]
func VerifyPassword(hashedPwd, plainPwd string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPwd), []byte(plainPwd))
	if err != nil {
		logs.Warning("Password verification failed")
		return false
	}
	return true
}
