package router

import (
	"log"

	"taskmanagement/config"
	"taskmanagement/controllers"
	"taskmanagement/middleware"

	"github.com/gin-gonic/gin"
)

func Router() *gin.Engine {
	config.ConnectDB()
	log.Println("App is ready!")

	r := gin.Default()

	// User routes
	r.POST("/register", controllers.Register)
	r.POST("/login", controllers.Login)

	// Task routes
	r.GET("/tasks", middleware.AuthMiddleware(), controllers.GetTasks)
	r.GET("/tasks/:id", middleware.AuthMiddleware(), controllers.GetTaskByID)
	r.POST("/tasks", middleware.AuthMiddleware(), controllers.CreateTask)
	r.PUT("/tasks/:id", middleware.AuthMiddleware(), controllers.UpdateTask)
	r.DELETE("/tasks/:id", middleware.AuthMiddleware(), controllers.DeleteTask)

	return r
}
