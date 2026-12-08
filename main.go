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

// main.go is the composition root

// Compostion root is the single place where all the concrete objects are created and connected to each other.
// Since inner circles depend only on abstractions, there must be a place that know the concrete type and actually wire them together.
// The composition root is the only component allowed to know every concrete type, so all the other components don't have to.
// The composition root is usually messy and convoluted but it enables:
//   - Testability: a test can compose the same use cases with fakes, effectively acting as a second composition root.
//   - Replaceability: swapping Postgres or net/http means changing the wiring in one file.
//   - Visibility: the whole dependency graph can be read in one place, from top to bottom.
//   - Pluggability: in Bob's words, main is a plugin to the application. You can have one main for production, another for dev, and another for a CLI,
//     all reusing the same inner layers.
//
// Rules of thumb and anti-patterns:
// - Keep only one, as close to the entry point as possible. Building objects in many places scatters your wiring decisions.
// - Build the graph once at startup. Don't create repositories per request inside handlers.
// - Don't let use cases construct their own dependencies.
// - Avoid a service locator. Don't pass the whole App or a container around so that code can pull whatever it needs. Pass each component only the
// dependencies it actually uses.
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
