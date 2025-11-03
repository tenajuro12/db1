package handlers

import (
	"context"
	"e-commerce/config"
	"e-commerce/internal/models"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
	"math"
	"net/http"
	"sort"
	"time"
)

func GetRecommendations(c *gin.Context) {
	userID := c.GetString("user_id")
	objectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	products, err := generateRecommendations(ctx, objectID, 10)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate recommendations"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"recommendations": products,
		"count":           len(products),
	})
}

func generateRecommendations(ctx context.Context, userID primitive.ObjectID, limit int) ([]models.Product, error) {
	matrix, err := buildUserItemMatrix(ctx)
	if err != nil {
		return nil, err
	}

	currentUserRatings, exists := matrix[userID]
	if !exists {
		return getPopularProducts(ctx, limit)
	}

	similarities := make(map[primitive.ObjectID]float64)
	for otherUserID, otherUserRatings := range matrix {
		if otherUserID != userID {
			sim := cosineSimilarity(currentUserRatings, otherUserRatings)
			if sim > 0 {
				similarities[otherUserID] = sim
			}
		}
	}

	productScores := make(map[primitive.ObjectID]float64)
	for otherUserID, similarity := range similarities {
		for productID, rating := range matrix[otherUserID] {
			if _, alreadyRated := currentUserRatings[productID]; !alreadyRated {
				productScores[productID] += similarity * rating
			}
		}
	}

	type productScore struct {
		ID    primitive.ObjectID
		Score float64
	}
	var scores []productScore
	for productID, score := range productScores {
		scores = append(scores, productScore{ID: productID, Score: score})
	}
	sort.Slice(scores, func(i, j int) bool {
		return scores[i].Score > scores[j].Score
	})

	var productIDs []primitive.ObjectID
	for i := 0; i < len(scores) && i < limit; i++ {
		productIDs = append(productIDs, scores[i].ID)
	}

	if len(productIDs) == 0 {
		return getPopularProducts(ctx, limit)
	}

	cursor, err := config.DB.Collection("products").Find(ctx, bson.M{"_id": bson.M{"$in": productIDs}})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var products []models.Product
	if err = cursor.All(ctx, &products); err != nil {
		return nil, err
	}

	if products == nil {
		products = []models.Product{}
	}

	return products, nil
}

func buildUserItemMatrix(ctx context.Context) (map[primitive.ObjectID]map[primitive.ObjectID]float64, error) {
	matrix := make(map[primitive.ObjectID]map[primitive.ObjectID]float64)

	cursor, err := config.DB.Collection("interactions").Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var interactions []models.Interaction
	if err = cursor.All(ctx, &interactions); err != nil {
		return nil, err
	}

	for _, interaction := range interactions {
		if matrix[interaction.UserID] == nil {
			matrix[interaction.UserID] = make(map[primitive.ObjectID]float64)
		}

		rating := 0.0
		switch interaction.Type {
		case "view":
			rating = 1.0
		case "like":
			rating = 3.0
		case "purchase":
			rating = 5.0
		}

		if existing := matrix[interaction.UserID][interaction.ProductID]; existing < rating {
			matrix[interaction.UserID][interaction.ProductID] = rating
		}
	}

	return matrix, nil
}

func cosineSimilarity(user1, user2 map[primitive.ObjectID]float64) float64 {
	var dotProduct, magnitude1, magnitude2 float64

	for productID, rating1 := range user1 {
		if rating2, exists := user2[productID]; exists {
			dotProduct += rating1 * rating2
		}
		magnitude1 += rating1 * rating1
	}

	for _, rating2 := range user2 {
		magnitude2 += rating2 * rating2
	}

	if magnitude1 == 0 || magnitude2 == 0 {
		return 0
	}

	return dotProduct / (math.Sqrt(magnitude1) * math.Sqrt(magnitude2))
}

func getPopularProducts(ctx context.Context, limit int) ([]models.Product, error) {
	findOptions := options.Find().SetSort(bson.M{"created_at": -1}).SetLimit(int64(limit))
	cursor, err := config.DB.Collection("products").Find(ctx, bson.M{}, findOptions)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var products []models.Product
	if err = cursor.All(ctx, &products); err != nil {
		return nil, err
	}

	if products == nil {
		products = []models.Product{}
	}

	return products, nil
}
