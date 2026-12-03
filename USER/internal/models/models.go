package models

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Users struct {
	ID       primitive.ObjectID `bson:"_id,omitempty"`
	Name     string             `bson:"name"`
	Role     string             `bson:"role"`
	Password string             `bson:"password"`
}

type Claims struct {
	ID   primitive.ObjectID `json:"id"`
	Name string             `json:"name"`
	Role string             `json:"role"`
	jwt.RegisteredClaims
}

type Session struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	UserID    primitive.ObjectID `bson:"user_id"`
	Token     string             `bson:"token"`
	ExpiresAt time.Time          `bson:"expires_at"`
}

// type URL struct {
// 	ID         primitive.ObjectID `bson:"_id"`
// 	UserID     primitive.ObjectID `bson:"user_id"`
// 	AuthorName string             `bson:"author_name"`
// 	InputURL   string             `bson:"imput_url"`
// 	ShortURL   string             `bson:"short_url"`
// }

type CreateUserRequest struct {
	Name     string `json:"name"`
	Role     string `json:"role"`
	Password string `json:"password"`
}

type LoginUserRequest struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

type UserResponse struct {
	Name string `json:"name"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
