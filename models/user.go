package models

import (
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID       primitive.ObjectID `bson:"_id,omitempty"`
	Email    string             `json:"email" binding:"required,email"`
	Password string             `json:"password,omitempty" binding:"required,min=8"`
	Role     string             `json:"role"`
}

type Claims struct {
	UserID primitive.ObjectID `bson:"_id,omitempty"`
	Email  string             `json:"email"`
	Role   string             `json:"role"`
	jwt.RegisteredClaims
}
