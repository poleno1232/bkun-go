package main

import (
	"App/internal/config"
	"App/internal/db"
	"App/internal/repositories"
	"App/internal/routes"
	"App/internal/services"
	"log"
)

func main() {
	cfg, err := config.InitConfiguration()
	if err != nil {
		log.Fatalf("failed to init config: %v", err)
	}

	database, err := db.InitializeDB(cfg.GetDB())
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}

	repos := repositories.NewRepositories(database)
	services2 := services.NewServices(database, repos, cfg)

	err = services.TestAuthentication()
	if err != nil {
		log.Fatal(err)
		return
	}

	router := routes.InitializeRouter(cfg.Environment, database, repos, services2)
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
