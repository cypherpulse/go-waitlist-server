package repository

import "time"

type WaitlistRecord struct {
	Email       string    `bson:"email"`
	UseCase     string    `bson:"useCase"`
	Frustration string    `bson:"frustration"`
	ExtraInfo   string    `bson:"extraInfo,omitempty"`
	Source      string    `bson:"source,omitempty"`
	CreatedAt   time.Time `bson:"createdAt"`
}
