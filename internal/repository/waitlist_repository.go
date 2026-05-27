package repository

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var (
	ErrDuplicateEmail = errors.New("duplicate email")
)

type WaitlistRepository struct {
	collection *mongo.Collection
}

func NewWaitlistRepository(client *mongo.Client, dbName string) *WaitlistRepository {
	return &WaitlistRepository{collection: client.Database(dbName).Collection("waitlist")}
}

func (r *WaitlistRepository) EnsureIndexes(ctx context.Context) error {
	idx := mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	}
	_, err := r.collection.Indexes().CreateOne(ctx, idx)
	return err
}

func (r *WaitlistRepository) Insert(ctx context.Context, rec WaitlistRecord) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	_, err := r.collection.InsertOne(ctx, rec)
	if err == nil {
		return nil
	}

	if mongo.IsDuplicateKeyError(err) {
		return ErrDuplicateEmail
	}

	var we mongo.WriteException
	if errors.As(err, &we) {
		for _, e := range we.WriteErrors {
			if e.Code == 11000 {
				return ErrDuplicateEmail
			}
		}
	}
	return err
}
