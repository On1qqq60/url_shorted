package main

import (
	"context"
	"log"
	"time"
	config "url/USER/internal/cfg"
	"url/USER/internal/handler"
	"url/USER/internal/repository"
	"url/USER/internal/service"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	cfg, err := config.LoadEnv()
	if err != nil {
		log.Fatalf("Ошибка конфига: ", err)
	}

	ctx, cansel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cansel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(cfg.MongoURL))
	if err != nil {
		log.Fatalf("Мoнго: ", err)
	}
	defer client.Disconnect(context.Background())

	if err := client.Ping(ctx, nil); err != nil {
		log.Fatal(err)
	}

	app := fiber.New()

	repo := repository.NewTaskService(client, cfg.Database, cfg.Collection)
	srv := service.NewUserService(repo)
	h := handler.NewUserHandler(srv, cfg.JWTSecret)

	app.All("login", h.LoginHandler)
	app.All("register", h.RegisterHandler)

	log.Fatal(app.Listen(":8080"))
}
