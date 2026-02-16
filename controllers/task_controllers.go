package controllers

import (
	"errors"
	"log"
	"net/http"
	"taskmanagement/config"
	"taskmanagement/data"
	"taskmanagement/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// Here we define our User Controllers
func Register(c *gin.Context) {
	user, err := data.RegisterHandler(c)
	if err != nil {
		log.Printf("ERROR in Register: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "registration failed",
			"details": err.Error(),
		})
		return
	}
	c.JSON(http.StatusCreated, user)
}

func Login(c *gin.Context) {
	token, err := data.LoginHandler(c)
	if err != nil {
		log.Printf("ERROR in Login: %v", err)
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "login failed",
			"details": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token})
}

func getUserIDFromContext(c *gin.Context) (primitive.ObjectID, bool) {
	userIDInterface, exists := c.Get("user_id")
	if !exists {
		return primitive.NilObjectID, false
	}

	userID, ok := userIDInterface.(primitive.ObjectID)
	if !ok {
		return primitive.NilObjectID, false
	}

	return userID, true
}

// This function is for Task CRUD operations
func getTaskCollection() (*mongo.Collection, error) {
	if config.Client == nil {
		return nil, errors.New("MongoDB client not initialized")
	}
	return config.Client.Database(config.DBName).Collection("tasks"), nil
}

func GetTasks(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	tasks, err := data.GetTasks(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not fetch tasks"})
		return
	}

	c.JSON(http.StatusOK, tasks)
}

func GetTaskByID(c *gin.Context) {
	id := c.Param("id")

	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	task, err := data.GetTaskByID(id, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}

	c.JSON(http.StatusOK, task)
}

func CreateTask(c *gin.Context) {
	var task models.Task

	if err := c.ShouldBindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	result, err := data.CreateTask(task, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create task"})
		return
	}

	c.JSON(http.StatusCreated, result)
}

func UpdateTask(c *gin.Context) {
	id := c.Param("id")

	var update bson.M
	if err := c.ShouldBindJSON(&update); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	result, err := data.UpdateTask(id, userID, update)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update task"})
		return
	}

	c.JSON(http.StatusOK, result)
}

func DeleteTask(c *gin.Context) {
	id := c.Param("id")

	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	result, err := data.DeleteTask(id, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not delete task"})
		return
	}

	c.JSON(http.StatusOK, result)
}
