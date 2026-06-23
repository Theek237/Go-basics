package notes

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// repo - data acces layer
// talk to mongo

type Repo struct {
	coll *mongo.Collection
}

// alternative to class instantiation (New X())
func NewRepo(db *mongo.Database) *Repo {
	return &Repo{
		coll: db.Collection("notes"),
	}
}

// get the context from Handler layer (this context is the parent context of the request which is from gin)
func (r *Repo) Create(ctx context.Context, note Note) (Note, error) {

	// opCtx is a child context
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := r.coll.InsertOne(opCtx, note)
	if err != nil {
		return Note{}, fmt.Errorf("Insert Note Failed")
	}

	return note, nil

}

func (r *Repo) List(ctx context.Context) ([]Note, error) {
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	filter := bson.M{} //map - match all docs

	// Find() returns a cursor (pointer to the result set)
	cursor, err := r.coll.Find(opCtx, filter)
	if err != nil {
		return nil, fmt.Errorf("Find Failed %w", err)
	}
	defer cursor.Close(opCtx)

	var notes []Note

	if err := cursor.All(opCtx, &notes); err != nil {
		return nil, fmt.Errorf("Decode notes failed : %w", err)
	}

	return notes, nil
}

func (r *Repo) GetByID(ctx context.Context, id bson.ObjectID) (Note, error) {
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	filter := bson.M{
		"_id": id,
	}

	var note Note

	err := r.coll.FindOne(opCtx, filter, options.FindOne()).Decode(&note)

	if err != nil {
		return Note{}, fmt.Errorf("Find note by id failed: %w", err)
	}

	return note, nil

}

func (r *Repo) UpdateByID(ctx context.Context, id bson.ObjectID, req UpdateNoteRequest) (Note, error) {
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	filter := bson.M{
		"_id": id,
	}

	update := bson.M{
		"$set": bson.M{
			"title":      req.Title,
			"content":    req.Content,
			"pinned":     req.Pinned,
			"updated_at": time.Now().UTC(),
		},
	}

	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var updated Note
	err := r.coll.FindOneAndUpdate(opCtx, filter, update, opts).Decode(&updated)

	if err != nil {
		return Note{}, fmt.Errorf("Update Note Failed: %w", err)
	}

	return updated, nil
}

func (r *Repo) DeleteByID(ctx context.Context, id bson.ObjectID) (bool, error) {
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	filter := bson.M{
		"_id": id,
	}

	res, err := r.coll.DeleteOne(opCtx, filter)
	if err != nil {
		return false, fmt.Errorf("Failled to Delete: %w", err)
	}
	if res.DeletedCount == 0 {
		return false, nil
	}

	return true, nil

}
