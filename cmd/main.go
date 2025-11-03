package main

import (
	"context"
	"e-commerce/config"
	"e-commerce/internal/handlers"
	"e-commerce/internal/middleware"
	"log"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	log.Println("🔄 Connecting to MongoDB...")
	clientOptions := options.Client().ApplyURI("mongodb://localhost:27017")
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Fatal("❌ MongoDB connection failed:", err)
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatal("❌ MongoDB ping failed:", err)
	}

	config.DB = client.Database("ecommerce_db")
	log.Println("✅ Connected to MongoDB!")

	createIndexes()

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://127.0.0.1:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	setupRoutes(r)

	log.Println("🚀 Server starting on http://localhost:8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("❌ Failed to start server:", err)
	}
}

func createIndexes() {
	ctx := context.Background()

	log.Println("🔄 Creating database indexes...")

	_, err := config.DB.Collection("users").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    map[string]interface{}{"email": 1},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		log.Printf("⚠️  User index creation warning: %v\n", err)
	}

	_, err = config.DB.Collection("products").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: map[string]interface{}{"category": 1},
	})
	if err != nil {
		log.Printf("⚠️  Product category index warning: %v\n", err)
	}

	_, err = config.DB.Collection("products").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: map[string]interface{}{"name": "text", "description": "text"},
	})
	if err != nil {
		log.Printf("⚠️  Product text index warning: %v\n", err)
	}

	_, err = config.DB.Collection("interactions").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: map[string]interface{}{"user_id": 1},
	})
	if err != nil {
		log.Printf("⚠️  Interaction user_id index warning: %v\n", err)
	}

	_, err = config.DB.Collection("interactions").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: map[string]interface{}{"product_id": 1},
	})
	if err != nil {
		log.Printf("⚠️  Interaction product_id index warning: %v\n", err)
	}

	_, err = config.DB.Collection("interactions").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: map[string]interface{}{"user_id": 1, "product_id": 1},
	})
	if err != nil {
		log.Printf("⚠️  Interaction compound index warning: %v\n", err)
	}

	log.Println("✅ Database indexes created")
}

func setupRoutes(r *gin.Engine) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy", "database": "connected"})
	})

	api := r.Group("/api")
	{
		// Auth routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", handlers.Register)
			auth.POST("/login", handlers.Login)
		}

		// Public product routes
		products := api.Group("/products")
		{
			products.GET("", handlers.GetProducts)
			products.GET("/:id", handlers.GetProduct)
		}

		// Protected user routes
		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware())
		{
			protected.POST("/interactions", handlers.RecordInteraction)
			protected.GET("/interactions", handlers.GetUserInteractions)
			protected.GET("/recommendations", handlers.GetRecommendationsOptimized)
			protected.GET("/products/:id/details", handlers.GetProductDetails)
		}

		// Admin routes
		admin := api.Group("/admin")
		admin.Use(middleware.AuthMiddleware()) // In production, add admin role check
		{
			admin.GET("/users", handlers.GetAllUsers)
			admin.GET("/interactions", handlers.GetAllInteractions)
			admin.GET("/stats", handlers.GetInteractionStats)
			admin.POST("/products", handlers.CreateProduct)
			admin.PUT("/products/:id", handlers.UpdateProduct)
			admin.DELETE("/products/:id", handlers.DeleteProduct)
		}
	}

	log.Println("✅ Routes configured")
}
