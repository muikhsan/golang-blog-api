package models

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type BlogPost struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Title     string             `bson:"title" json:"title"`
	Content   string             `bson:"content" json:"content"`
	Category  string             `bson:"category" json:"category"`
	Tags      []string           `bson:"tags" json:"tags"`
	CreatedAt time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time          `bson:"updatedAt" json:"updatedAt"`
}

type BlogPostModel struct {
	collection *mongo.Collection
}

func NewBlogPostModel(db *mongo.Database) *BlogPostModel {
	return &BlogPostModel{
		collection: db.Collection("posts"),
	}
}

func (m *BlogPostModel) Create(ctx context.Context, post *BlogPost) (*BlogPost, error) {
	post.ID = primitive.NewObjectID()
	post.CreatedAt = time.Now()
	post.UpdatedAt = time.Now()

	_, err := m.collection.InsertOne(ctx, post)
	if err != nil {
		return nil, err
	}

	return post, nil
}

func (m *BlogPostModel) FindByID(ctx context.Context, id string) (*BlogPost, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	var post BlogPost
	err = m.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&post)
	if err != nil {
		return nil, err
	}

	return &post, nil
}

func (m *BlogPostModel) FindAll(ctx context.Context, searchTerm string) ([]*BlogPost, error) {
	filter := bson.M{}

	if searchTerm != "" {
		filter = bson.M{
			"$or": []bson.M{
				{"title": bson.M{"$regex": searchTerm, "$options": "i"}},
				{"content": bson.M{"$regex": searchTerm, "$options": "i"}},
				{"category": bson.M{"$regex": searchTerm, "$options": "i"}},
			},
		}
	}

	cursor, err := m.collection.Find(ctx, filter, options.Find().SetSort(bson.M{"createdAt": -1}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var posts []*BlogPost
	for cursor.Next(ctx) {
		var post BlogPost
		if err := cursor.Decode(&post); err != nil {
			return nil, err
		}
		posts = append(posts, &post)
	}

	return posts, cursor.Err()
}

func (m *BlogPostModel) Update(ctx context.Context, id string, post *BlogPost) (*BlogPost, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	post.UpdatedAt = time.Now()
	update := bson.M{
		"$set": bson.M{
			"title":     post.Title,
			"content":   post.Content,
			"category":  post.Category,
			"tags":      post.Tags,
			"updatedAt": post.UpdatedAt,
		},
	}

	result := m.collection.FindOneAndUpdate(
		ctx,
		bson.M{"_id": objectID},
		update,
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	)

	var updatedPost BlogPost
	if err := result.Decode(&updatedPost); err != nil {
		return nil, err
	}

	return &updatedPost, nil
}

func (m *BlogPostModel) Delete(ctx context.Context, id string) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	result, err := m.collection.DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		return err
	}

	if result.DeletedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}
