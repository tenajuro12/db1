package handlers

import (
	"context"
	"e-commerce/config"
	"e-commerce/internal/models"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
	"net/http"
	"time"
)

func RecordInteraction(c *gin.Context) {
	var interaction models.Interaction
	if err := c.ShouldBindJSON(&interaction); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	interaction.Timestamp = time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := config.DB.Collection("interactions").InsertOne(ctx, interaction)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to record interaction"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Interaction recorded"})
}

func GetUserInteractions(c *gin.Context) {
	userID := c.GetString("user_id")
	objectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := config.DB.Collection("interactions").Find(ctx,
		bson.M{"user_id": objectID},
		options.Find().SetSort(bson.M{"timestamp": -1}))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch interactions"})
		return
	}
	defer cursor.Close(ctx)

	var interactions []models.Interaction
	if err = cursor.All(ctx, &interactions); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode interactions"})
		return
	}

	if interactions == nil {
		interactions = []models.Interaction{}
	}

	c.JSON(http.StatusOK, interactions)
}
