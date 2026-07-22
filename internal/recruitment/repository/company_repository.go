package repository

import (
	"context"
	"fmt"
	"time"

	"server/internal/recruitment/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type CompanyRepository interface {
	ListByUserID(ctx context.Context, userID primitive.ObjectID) ([]models.Company, error)
	Create(ctx context.Context, company *models.Company) error
	GetByID(ctx context.Context, id primitive.ObjectID) (*models.Company, error)
	Update(ctx context.Context, company *models.Company) error
	CreateCompany(ctx context.Context, company models.Company) (models.Company, error)
	GetCompanyByID(ctx context.Context, id string) (models.Company, error)
	GetCompanyByOwner(ctx context.Context, ownerID string) (models.Company, error)
	AddMember(ctx context.Context, companyID string, memberID string) error
	AddCompanyMember(ctx context.Context, companyID primitive.ObjectID, member *models.CompanyMember) error
	RemoveMember(ctx context.Context, companyID string, memberID string) error
	ListCompanyMember(ctx context.Context, companyID string) ([]models.User, error)
	GetWorkspace(ctx context.Context, companyID primitive.ObjectID) (*models.CompanyWorkspace, error)
	UpdateWorkspace(ctx context.Context, ws *models.CompanyWorkspace) error
}

type companyRepository struct {
	db         *mongo.Database
	collection string
}

func NewCompanyRepository(db *mongo.Database, collection string) CompanyRepository {
	return &companyRepository{
		db:         db,
		collection: collection,
	}
}

func (cmpr *companyRepository) ListByUserID(ctx context.Context, userID primitive.ObjectID) ([]models.Company, error) {
	coll := cmpr.db.Collection(cmpr.collection)
	filter := bson.M{
		"$or": []bson.M{
			{"owner_id": userID},
			{
				"members": bson.M{
					"$elemMatch": bson.M{
						"user_id":   userID,
						"is_active": true,
					},
				},
			},
		},
		"is_deleted": bson.M{"$ne": true},
	}

	cursor, err := coll.Find(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list companies by user: %w", err)
	}
	defer cursor.Close(ctx)

	var companies []models.Company
	if err := cursor.All(ctx, &companies); err != nil {
		return nil, fmt.Errorf("decode companies by user: %w", err)
	}

	return companies, nil
}

func (cmpr *companyRepository) Create(ctx context.Context, company *models.Company) error {
	coll := cmpr.db.Collection(cmpr.collection)

	if company.ID == primitive.NilObjectID {
		company.ID = primitive.NewObjectID()
	}

	result, err := coll.InsertOne(ctx, company)
	if err != nil {
		return err
	}

	id, ok := result.InsertedID.(primitive.ObjectID)
	if !ok {
		return fmt.Errorf("impossible de récupérer l'ID généré")
	}
	company.ID = id
	return nil
}

func (cmpr *companyRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*models.Company, error) {
	coll := cmpr.db.Collection(cmpr.collection)
	filter := bson.M{
		"_id":        id,
		"is_deleted": bson.M{"$ne": true},
	}
	var company models.Company
	err := coll.FindOne(ctx, filter).Decode(&company)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &company, nil
}

func (cmpr *companyRepository) Update(ctx context.Context, company *models.Company) error {
	coll := cmpr.db.Collection(cmpr.collection)
	filter := bson.M{"_id": company.ID}
	update := bson.M{"$set": company}
	_, err := coll.UpdateOne(ctx, filter, update)
	return err
}

func (cmpr *companyRepository) CreateCompany(ctx context.Context, company models.Company) (models.Company, error) {
	coll := cmpr.db.Collection(cmpr.collection)
	company.ID = primitive.NewObjectID()
	now := time.Now().UTC()
	company.CreatedAt = now
	company.UpdatedAt = now
	company.IsDeleted = false
	result, err := coll.InsertOne(ctx, company)
	if err != nil {
		return models.Company{}, fmt.Errorf("impossible de créer l'entreprise: %w", err)
	}
	id, ok := result.InsertedID.(primitive.ObjectID)
	if !ok {
		return models.Company{}, fmt.Errorf("impossible de récupérer l'ID de l'entreprise")
	}
	company.ID = id
	return company, nil
}

func (cmpr *companyRepository) GetCompanyByID(ctx context.Context, id string) (models.Company, error) {
	coll := cmpr.db.Collection(cmpr.collection)
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return models.Company{}, fmt.Errorf("ID est invalide %w", err)
	}
	filter := bson.M{
		"_id":        objID,
		"is_deleted": bson.M{"$ne": true},
	}
	var company models.Company
	err = coll.FindOne(ctx, filter).Decode(&company)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return models.Company{}, fmt.Errorf("entreprise non trouvée (id: %s)", id)
		}
		return models.Company{}, fmt.Errorf("erreur lors de la récupération de l'entreprise (id: %s): %w", id, err)
	}
	return company, nil
}

func (cmpr *companyRepository) GetCompanyByOwner(ctx context.Context, ownerID string) (models.Company, error) {
	coll := cmpr.db.Collection(cmpr.collection)
	objID, err := primitive.ObjectIDFromHex(ownerID)
	if err != nil {
		return models.Company{}, fmt.Errorf("ID est invalide %w", err)
	}
	filter := bson.M{
		"owner_id":   objID,
		"is_deleted": bson.M{"$ne": true},
	}
	var company models.Company
	err = coll.FindOne(ctx, filter).Decode(&company)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return models.Company{}, fmt.Errorf("entreprise non trouvée (owner_id: %s)", ownerID)
		}
		return models.Company{}, fmt.Errorf("erreur lors de la récupération de l'entreprise (owner_id: %s): %w", ownerID, err)
	}
	return company, nil
}

func (cmpr *companyRepository) AddMember(ctx context.Context, companyID string, memberID string) error {
	objID, err := primitive.ObjectIDFromHex(companyID)
	if err != nil {
		return fmt.Errorf("ID est invalide %w", err)
	}
	memberObjID, err := primitive.ObjectIDFromHex(memberID)
	if err != nil {
		return fmt.Errorf("ID est invalide %w", err)
	}

	member := models.CompanyMember{
		UserID:    memberObjID,
		CompanyID: objID,
		IsActive:  true,
		AddedAt:   time.Now().UTC(),
	}

	return cmpr.AddCompanyMember(ctx, objID, &member)
}

func (cmpr *companyRepository) AddCompanyMember(ctx context.Context, companyID primitive.ObjectID, member *models.CompanyMember) error {
	coll := cmpr.db.Collection(cmpr.collection)
	filter := bson.M{
		"_id":        companyID,
		"is_deleted": bson.M{"$ne": true},
	}
	update := bson.M{
		"$push": bson.M{
			"members": member,
		},
	}
	result, err := coll.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("erreur lors de l'ajout du membre (company_id: %s): %w", companyID.Hex(), err)
	}
	if result.MatchedCount == 0 {
		return fmt.Errorf("entreprise non trouvée (company_id: %s)", companyID.Hex())
	}
	return nil
}

func (cmpr *companyRepository) RemoveMember(ctx context.Context, companyID string, memberID string) error {
	coll := cmpr.db.Collection(cmpr.collection)
	objID, err := primitive.ObjectIDFromHex(companyID)
	if err != nil {
		return fmt.Errorf("ID est invalide %w", err)
	}
	memberObjID, err := primitive.ObjectIDFromHex(memberID)
	if err != nil {
		return fmt.Errorf("ID est invalide %w", err)
	}
	filter := bson.M{
		"_id":        objID,
		"is_deleted": bson.M{"$ne": true},
	}
	update := bson.M{
		"$pull": bson.M{
			"members": bson.M{"user_id": memberObjID},
		},
	}
	result, err := coll.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("erreur lors de la suppression du membre (company_id: %s): %w", companyID, err)
	}
	if result.MatchedCount == 0 {
		return fmt.Errorf("entreprise non trouvée (company_id: %s)", companyID)
	}
	return nil
}

func (cmpr *companyRepository) ListCompanyMember(ctx context.Context, companyID string) ([]models.User, error) {
	coll := cmpr.db.Collection(cmpr.collection)
	objID, err := primitive.ObjectIDFromHex(companyID)
	if err != nil {
		return nil, fmt.Errorf("ID est invalide %w", err)
	}

	var company models.Company
	err = coll.FindOne(ctx, bson.M{
		"_id":        objID,
		"is_deleted": bson.M{"$ne": true},
	}).Decode(&company)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("entreprise non trouvée (company_id: %s)", companyID)
		}
		return nil, fmt.Errorf("erreur lors de la récupération de l'entreprise (company_id: %s): %w", companyID, err)
	}

	memberIDs := make([]primitive.ObjectID, len(company.Members))
	for i, member := range company.Members {
		memberIDs[i] = member.UserID
	}

	userColl := cmpr.db.Collection("users")
	var users []models.User
	cursor, err := userColl.Find(ctx, bson.M{
		"_id":        bson.M{"$in": memberIDs},
		"is_deleted": bson.M{"$ne": true},
	})
	if err != nil {
		return nil, fmt.Errorf("erreur lors de la récupération des membres (company_id: %s): %w", companyID, err)
	}
	defer cursor.Close(ctx)

	if err := cursor.All(ctx, &users); err != nil {
		return nil, fmt.Errorf("erreur lors du décodage des membres (company_id: %s): %w", companyID, err)
	}
	return users, nil
}

func (cmpr *companyRepository) GetWorkspace(ctx context.Context, companyID primitive.ObjectID) (*models.CompanyWorkspace, error) {
	coll := cmpr.db.Collection("company_workspaces")
	var ws models.CompanyWorkspace
	err := coll.FindOne(ctx, bson.M{"company_id": companyID}).Decode(&ws)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &ws, nil
}

func (cmpr *companyRepository) UpdateWorkspace(ctx context.Context, ws *models.CompanyWorkspace) error {
	coll := cmpr.db.Collection("company_workspaces")
	filter := bson.M{"company_id": ws.CompanyID}
	update := bson.M{"$set": ws}
	_, err := coll.UpdateOne(ctx, filter, update, options.Update().SetUpsert(true))
	return err
}
