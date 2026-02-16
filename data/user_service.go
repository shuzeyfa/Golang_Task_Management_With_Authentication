package data

import (
	"context"
	"errors"
	"net/http"
	"os"
	"taskmanagement/config"
	"taskmanagement/models"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

func getUserCollection() (*mongo.Collection, error) {
	if config.Client == nil {
		return nil, errors.New("MongoDB client not initialized - call config.ConnectDB() first")
	}
	return config.Client.Database(config.DBName).Collection("users"), nil
}

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func RegisterHandler(c *gin.Context) (models.User, error) {

	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return models.User{}, errors.New("invalid request data")
	}

	// Hash password with bcrypt (cost factor 12)
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		12,
	)
	if err != nil {
		return models.User{}, errors.New("failed to hash password")
	}

	collection, err := getUserCollection()
	if err != nil {
		return models.User{}, errors.New("failed to get user collection")
	}

	cursor, err := collection.Find(context.Background(), bson.M{})
	if err != nil {
		return models.User{}, errors.New("failed to query users from database")
	}
	defer cursor.Close(context.Background())

	var users []models.User
	if err = cursor.All(context.Background(), &users); err != nil {
		return models.User{}, err
	}

	// Check if email already exists
	for _, u := range users {
		if u.Email == req.Email {
			return models.User{}, errors.New("user already exists")
		}
	}

	user := &models.User{
		Email:    req.Email,
		Password: string(hashedPassword),
		Role:     "user",
		ID:       primitive.NewObjectID(),
	}

	_, err = collection.InsertOne(context.Background(), user)
	if err != nil {
		return models.User{}, errors.New("failed to create user in database")
	}

	return *user, nil
}

func LoginHandler(c *gin.Context) (string, error) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return "", errors.New("invalid login request")
	}

	collection, err := getUserCollection()
	if err != nil {
		return "", errors.New("failed to get user collection")
	}

	cursor, err := collection.Find(context.Background(), bson.M{})
	if err != nil {
		return "", errors.New("failed to query users from database")
	}
	defer cursor.Close(context.Background())

	var users []models.User
	if err = cursor.All(context.Background(), &users); err != nil {
		return "", err
	}

	var user *models.User
	for _, u := range users {
		if u.Email == req.Email {
			user = &u
			break
		}
	}

	if user == nil {
		return "", errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(req.Password),
	); err != nil {
		return "", errors.New("invalid credentials")
	}

	expirationTime := time.Now().Add(24 * time.Hour)

	claims := &models.Claims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "taskmanagementapi",
		},
	}

	JWTSecret := []byte(os.Getenv("JWT_SECRET"))

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(JWTSecret)
	if err != nil {
		return "", errors.New("failed to generate token")
	}

	c.JSON(http.StatusOK, gin.H{
		"token":      tokenString,
		"type":       "Bearer",
		"expires_in": 86400, // 24 hours in seconds
	})

	return tokenString, nil
}
