package main

import (
	"log"
	"net/http"
	"performance_manager/src/api"
	brules "performance_manager/src/bRules"
	"performance_manager/src/controllers"
	"performance_manager/src/database"
	"performance_manager/src/database/repositories"
	"performance_manager/src/ui"
)

func main() {
	log.Println("Starting database connection...")
	db, err := database.NewDB()
	if err != nil {
		log.Fatalf("%s: failed to get database connection.\n", err)
	}
	log.Println("Database connected!")

	log.Println("Applying database migrations...")
	err = db.Migrate()
	if err != nil {
		log.Fatalf("%s: failed to apply migrations.\n", err)
	}
	log.Println("Migrations applied!")

	log.Println("Building repositories...")
	userRepo := repositories.UserRepository{DB: db}

	log.Println("Building use cases...")
	authUc := brules.AuthUC{UsrRp: userRepo}

	log.Println("Building controllers...")
	authC := controllers.AuthController{AuthUC: authUc}

	log.Println("Building UI...")
	ui := ui.NewUI()

	log.Println("Building App...")
	app := api.App{Auth: authC, UI: ui}

	server := app.NewAPI()

	log.Println("Starting server on port :8000")

	log.Fatal(http.ListenAndServe(":8000", server))

}
