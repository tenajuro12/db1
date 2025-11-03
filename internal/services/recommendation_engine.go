package services

import (
	"context"
	"e-commerce/config"
	"e-commerce/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
	"math"
	"sort"
)

type RecommendationEngine struct{}

func (re *RecommendationEngine) calculateRating(interactions []models.Interaction, productID primitive.ObjectID) float64 {
	rating := 0.0
	for _, interaction := range interactions {
		if interaction.ProductID == productID {
			switch interaction.Type {
			case models.View:
				rating += 1.0
			case models.Like:
				rating += 3.0
			case models.Purchase:
				rating += 5.0
			}
		}
	}
	return rating
}

func (re *RecommendationEngine) buildUserItemMatrix(ctx context.Context) (map[primitive.ObjectID]map[primitive.ObjectID]float64, error) {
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

	userInteractions := make(map[primitive.ObjectID][]models.Interaction)
	for _, interaction := range interactions {
		userInteractions[interaction.UserID] = append(userInteractions[interaction.UserID], interaction)
	}

	productCursor, err := config.DB.Collection("products").Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer productCursor.Close(ctx)

	var products []models.Product
	if err = productCursor.All(ctx, &products); err != nil {
		return nil, err
	}

	for userID, userInts := range userInteractions {
		matrix[userID] = make(map[primitive.ObjectID]float64)
		for _, product := range products {
			rating := re.calculateRating(userInts, product.ID)
			if rating > 0 {
				matrix[userID][product.ID] = rating
			}
		}
	}

	return matrix, nil
}

func (re *RecommendationEngine) cosineSimilarity(user1Ratings, user2Ratings map[primitive.ObjectID]float64) float64 {
	var dotProduct, magnitude1, magnitude2 float64

	for productID, rating1 := range user1Ratings {
		if rating2, exists := user2Ratings[productID]; exists {
			dotProduct += rating1 * rating2
		}
		magnitude1 += rating1 * rating1
	}

	for _, rating2 := range user2Ratings {
		magnitude2 += rating2 * rating2
	}

	if magnitude1 == 0 || magnitude2 == 0 {
		return 0
	}

	return dotProduct / (math.Sqrt(magnitude1) * math.Sqrt(magnitude2))
}

func (re *RecommendationEngine) GetRecommendations(ctx context.Context, userID primitive.ObjectID, limit int) ([]models.Product, error) {
	matrix, err := re.buildUserItemMatrix(ctx)
	if err != nil {
		return nil, err
	}

	currentUserRatings, exists := matrix[userID]
	if !exists {
		return re.getPopularProducts(ctx, limit)
	}

	similarities := make(map[primitive.ObjectID]float64)
	for otherUserID, otherUserRatings := range matrix {
		if otherUserID != userID {
			sim := re.cosineSimilarity(currentUserRatings, otherUserRatings)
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
		return re.getPopularProducts(ctx, limit)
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

	return products, nil
}

func (re *RecommendationEngine) getPopularProducts(ctx context.Context, limit int) ([]models.Product, error) {
	pipeline := []bson.M{
		{"$group": bson.M{
			"_id":   "$product_id",
			"count": bson.M{"$sum": 1},
		}},
		{"$sort": bson.M{"count": -1}},
		{"$limit": limit},
	}

	cursor, err := config.DB.Collection("interactions").Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var popularProductIDs []primitive.ObjectID
	for cursor.Next(ctx) {
		var result struct {
			ID primitive.ObjectID `bson:"_id"`
		}
		cursor.Decode(&result)
		popularProductIDs = append(popularProductIDs, result.ID)
	}

	if len(popularProductIDs) == 0 {
		cursor, err := config.DB.Collection("products").Find(ctx, bson.M{},
			options.Find().SetSort(bson.M{"created_at": -1}).SetLimit(int64(limit)))
		if err != nil {
			return nil, err
		}
		defer cursor.Close(ctx)

		var products []models.Product
		cursor.All(ctx, &products)
		return products, nil
	}

	cursor2, err := config.DB.Collection("products").Find(ctx, bson.M{"_id": bson.M{"$in": popularProductIDs}})
	if err != nil {
		return nil, err
	}
	defer cursor2.Close(ctx)

	var products []models.Product
	cursor2.All(ctx, &products)
	return products, nil
}
