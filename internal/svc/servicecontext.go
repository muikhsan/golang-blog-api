package svc

import (
	"context"
	"log"

	"golang-blog-api/internal/config"
	"golang-blog-api/internal/models"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ServiceContext struct {
	Config        config.Config
	BlogPostModel *models.BlogPostModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	// Connect to MongoDB
	client, err := mongo.Connect(context.TODO(), options.Client().ApplyURI(c.Mongo.Url))
	if err != nil {
		log.Fatal(err)
	}

	// Test the connection
	err = client.Ping(context.TODO(), nil)
	if err != nil {
		log.Fatal(err)
	}

	db := client.Database(c.Mongo.DB)
	blogPostModel := models.NewBlogPostModel(db)

	return &ServiceContext{
		Config:        c,
		BlogPostModel: blogPostModel,
	}
}
