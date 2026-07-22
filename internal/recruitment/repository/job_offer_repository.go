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

type JobOfferRepository interface {
	Create(ctx context.Context, offer *models.JobOffer) error
	GetByID(ctx context.Context, id primitive.ObjectID) (*models.JobOffer, error)
	ListActive(ctx context.Context) ([]models.JobOffer, error)
	ListByCompany(ctx context.Context, companyID primitive.ObjectID) ([]models.JobOffer, error)
	Update(ctx context.Context, offer *models.JobOffer) error
	Delete(ctx context.Context, id primitive.ObjectID) error
}

type jobOfferRepository struct {
	db         *mongo.Database
	collection string
}

func NewJobOfferRepository(db *mongo.Database, collection string) JobOfferRepository {
	return &jobOfferRepository{db: db, collection: collection}
}

func (r *jobOfferRepository) Create(ctx context.Context, offer *models.JobOffer) error {
	coll := r.db.Collection(r.collection)
	if offer.ID == primitive.NilObjectID {
		offer.ID = primitive.NewObjectID()
	}
	if offer.PostedDate.IsZero() {
		offer.PostedDate = time.Now().UTC()
	}
	if offer.UpdatedAt.IsZero() {
		offer.UpdatedAt = time.Now().UTC()
	}
	if offer.ApplicationDeadline.IsZero() {
		offer.ApplicationDeadline = offer.PostedDate.AddDate(0, 1, 0)
	}
	_, err := coll.InsertOne(ctx, offer)
	return err
}

func (r *jobOfferRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*models.JobOffer, error) {
	coll := r.db.Collection(r.collection)
	var offer models.JobOffer
	err := coll.FindOne(ctx, bson.M{"_id": id}).Decode(&offer)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &offer, nil
}

func (r *jobOfferRepository) ListActive(ctx context.Context) ([]models.JobOffer, error) {
	coll := r.db.Collection(r.collection)
	filter := bson.M{"is_active": true}
	cursor, err := coll.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var offers []models.JobOffer
	if err := cursor.All(ctx, &offers); err != nil {
		return nil, err
	}
	return offers, nil
}

func (r *jobOfferRepository) ListByCompany(ctx context.Context, companyID primitive.ObjectID) ([]models.JobOffer, error) {
	coll := r.db.Collection(r.collection)
	filter := bson.M{"company_id": companyID}
	cursor, err := coll.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var offers []models.JobOffer
	if err := cursor.All(ctx, &offers); err != nil {
		return nil, err
	}
	return offers, nil
}

func (r *jobOfferRepository) Update(ctx context.Context, offer *models.JobOffer) error {
	coll := r.db.Collection(r.collection)
	offer.UpdatedAt = time.Now().UTC()
	filter := bson.M{"_id": offer.ID}
	update := bson.M{"$set": offer}
	_, err := coll.UpdateOne(ctx, filter, update)
	return err
}

func (r *jobOfferRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	coll := r.db.Collection(r.collection)
	result, err := coll.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": bson.M{"is_active": false, "updated_at": time.Now().UTC()}})
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return fmt.Errorf("offre non trouvée")
	}
	return nil
}
