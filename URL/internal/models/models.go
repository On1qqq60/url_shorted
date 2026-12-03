package models

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type URL struct {
	ID         primitive.ObjectID `bson:"_id"`
	UserID     primitive.ObjectID `bson:"user_id"`
	AuthorName string             `bson:"author_name"`
	InputURL   string             `bson:"imput_url"`
	ShortURL   string             `bson:"short_url"`
	IsHidden   bool               `bson:"is_hidden"`
	CreateAd   time.Time          `bson:"create_at"`
	UpdateAd   time.Time          `bson:"update_at"`
	DeleteAd   time.Time          `bson:"delete_at"`
}

type Claims struct {
	ID   primitive.ObjectID `json:"id"`
	Name string             `json:"name"`
	Role string             `json:"role"`
	jwt.RegisteredClaims
}

type ClickStat struct {
	ID    primitive.ObjectID `bson:"_id,omitempty"`
	URLID primitive.ObjectID `bson:"url_id"`
	Hour  time.Time          `bson:"hour"`
	Count int                `bson:"count"`
}

// Error
type ErrorResponse struct {
	Error string `json:"error"`
}

// DTO
// Create
type CreateReqDTO struct {
	InputURL string `json:"imput_url"`
}

type CreateRespDTO struct {
	ID         primitive.ObjectID `json:"id"`
	AuthorName string             `json:"author_name"`
	InputURL   string             `json:"imput_url"`
	ShortURL   string             `json:"short_url"`
}

// Find
type FindAllRespDTO struct {
	ID         primitive.ObjectID `json:"id"`
	AuthorName string             `json:"author_name"`
	InputURL   string             `json:"imput_url"`
	ShortURL   string             `json:"short_url"`
}

// Delete
type DeleteReqDTO struct {
	ID     primitive.ObjectID `json:"id"`
	UserID primitive.ObjectID `json:"user_id"`
}

// SoftDelete
type UpdateReqDTO struct {
	ID     primitive.ObjectID `json:"id"`
	UserID primitive.ObjectID `json:"user_id"`
}
