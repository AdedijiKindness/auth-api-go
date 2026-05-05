package main

import (
	"github.com/gin-gonic/gin"

	"authSys/internal/middleware"

	"authSys/internal/handlers"
)

func main() {
	newrouter := gin.Default()
	newrouter.Use(middleware.LoggerMiddleware())
	group := newrouter.Group("accounts/")
	group.POST("create/", handlers.CreateAccount)
	group.GET("fetchusers/", handlers.GetUsers)
	group.POST("login/", handlers.LoginUser)
	newrouter.Run("localhost:8080")
}
