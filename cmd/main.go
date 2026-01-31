package main

import (
	"log"
	"os"
	"pismo/internal/handler"
	"pismo/internal/infrastructure/database"
	"pismo/internal/repository"
	"pismo/internal/router"
	"pismo/internal/service"

	_ "pismo/docs"
)

// @title           Pismo API
// @version         1.0
// @description     Transaction management API for Pismo Code Assessment
// @host            localhost:8080
// @BasePath        /
func main() {
	dbConfig := database.Config{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnv("DB_PORT", "5432"),
		User:     getEnv("DB_USER", "pismo"),
		Password: getEnv("DB_PASSWORD", "pismo123"),
		DBName:   getEnv("DB_NAME", "pismo"),
		SSLMode:  getEnv("DB_SSLMODE", "disable"),
	}

	db, err := database.NewPostgresConnection(dbConfig)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	log.Println("Successfully connected to database")

	accountRepo := repository.NewAccountRepository(db)
	operationTypeRepo := repository.NewOperationTypeRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)

	accountService := service.NewAccountService(accountRepo)
	transactionService := service.NewTransactionService(transactionRepo, accountRepo, operationTypeRepo)

	accountHandler := handler.NewAccountHandler(accountService)
	transactionHandler := handler.NewTransactionHandler(transactionService)

	r := router.SetupRoutes(accountHandler, transactionHandler)

	port := getEnv("PORT", "8080")
	log.Printf("Starting server on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
