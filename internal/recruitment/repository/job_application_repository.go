package repository

import (
	"context"
	"fmt"
	"time"

	"server/internal/recruitment/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type JobApplicationRepository interface {
	Create(ctx context.Context, application *models.JobApplication) error
	GetByID(ctx context.Context, id primitive.ObjectID) (*models.JobApplication, error)
	GetByUserAndJob(ctx context.Context, userID, jobID primitive.ObjectID) (*models.JobApplication, error)
	ListByUser(ctx context.Context, userID primitive.ObjectID) ([]models.JobApplication, error)
	ListByJob(ctx context.Context, jobID primitive.ObjectID) ([]models.JobApplication, error)
	Update(ctx context.Context, application *models.JobApplication) error
	MarkSeen(ctx context.Context, id primitive.ObjectID, seen bool) error
}

type jobApplicationRepository struct {
	db         *mongo.Database
	collection string
}

func NewJobApplicationRepository(db *mongo.Database, collection string) JobApplicationRepository {
	return &jobApplicationRepository{db: db, collection: collection}
}

func (r *jobApplicationRepository) Create(ctx context.Context, application *models.JobApplication) error {
	coll := r.db.Collection(r.collection)
	if application.ID == primitive.NilObjectID {
		application.ID = primitive.NewObjectID()
	}
	if application.CreatedAt.IsZero() {
		application.CreatedAt = time.Now().UTC()
	}
	if application.UpdatedAt.IsZero() {
		application.UpdatedAt = time.Now().UTC()
	}
	_, err := coll.InsertOne(ctx, application)
	return err
}

func (r *jobApplicationRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*models.JobApplication, error) {
	coll := r.db.Collection(r.collection)
	var application models.JobApplication
	err := coll.FindOne(ctx, bson.M{"_id": id}).Decode(&application)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &application, nil
}

func (r *jobApplicationRepository) GetByUserAndJob(ctx context.Context, userID, jobID primitive.ObjectID) (*models.JobApplication, error) {
	coll := r.db.Collection(r.collection)
	var application models.JobApplication
	err := coll.FindOne(ctx, bson.M{"user_id": userID, "job_id": jobID}).Decode(&application)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &application, nil
}

func (r *jobApplicationRepository) ListByUser(ctx context.Context, userID primitive.ObjectID) ([]models.JobApplication, error) {
	coll := r.db.Collection(r.collection)
	cursor, err := coll.Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var applications []models.JobApplication
	if err := cursor.All(ctx, &applications); err != nil {
		return nil, err
	}
	return applications, nil
}

func (r *jobApplicationRepository) ListByJob(ctx context.Context, jobID primitive.ObjectID) ([]models.JobApplication, error) {
	coll := r.db.Collection(r.collection)
	cursor, err := coll.Find(ctx, bson.M{"job_id": jobID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var applications []models.JobApplication
	if err := cursor.All(ctx, &applications); err != nil {
		return nil, err
	}
	return applications, nil
}

func (r *jobApplicationRepository) Update(ctx context.Context, application *models.JobApplication) error {
	coll := r.db.Collection(r.collection)
	application.UpdatedAt = time.Now().UTC()
	filter := bson.M{"_id": application.ID}
	update := bson.M{"$set": application}
	_, err := coll.UpdateOne(ctx, filter, update)
	return err
}

func (r *jobApplicationRepository) MarkSeen(ctx context.Context, id primitive.ObjectID, seen bool) error {
	coll := r.db.Collection(r.collection)
	result, err := coll.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": bson.M{"seen": seen, "updated_at": time.Now().UTC()}})
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return fmt.Errorf("candidature non trouvée")
	}
	return nil
}
