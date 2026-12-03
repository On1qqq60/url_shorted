package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"url/URL/internal/config"
	"url/URL/internal/handler"
	"url/URL/internal/middleware"
	"url/URL/internal/models"
	"url/URL/internal/probe"
	"url/URL/internal/repository"
	"url/URL/internal/service"
	"url/URL/internal/status"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var drop atomic.Int64
var quit = make(chan os.Signal, 1)

func main() {
	cfg, err := config.InitConfig()
	if err != nil {
		log.Fatalf("Ошибка конфига: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	workerCtx, workerCancel := context.WithCancel(context.Background())
	defer workerCancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(cfg.MongoURL))
	if err != nil {
		log.Fatalf("Мoнго: %v", err)
	}
	defer client.Disconnect(context.Background())

	if err := client.Ping(ctx, nil); err != nil {
		log.Fatal(err)
	}

	links := client.Database(cfg.Database).Collection(cfg.Collection)
	stats := client.Database(cfg.DatabaseStats).Collection(cfg.CollectionStats)
	if err := ensureURLIndexes(ctx, links); err != nil {
		log.Fatalf("Индексы ссылок: %v", err)
	}
	if err := ensureStatsIndexes(ctx, stats); err != nil {
		log.Fatalf("Индексы статистики: %v", err)
	}

	app := fiber.New()

	repo := repository.NewURLRepository(*client, cfg.Database, cfg.Collection, cfg.DatabaseStats, cfg.CollectionStats)
	srv := service.NewURLService(repo, cfg.Port)

	cliks := make(chan models.ClickStat, 10000)
	defer close(cliks)
	miss := make(chan models.ClickStat, 1000)
	defer close(miss)

	go status.Run(workerCtx, cliks, srv)

	h := handler.NewURLHndler(srv, cliks, &drop, cfg.JWTSecret)

	app.Get("/health", probe.Health)
	app.Get("/ready", probe.Ready(func(ctx context.Context) error {
		return client.Ping(ctx, nil)
	}))
	app.Get("/:end", h.RedirectByShortURL)

	api := app.Group("/api", middleware.Auth(cfg.JWTSecret))
	api.Post("/delete_forever", h.DeleteForeverHandler)
	api.Post("/soft_delete", h.HiddenURLHandler)
	api.Post("/short_url", h.CreateURLHandler)
	api.Get("/urls", h.FindAllURLFromUserHandler)
	api.Get("/redirect_status", h.RedirectStatusHandler)

	go func() {
		if err := app.Listen(":" + strings.TrimPrefix(cfg.Port, ":")); err != nil {
			log.Println(err)
		}
	}()

	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	workerCancel()
	_ = app.Shutdown()
	fmt.Println("Пропущено редиректов:", drop.Load())
}

func ensureURLIndexes(ctx context.Context, coll *mongo.Collection) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if _, err := coll.Indexes().DropOne(ctx, "userId_unique"); err != nil && !missingIndex(err) {
		return err
	}

	_, err := coll.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "user_id", Value: 1}},
			Options: options.Index().SetName("user_id"),
		},
		{
			Keys:    bson.D{{Key: "short_url", Value: 1}},
			Options: options.Index().SetUnique(true).SetName("shortUrl_unique"),
		},
	})

	return err
}

func missingIndex(err error) bool {
	var cmd mongo.CommandError
	if errors.As(err, &cmd) {
		return cmd.Code == 26 || cmd.Code == 27
	}
	msg := err.Error()
	return strings.Contains(msg, "index not found") || strings.Contains(msg, "ns not found")
}

func ensureStatsIndexes(ctx context.Context, coll *mongo.Collection) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	_, err := coll.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "url_id", Value: 1},
				{Key: "hour", Value: 1},
			},
			Options: options.Index().SetUnique(true).SetName("urlId_hour_unique"),
		},
	})

	return err
}
