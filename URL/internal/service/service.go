package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"time"
	"url/URL/internal/models"
	"url/URL/internal/repository"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type urlService struct {
	repo repository.URLRepository
	port string
}

type URLService interface {
	CreateShortUrl(ctx context.Context, userId primitive.ObjectID, authorName, imputURL string) (primitive.ObjectID, string, error)
	GetAllUrlFromUser(ctx context.Context, userID primitive.ObjectID) ([]models.URL, error)
	GetInputURL(ctx context.Context, end string) (models.URL, error)
	DeleteUrl(ctx context.Context, id primitive.ObjectID, claimsId primitive.ObjectID) error
	UpdateUrl(ctx context.Context, id primitive.ObjectID, claimsId primitive.ObjectID) error
	IncSrv(ctx context.Context, urlId primitive.ObjectID, hour time.Time, count int) error
	StatusSrv(ctx context.Context, userID primitive.ObjectID) ([]models.ClickStat, error)
}

func NewURLService(repo repository.URLRepository, port string) *urlService {
	return &urlService{
		repo: repo,
		port: port,
	}
}

func (s *urlService) CreateShortUrl(ctx context.Context, userId primitive.ObjectID, authorName, imputURL string) (primitive.ObjectID, string, error) {
	ctx, cansel := context.WithTimeout(ctx, time.Second*5)
	defer cansel()
	code := generateShortCode()
	shortUrl := fmt.Sprintf("http://localhost:%s/%s", s.port, code)

	created := models.URL{
		ID:         primitive.NewObjectID(),
		UserID:     userId,
		AuthorName: authorName,
		InputURL:   imputURL,
		ShortURL:   shortUrl,
		CreateAd:   time.Now(),
		UpdateAd:   time.Time{},
		DeleteAd:   time.Time{},
	}

	err := s.repo.CreateRecordURL(ctx, created)
	if err != nil {
		return primitive.ObjectID{}, "", err
	}

	return created.ID, shortUrl, nil
}

func (s *urlService) GetAllUrlFromUser(ctx context.Context, userID primitive.ObjectID) ([]models.URL, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	res, err := s.repo.GetAllURLByUserID(ctx, userID)
	if err != nil {
		return []models.URL{}, err
	}

	return res, nil
}

func (s *urlService) GetInputURL(ctx context.Context, end string) (models.URL, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	shortURL := fmt.Sprintf("http://localhost:%s/%s", s.port, end)
	if shortURL == "" {
		return models.URL{}, errors.New("Ошибка конвертации")
	}

	url, err := s.repo.GetSoursURLFromShortURL(ctx, shortURL)
	if err != nil {
		return models.URL{}, err
	}
	if !url.DeleteAd.IsZero() {
		return models.URL{}, errors.New("Запись удалена")
	}
	if url.IsHidden {
		return models.URL{}, errors.New("Запись Скрыта")
	}

	return url, nil
}

func (s *urlService) DeleteUrl(ctx context.Context, id primitive.ObjectID, claimsId primitive.ObjectID) error {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	url, err := s.repo.GetURLStructFromID(ctx, id)
	if err != nil {
		return err
	}

	if url.UserID != claimsId {
		return errors.New("Это не ваша запись")
	}

	err = s.repo.DeleteURL(ctx, id)
	if err != nil {
		return err
	}

	return nil
}

func (s *urlService) UpdateUrl(ctx context.Context, id primitive.ObjectID, claimsId primitive.ObjectID) error {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	url, err := s.repo.GetURLStructFromID(ctx, id)
	if err != nil {
		return err
	}

	if url.UserID != claimsId {
		return errors.New("Это не ваша запись")
	}

	err = s.repo.HidenURL(ctx, id, true)
	if err != nil {
		return err
	}

	return nil
}

func (s *urlService) IncSrv(ctx context.Context, urlId primitive.ObjectID, hour time.Time, count int) error {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	stat := models.ClickStat{
		ID:    primitive.NewObjectID(),
		URLID: urlId,
		Hour:  hour,
		Count: count,
	}

	return s.repo.Inc(ctx, stat)
}

func (s *urlService) StatusSrv(ctx context.Context, userID primitive.ObjectID) ([]models.ClickStat, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	urls, err := s.repo.GetAllURLByUserID(ctx, userID)
	if err != nil {
		return []models.ClickStat{}, err
	}

	ids := make([]primitive.ObjectID, 0, len(urls))
	for _, item := range urls {
		ids = append(ids, item.ID)
	}

	res, err := s.repo.Status(ctx, ids)
	if err != nil {
		return []models.ClickStat{}, err
	}

	return res, nil
}

func generateShortCode() string {
	bytes := make([]byte, 5)
	rand.Read(bytes)
	return base64.RawURLEncoding.EncodeToString(bytes)[:6]
}
