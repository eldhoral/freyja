package main

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"

	route "voca/api/route"
	"voca/bootstrap"
	"voca/domain"
	"voca/repository"
)

func main() {
	app := bootstrap.App()

	env := app.Env

	db := app.DB
	defer app.CloseDBConnection()

	if err := db.AutoMigrate(
		&domain.Wallet{},
		&domain.LedgerEntry{},
		&repository.IdempotencyKey{},
	); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}
	log.Println("Database migration completed successfully")

	timeout := time.Duration(env.ContextTimeout) * time.Second

	gin := gin.Default()

	route.Setup(env, timeout, db, gin)

	gin.Run(env.ServerAddress)
}
