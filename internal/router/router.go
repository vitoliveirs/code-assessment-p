package router

import (
	"pismo/internal/handler"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRoutes(accountHandler *handler.AccountHandler, transactionHandler *handler.TransactionHandler) *gin.Engine {
	r := gin.Default()

	r.POST("/accounts", accountHandler.CreateAccount)
	r.GET("/accounts/:accountId", accountHandler.GetAccountByID)
	r.POST("/transactions", transactionHandler.CreateTransaction)

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return r
}