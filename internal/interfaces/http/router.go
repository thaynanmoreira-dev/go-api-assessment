// Package http wires the Gin engine: routes, handlers and the centralised
// error middleware.
package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"mundoinvest/internal/interfaces/http/handler"
	"mundoinvest/internal/interfaces/http/middleware"
)

// NewRouter builds the Gin engine with the application routes and middlewares.
func NewRouter(clientHandler *handler.ClientHandler, webhookHandler *handler.WebhookHandler) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), middleware.ErrorHandler())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	clientes := r.Group("/clientes")
	{
		clientes.POST("", clientHandler.Create)
		clientes.GET("", clientHandler.List)
		clientes.GET("/:id", clientHandler.GetByID)
		clientes.PUT("/:id", clientHandler.Update)
		clientes.DELETE("/:id", clientHandler.Delete)
	}

	r.POST("/webhooks/pipefy/card-updated", webhookHandler.CardUpdated)

	return r
}
