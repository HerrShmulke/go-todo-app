package http

import (
	"time"
	"todo-app/internal/auth"
	"todo-app/internal/auth/token"
	"todo-app/internal/ratelimit"
	"todo-app/internal/todo"

	"github.com/gin-gonic/gin"
)

func NewRouter(
	router *gin.RouterGroup,
	accessToken *token.AccessToken,
	todoHandler *todo.Handler,
	authHandler *auth.Handler,
	limiter *ratelimit.Limiter,
) {
	authMiddleware := auth.AuthMiddleware(accessToken)

	todos := router.Group("/todos")
	todos.Use(authMiddleware)
	{
		todos.POST("", todoHandler.Create)
		todos.GET("", todoHandler.List)
		todos.GET("/:id", todoHandler.GetByID)
		todos.DELETE("/:id", todoHandler.Delete)
		todos.PUT("", todoHandler.Update)
		todos.PATCH("/:id/done", todoHandler.Done)
		todos.PATCH("/:id/undone", todoHandler.Undone)
	}

	auth := router.Group("/auth")
	{
		auth.POST(
			"/register",
			limiter.Middleware("register:ip", 3, time.Hour),
			authHandler.Register,
		)

		auth.POST(
			"/login",
			limiter.Middleware("login:ip", 10, time.Minute),
			authHandler.Login,
		)

		auth.POST(
			"/refresh",
			limiter.Middleware("refresh:ip", 30, time.Minute),
			authHandler.Refresh,
		)
		auth.POST("/logout", authHandler.Logout)
	}
}
