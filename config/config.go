package config

import (
	"context"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"log"
	"time"
)

var DB *mongo.Database

func ConnectDatabase() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI("mongodb://localhost:27017")
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Fatal(err)
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}
	DB = client.Database("ecommerce_db")
	log.Println("Connected to MongoDB!")

	CreateIndexes()
}

func CreateIndexes() {
	ctx := context.Background()

	DB.Collection("users").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    map[string]interface{}{"email": 1},
		Options: options.Index().SetUnique(true)})

	DB.Collection("products").Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: map[string]interface{}{"category": 1}},
		{Keys: map[string]interface{}{"name": "text", "description": "text"}},
	})

	DB.Collection("interactions").Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: map[string]interface{}{"user_id": 1}},
		{Keys: map[string]interface{}{"product_id": 1}},
		{Keys: map[string]interface{}{"user_id": 1, "product_id": 1}},
	})
}
