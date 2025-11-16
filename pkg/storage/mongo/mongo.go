package mongo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"GoNews/pkg/storage"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Store struct {
	client     *mongo.Client
	collection *mongo.Collection
}

func New(mongoURI string) (*Store, error) {
	dbName := "gonews"
	collName := "posts"

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOpts := options.Client().ApplyURI(mongoURI)
	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		return nil, fmt.Errorf("mongo connect: %w", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		_ = client.Disconnect(ctx)
		return nil, fmt.Errorf("mongo ping: %w", err)
	}

	db := client.Database(dbName)
	return &Store{
		client:     client,
		collection: db.Collection(collName),
	}, nil
}

func (s *Store) Close(ctx context.Context) error {
	return s.client.Disconnect(ctx)
}

type mongoPost struct {
	ID         int    `bson:"id"`
	Title      string `bson:"title"`
	Content    string `bson:"content"`
	AuthorID   int    `bson:"author_id"`
	AuthorName string `bson:"author_name"`
	CreatedAt  int64  `bson:"created_at"`
}

func (s *Store) Posts() ([]storage.Post, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cur, err := s.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var res []storage.Post
	for cur.Next(ctx) {
		var mp mongoPost
		if err := cur.Decode(&mp); err != nil {
			return nil, err
		}
		res = append(res, storage.Post{
			ID:         mp.ID,
			Title:      mp.Title,
			Content:    mp.Content,
			AuthorID:   mp.AuthorID,
			AuthorName: mp.AuthorName,
			CreatedAt:  mp.CreatedAt,
		})
	}
	return res, nil
}

func (s *Store) AddPost(p storage.Post) error {
	if p.ID == 0 || p.Title == "" || p.Content == "" || p.AuthorID == 0 {
		return errors.New("id, title, content and author_id are required")
	}
	if p.CreatedAt == 0 {
		p.CreatedAt = time.Now().Unix()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	doc := mongoPost{
		ID:         p.ID,
		Title:      p.Title,
		Content:    p.Content,
		AuthorID:   p.AuthorID,
		AuthorName: p.AuthorName,
		CreatedAt:  p.CreatedAt,
	}

	_, err := s.collection.InsertOne(ctx, doc)
	return err
}

func (s *Store) UpdatePost(p storage.Post) error {
	if p.ID == 0 || p.Title == "" || p.Content == "" || p.AuthorID == 0 {
		return errors.New("id, title, content and author_id are required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{"id": p.ID}
	update := bson.M{"$set": bson.M{
		"title":       p.Title,
		"content":     p.Content,
		"author_id":   p.AuthorID,
		"author_name": p.AuthorName,
	}}

	res, err := s.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return errors.New("no document matched for update")
	}
	return nil
}

func (s *Store) DeletePost(p storage.Post) error {
	if p.ID == 0 {
		return errors.New("id is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := s.collection.DeleteOne(ctx, bson.M{"id": p.ID})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return errors.New("no document deleted")
	}
	return nil
}
