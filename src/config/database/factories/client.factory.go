package factories

import (
	"fmt"
	"math/rand"
	"time"

	"golang.org/x/crypto/bcrypt"
	"notes-back/src/model"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

func ClientFactory() *model.Client {
	rawPassword := "securepassword123"

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(rawPassword), bcrypt.DefaultCost)
	if err != nil {
		panic(fmt.Sprintf("failed to hash password: %v", err))
	}

	return &model.Client{
		Username: fmt.Sprintf("client_%d", rand.Intn(10000)),
		Email:    fmt.Sprintf("client%d@example.com", rand.Intn(1000000)),
		Password: string(hashedPassword),
	}
}
