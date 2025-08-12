package main

import (
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"notes-back/src/config/database"
	"notes-back/src/config/database/seeders"
	"notes-back/src/enum"
	"notes-back/src/helper/logs"
	"notes-back/src/routes"
	"notes-back/src/util"

	httpSwagger "github.com/swaggo/http-swagger"
	_ "notes-back/docs"
)

func main() {

	if err := godotenv.Load(); err != nil {
		logs.Info("No .env file loaded, using environment variables")
	}

	env := util.GetEnvironment()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	logs.Info("Environment: [" + string(env) + "]")
	logs.Info("Server running. Check docs on http://localhost:" + port + "/swagger/index.html#/")

	database.InitDB()

	if env == enum.Local {
		logs.Info("Running seeders because environment is LOCAL")
		if err := seeders.RunSeeders(database.DB); err != nil {
			logs.Error("Failed to run seeders: " + err.Error())
			os.Exit(1)
		}
	}

	handler := routes.RegisterRoutes()

	mux := http.NewServeMux()
	mux.Handle("/", handler)

	mux.Handle("/swagger/", httpSwagger.WrapHandler)

	err := http.ListenAndServe(":"+port, mux)
	if err != nil {
		logs.Error("Failed to start server: " + err.Error())
		os.Exit(1)
	}
}
