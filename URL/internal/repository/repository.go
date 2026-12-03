package repository

import (
	"context"
	"url/URL/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type urlRepository struct {
	coll     *mongo.Collection
	statColl *mongo.Collection
}

type URLRepository interface {
	CreateRecordURL(ctx context.Context, url models.URL) error
	GetAllURLByUserID(ctx context.Context, userID primitive.ObjectID) ([]models.URL, error)
	GetSoursURLFromShortURL(ctx context.Context, shortUrl string) (models.URL, error)
	GetURLStructFromID(ctx context.Context, id primitive.ObjectID) (models.URL, error)
	DeleteURL(ctx context.Context, id primitive.ObjectID) error
	HidenURL(ctx context.Context, id primitive.ObjectID, isHidde bool) error
	Inc(ctx context.Context, stat models.ClickStat) error
	Status(ctx context.Context, urlIDs []primitive.ObjectID) ([]models.ClickStat, error)
}

func NewURLRepository(client mongo.Client, db, col string, dbStat, colStat string) *urlRepository {
	coll := client.Database(db).Collection(col)
	statColl := client.Database(dbStat).Collection(colStat)
	return &urlRepository{
		coll:     coll,
		statColl: statColl,
	}
}

func (r *urlRepository) CreateRecordURL(ctx context.Context, url models.URL) error {
	_, err := r.coll.InsertOne(ctx, url)
	if err != nil {
		return err
	}

	return nil
}

func (r *urlRepository) GetAllURLByUserID(ctx context.Context, userID primitive.ObjectID) ([]models.URL, error) {
	userIDF := bson.M{"user_id": userID}
	cur, err := r.coll.Find(ctx, userIDF)
	if err != nil {
		return []models.URL{}, err
	}
	defer cur.Close(ctx)

	var res []models.URL
	if err = cur.All(ctx, &res); err != nil {
		return []models.URL{}, err
	}

	return res, nil
}

func (r *urlRepository) GetURLStructFromID(ctx context.Context, id primitive.ObjectID) (models.URL, error) {
	var url models.URL
	userID := bson.M{"_id": id}
	err := r.coll.FindOne(ctx, userID).Decode(&url)
	if err != nil {
		return models.URL{}, err
	}

	return url, nil
}

func (r *urlRepository) GetSoursURLFromShortURL(ctx context.Context, shortUrl string) (models.URL, error) {
	var url models.URL
	urlIndx := bson.M{"short_url": shortUrl}
	err := r.coll.FindOne(ctx, urlIndx).Decode(&url)
	if err != nil {
		return models.URL{}, err
	}

	return url, nil
}

func (r *urlRepository) DeleteURL(ctx context.Context, id primitive.ObjectID) error {
	idB := bson.M{"_id": id}
	_, err := r.coll.DeleteOne(ctx, idB)
	if err != nil {
		return err
	}

	return nil
}

func (r *urlRepository) HidenURL(ctx context.Context, id primitive.ObjectID, isHidde bool) error {
	idB := bson.M{"_id": id}
	update := bson.M{
		"$set": bson.M{
			"is_hidden": isHidde,
		},
	}
	res := r.coll.FindOneAndUpdate(ctx, idB, update)
	if err := res.Err(); err != nil {
		return err
	}
	return nil
}

func (r *urlRepository) Inc(ctx context.Context, stat models.ClickStat) error {
	filter := bson.M{"url_id": stat.URLID, "hour": stat.Hour}
	update := bson.M{
		"$inc":         bson.M{"count": stat.Count},
		"$setOnInsert": bson.M{"_id": stat.ID, "url_id": stat.URLID, "hour": stat.Hour},
	}
	_, err := r.statColl.UpdateOne(ctx, filter, update, options.Update().SetUpsert(true))
	if err != nil {
		return err
	}

	return nil
}

func (r *urlRepository) Status(ctx context.Context, urlIDs []primitive.ObjectID) ([]models.ClickStat, error) {
	var res []models.ClickStat
	if len(urlIDs) == 0 {
		return res, nil
	}

	cursor, err := r.statColl.Find(ctx, bson.M{"url_id": bson.M{"$in": urlIDs}})
	if err != nil {
		return []models.ClickStat{}, err
	}
	defer cursor.Close(ctx)

	if err = cursor.All(ctx, &res); err != nil {
		return []models.ClickStat{}, err
	}

	return res, nil
}
