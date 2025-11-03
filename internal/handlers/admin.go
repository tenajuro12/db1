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
	"sort"
	"strconv"
	"time"
)

func GetAllUsers(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := config.DB.Collection("users").Find(ctx, bson.M{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch users"})
		return
	}
	defer cursor.Close(ctx)

	var users []models.User
	if err = cursor.All(ctx, &users); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode users"})
		return
	}

	if users == nil {
		users = []models.User{}
	}

	c.JSON(http.StatusOK, gin.H{
		"users": users,
		"count": len(users),
	})
}

func GetAllInteractions(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Pagination
	page := c.DefaultQuery("page", "1")
	limit := c.DefaultQuery("limit", "50")

	pageNum, _ := strconv.Atoi(page)
	limitNum, _ := strconv.Atoi(limit)
	skip := (pageNum - 1) * limitNum

	// Get filter type if provided
	interactionType := c.Query("type")
	filter := bson.M{}
	if interactionType != "" {
		filter["type"] = interactionType
	}

	// Count total
	total, err := config.DB.Collection("interactions").CountDocuments(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to count interactions"})
		return
	}

	// Get interactions with user and product details
	pipeline := []bson.M{
		{"$match": filter},
		{"$sort": bson.M{"timestamp": -1}},
		{"$skip": skip},
		{"$limit": limitNum},
		{"$lookup": bson.M{
			"from":         "users",
			"localField":   "user_id",
			"foreignField": "_id",
			"as":           "user",
		}},
		{"$lookup": bson.M{
			"from":         "products",
			"localField":   "product_id",
			"foreignField": "_id",
			"as":           "product",
		}},
		{"$unwind": bson.M{
			"path":                       "$user",
			"preserveNullAndEmptyArrays": true,
		}},
		{"$unwind": bson.M{
			"path":                       "$product",
			"preserveNullAndEmptyArrays": true,
		}},
	}

	cursor, err := config.DB.Collection("interactions").Aggregate(ctx, pipeline)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch interactions"})
		return
	}
	defer cursor.Close(ctx)

	var interactions []bson.M
	if err = cursor.All(ctx, &interactions); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode interactions"})
		return
	}

	if interactions == nil {
		interactions = []bson.M{}
	}

	c.JSON(http.StatusOK, gin.H{
		"interactions": interactions,
		"total":        total,
		"page":         pageNum,
		"limit":        limitNum,
		"pages":        (total + int64(limitNum) - 1) / int64(limitNum),
	})
}

func GetInteractionStats(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Overall stats
	pipeline := []bson.M{
		{"$group": bson.M{
			"_id":   "$type",
			"count": bson.M{"$sum": 1},
		}},
	}

	cursor, err := config.DB.Collection("interactions").Aggregate(ctx, pipeline)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get stats"})
		return
	}
	defer cursor.Close(ctx)

	var stats []bson.M
	cursor.All(ctx, &stats)

	// Top products
	topProductsPipeline := []bson.M{
		{"$group": bson.M{
			"_id":   "$product_id",
			"count": bson.M{"$sum": 1},
		}},
		{"$sort": bson.M{"count": -1}},
		{"$limit": 10},
		{"$lookup": bson.M{
			"from":         "products",
			"localField":   "_id",
			"foreignField": "_id",
			"as":           "product",
		}},
		{"$unwind": "$product"},
	}

	cursor2, _ := config.DB.Collection("interactions").Aggregate(ctx, topProductsPipeline)
	defer cursor2.Close(ctx)

	var topProducts []bson.M
	cursor2.All(ctx, &topProducts)

	// Active users
	activeUsersPipeline := []bson.M{
		{"$group": bson.M{
			"_id":   "$user_id",
			"count": bson.M{"$sum": 1},
		}},
		{"$sort": bson.M{"count": -1}},
		{"$limit": 10},
		{"$lookup": bson.M{
			"from":         "users",
			"localField":   "_id",
			"foreignField": "_id",
			"as":           "user",
		}},
		{"$unwind": "$user"},
	}

	cursor3, _ := config.DB.Collection("interactions").Aggregate(ctx, activeUsersPipeline)
	defer cursor3.Close(ctx)

	var activeUsers []bson.M
	cursor3.All(ctx, &activeUsers)

	c.JSON(http.StatusOK, gin.H{
		"stats":       stats,
		"topProducts": topProducts,
		"activeUsers": activeUsers,
	})
}

func DeleteProduct(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := config.DB.Collection("products").DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete product"})
		return
	}

	if result.DeletedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Product deleted successfully"})
}

func UpdateProduct(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	var product models.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	update := bson.M{
		"$set": bson.M{
			"name":        product.Name,
			"description": product.Description,
			"category":    product.Category,
			"price":       product.Price,
			"stock":       product.Stock,
			"rating":      product.Rating,
		},
	}

	result, err := config.DB.Collection("products").UpdateOne(ctx, bson.M{"_id": objectID}, update)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update product"})
		return
	}

	if result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	product.ID = objectID
	c.JSON(http.StatusOK, product)
}

// Get product details with interactions
func GetProductDetails(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Get product
	var product models.Product
	err = config.DB.Collection("products").FindOne(ctx, bson.M{"_id": objectID}).Decode(&product)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	// Get interaction stats for this product
	pipeline := []bson.M{
		{"$match": bson.M{"product_id": objectID}},
		{"$group": bson.M{
			"_id":   "$type",
			"count": bson.M{"$sum": 1},
		}},
	}

	cursor, _ := config.DB.Collection("interactions").Aggregate(ctx, pipeline)
	defer cursor.Close(ctx)

	var interactionStats []bson.M
	cursor.All(ctx, &interactionStats)

	// Record view if user is logged in
	userID := c.GetString("user_id")
	if userID != "" {
		userObjectID, _ := primitive.ObjectIDFromHex(userID)
		interaction := models.Interaction{
			UserID:    userObjectID,
			ProductID: objectID,
			Type:      "view",
			Timestamp: time.Now(),
		}
		config.DB.Collection("interactions").InsertOne(ctx, interaction)
	}

	c.JSON(http.StatusOK, gin.H{
		"product":          product,
		"interactionStats": interactionStats,
	})
}

// Performance optimized recommendation with caching
func GetRecommendationsOptimized(c *gin.Context) {
	userID := c.GetString("user_id")
	objectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	limitStr := c.DefaultQuery("limit", "10")
	limit, _ := strconv.Atoi(limitStr)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Use indexed queries and projection
	products, err := generateRecommendationsOptimized(ctx, objectID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate recommendations"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"recommendations": products,
		"count":           len(products),
	})
}

func generateRecommendationsOptimized(ctx context.Context, userID primitive.ObjectID, limit int) ([]models.Product, error) {
	// Use indexed fields and projection to reduce data transfer
	findOptions := options.Find().SetProjection(bson.M{
		"user_id":    1,
		"product_id": 1,
		"type":       1,
	})

	cursor, err := config.DB.Collection("interactions").Find(ctx, bson.M{}, findOptions)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var interactions []models.Interaction
	if err = cursor.All(ctx, &interactions); err != nil {
		return nil, err
	}

	// Build sparse matrix (only store non-zero values)
	userRatings := make(map[primitive.ObjectID]map[primitive.ObjectID]float64)

	for _, interaction := range interactions {
		if userRatings[interaction.UserID] == nil {
			userRatings[interaction.UserID] = make(map[primitive.ObjectID]float64)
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

		if existing := userRatings[interaction.UserID][interaction.ProductID]; existing < rating {
			userRatings[interaction.UserID][interaction.ProductID] = rating
		}
	}

	currentUserRatings, exists := userRatings[userID]
	if !exists || len(currentUserRatings) == 0 {
		return getPopularProductsOptimized(ctx, limit)
	}

	// Calculate similarities only with users who have common products
	type similarUser struct {
		id         primitive.ObjectID
		similarity float64
	}

	var similarities []similarUser
	for otherUserID, otherRatings := range userRatings {
		if otherUserID == userID {
			continue
		}

		// Quick check: do they have common products?
		hasCommon := false
		for productID := range currentUserRatings {
			if _, exists := otherRatings[productID]; exists {
				hasCommon = true
				break
			}
		}

		if !hasCommon {
			continue
		}

		sim := cosineSimilarity(currentUserRatings, otherRatings)
		if sim > 0.1 { // Threshold to filter out very low similarities
			similarities = append(similarities, similarUser{id: otherUserID, similarity: sim})
		}
	}

	// Sort by similarity
	sort.Slice(similarities, func(i, j int) bool {
		return similarities[i].similarity > similarities[j].similarity
	})

	// Use only top N similar users
	topN := 50
	if len(similarities) > topN {
		similarities = similarities[:topN]
	}

	// Calculate scores
	productScores := make(map[primitive.ObjectID]float64)
	for _, simUser := range similarities {
		for productID, rating := range userRatings[simUser.id] {
			if _, alreadyRated := currentUserRatings[productID]; !alreadyRated {
				productScores[productID] += simUser.similarity * rating
			}
		}
	}

	// Sort by score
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

	// Get top products
	var productIDs []primitive.ObjectID
	for i := 0; i < len(scores) && i < limit; i++ {
		productIDs = append(productIDs, scores[i].ID)
	}

	if len(productIDs) == 0 {
		return getPopularProductsOptimized(ctx, limit)
	}

	// Fetch products with projection
	cursor2, err := config.DB.Collection("products").Find(ctx, bson.M{"_id": bson.M{"$in": productIDs}})
	if err != nil {
		return nil, err
	}
	defer cursor2.Close(ctx)

	var products []models.Product
	if err = cursor2.All(ctx, &products); err != nil {
		return nil, err
	}

	if products == nil {
		products = []models.Product{}
	}

	return products, nil
}

func getPopularProductsOptimized(ctx context.Context, limit int) ([]models.Product, error) {
	// Use aggregation with limit for better performance
	pipeline := []bson.M{
		{"$group": bson.M{
			"_id":   "$product_id",
			"count": bson.M{"$sum": 1},
			"score": bson.M{"$sum": bson.M{
				"$switch": bson.M{
					"branches": []bson.M{
						{"case": bson.M{"$eq": []interface{}{"$type", "view"}}, "then": 1},
						{"case": bson.M{"$eq": []interface{}{"$type", "like"}}, "then": 3},
						{"case": bson.M{"$eq": []interface{}{"$type", "purchase"}}, "then": 5},
					},
					"default": 0,
				},
			}},
		}},
		{"$sort": bson.M{"score": -1}},
		{"$limit": limit},
	}

	cursor, err := config.DB.Collection("interactions").Aggregate(ctx, pipeline)
	if err != nil {
		// Fallback to latest products
		findOptions := options.Find().SetSort(bson.M{"created_at": -1}).SetLimit(int64(limit))
		cursor2, err := config.DB.Collection("products").Find(ctx, bson.M{}, findOptions)
		if err != nil {
			return nil, err
		}
		defer cursor2.Close(ctx)

		var products []models.Product
		cursor2.All(ctx, &products)
		if products == nil {
			products = []models.Product{}
		}
		return products, nil
	}
	defer cursor.Close(ctx)

	var popularIDs []struct {
		ID primitive.ObjectID `bson:"_id"`
	}
	cursor.All(ctx, &popularIDs)

	if len(popularIDs) == 0 {
		findOptions := options.Find().SetSort(bson.M{"created_at": -1}).SetLimit(int64(limit))
		cursor2, _ := config.DB.Collection("products").Find(ctx, bson.M{}, findOptions)
		defer cursor2.Close(ctx)

		var products []models.Product
		cursor2.All(ctx, &products)
		if products == nil {
			products = []models.Product{}
		}
		return products, nil
	}

	var ids []primitive.ObjectID
	for _, item := range popularIDs {
		ids = append(ids, item.ID)
	}

	cursor2, err := config.DB.Collection("products").Find(ctx, bson.M{"_id": bson.M{"$in": ids}})
	if err != nil {
		return nil, err
	}
	defer cursor2.Close(ctx)

	var products []models.Product
	cursor2.All(ctx, &products)
	if products == nil {
		products = []models.Product{}
	}

	return products, nil
}
