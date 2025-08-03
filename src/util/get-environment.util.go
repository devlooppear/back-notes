package util

import (
	"notes-back/src/enum"
	"os"
	"strings"
)

func GetEnvironment() enum.Environment {
	env := strings.ToUpper(os.Getenv("ENVIRONMENT"))
	switch env {
	case string(enum.Local):
		return enum.Local
	case string(enum.Develop):
		return enum.Develop
	case string(enum.Homolog):
		return enum.Homolog
	case string(enum.Production):
		return enum.Production
	default:
		return enum.Local
	}
}
