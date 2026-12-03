package service

import (
	"context"
	"errors"
	"time"
	"url/USER/internal/models"
	"url/USER/internal/repository"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

type userService struct {
	r repository.UserRepository
}

type UserService interface {
	Login(ctx context.Context, name string, password string) (error, string, primitive.ObjectID, string)
	Register(ctx context.Context, name string, password string, role string) error
}

func NewUserService(r repository.UserRepository) *userService {
	return &userService{r: r}
}

func (r *userService) Login(ctx context.Context, name string, password string) (error, string, primitive.ObjectID, string) {
	ctx, cansel := context.WithTimeout(ctx, time.Second*5)
	defer cansel()

	user, err := r.r.FindUser(ctx, name)
	if err != nil {
		return err, "", primitive.NilObjectID, ""
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return err, "", primitive.NilObjectID, ""
	}

	return nil, user.Role, user.ID, user.Name
}

func (r *userService) Register(ctx context.Context, name string, password string, role string) error {
	ctx, cansel := context.WithTimeout(ctx, time.Second*5)
	defer cansel()

	hashedPass, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := models.Users{
		ID:       primitive.NewObjectID(),
		Name:     name,
		Password: string(hashedPass),
		Role:     role,
	}

	if err := r.r.CreateUser(ctx, user); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return errors.New("пользователь с таким именем уже есть")
		}
		return err
	}

	return nil
}
