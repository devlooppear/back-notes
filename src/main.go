package main

import (
	"notes-back/src/config/database"
	"notes-back/src/helper/logs"
	"notes-back/src/routes"
	"net/http"
	"os"
)

func main() {
	database.InitDB()

	var PORT = "8080"

	handler := routes.RegisterRoutes()

	logs.Info("Server running on http://localhost:" + PORT)
	err := http.ListenAndServe(":"+PORT, handler)
	if err != nil {
		logs.Error("An error happened while trying to start server: " + err.Error())
		os.Exit(1)
	}
}
