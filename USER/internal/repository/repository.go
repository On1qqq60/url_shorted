package repository

import (
	"context"
	"url/USER/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type userRepository struct {
	coll *mongo.Collection
}

type UserRepository interface {
	CreateUser(ctx context.Context, user models.Users) error
	FindUser(ctx context.Context, name string) (models.Users, error)
}

func NewTaskService(client *mongo.Client, db string, col string) *userRepository {
	collection := client.Database(db).Collection(col)
	return &userRepository{coll: collection}
}

func (s *userRepository) CreateUser(ctx context.Context, user models.Users) error {
	_, err := s.coll.InsertOne(ctx, user)
	if err != nil {
		return err
	}

	return nil
}

func (s *userRepository) FindUser(ctx context.Context, name string) (models.Users, error) {
	var user models.Users
	filter := bson.M{"name": name}
	err := s.coll.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		return models.Users{}, err
	}

	return user, nil
}
