package todo

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type MongoRepository struct {
	collection *mongo.Collection
	timeout    time.Duration
}

func NewMongoRepository(db *mongo.Database) *MongoRepository {
	return &MongoRepository{
		collection: db.Collection("todos"),
		timeout:    10 * time.Second,
	}
}

func (r *MongoRepository) Create(todo *Todo) (*Todo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()

	createdAt := time.Now()
	todo.CreatedAt = createdAt
	todo.UpdatedAt = createdAt

	_, err := r.collection.InsertOne(ctx, todo)
	if err != nil {
		return nil, err
	}

	return todo, nil
}

func (r *MongoRepository) GetByID(id string) (*Todo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()

	var todo Todo
	err := r.collection.FindOne(ctx, bson.M{"id": id}).Decode(&todo)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("todo not found")
		}
		return nil, err
	}

	return &todo, nil
}

func (r *MongoRepository) GetAll() ([]*Todo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()

	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var todos []*Todo
	if err = cursor.All(ctx, &todos); err != nil {
		return nil, err
	}

	return todos, nil
}

func (r *MongoRepository) Update(todo *Todo) error {
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()

	todo.UpdatedAt = time.Now()

	result, err := r.collection.UpdateOne(
		ctx,
		bson.M{"id": todo.ID},
		bson.M{"$set": todo},
	)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("todo not found")
	}

	return nil
}

func (r *MongoRepository) Delete(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()

	result, err := r.collection.DeleteOne(ctx, bson.M{"id": id})
	if err != nil {
		return err
	}

	if result.DeletedCount == 0 {
		return errors.New("todo not found")
	}

	return nil
}
