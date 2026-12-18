package db

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Mongo struct {
	Client *mongo.Client
	DB     *mongo.Database
}

func Connect(uri, dbName string) (*Mongo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}

	if err := client.Ping(ctx, nil); err != nil {
		log.Printf("warning: mongodb ping failed (%v) - ensure MongoDB is running at %s", err, uri)
		return &Mongo{Client: client, DB: client.Database(dbName)}, nil
	}

	log.Printf("connected to MongoDB database: %s", dbName)
	return &Mongo{Client: client, DB: client.Database(dbName)}, nil
}
