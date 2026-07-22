package usecase

import (
	"context"
	"errors"
	"time"

	"server/internal/recruitment/models"
	"server/internal/recruitment/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type JobOfferUseCase interface {
	CreateJobOffer(ctx context.Context, userID primitive.ObjectID, offer *models.JobOffer) error
	GetJobOffer(ctx context.Context, jobID primitive.ObjectID) (*models.JobOffer, error)
	ListActiveJobOffers(ctx context.Context) ([]models.JobOffer, error)
	ListJobOffersByCompany(ctx context.Context, companyID primitive.ObjectID) ([]models.JobOffer, error)
	DeleteJobOffer(ctx context.Context, userID primitive.ObjectID, jobID primitive.ObjectID) error
}

type jobOfferUseCase struct {
	jobOfferRepo   repository.JobOfferRepository
	companyUseCase CompanyUseCase
}

func NewJobOfferUseCase(jobOfferRepo repository.JobOfferRepository, companyUseCase CompanyUseCase) JobOfferUseCase {
	return &jobOfferUseCase{
		jobOfferRepo:   jobOfferRepo,
		companyUseCase: companyUseCase,
	}
}

func (u *jobOfferUseCase) CreateJobOffer(ctx context.Context, userID primitive.ObjectID, offer *models.JobOffer) error {
	if offer.CompanyID == primitive.NilObjectID {
		return errors.New("id d'entreprise invalide")
	}
	if offer.Title == "" {
		return errors.New("le titre de l'offre est obligatoire")
	}

	// Validation du rôle / de la permission du métier:
	// Seul un utilisateur autorisé au sein de la Company peut poster l'offre d'emploi
	hasPermission, err := u.companyUseCase.CheckUserPermission(ctx, offer.CompanyID, userID, "CanPostPYW")
	if err != nil {
		return err
	}
	if !hasPermission {
		return errors.New("action non autorisée : permissions insuffisantes pour publier une offre")
	}

	// Validation des limites de l'espace de travail (Workspace limits)
	ws, err := u.companyUseCase.GetWorkspace(ctx, offer.CompanyID)
	if err != nil {
		return err
	}

	if ws != nil {
		if ws.PYWLimit > 0 && ws.PYWCount >= ws.PYWLimit {
			return errors.New("la limite d'offres d'emploi publiables pour cet espace de travail a été atteinte")
		}
		// Incrémenter le compteur d'offres (PYWCount)
		ws.PYWCount++
		err = u.companyUseCase.UpdateWorkspace(ctx, ws)
		if err != nil {
			return err
		}
	}

	offer.IsActive = true
	offer.PostedDate = time.Now().UTC()
	offer.UpdatedAt = time.Now().UTC()

	return u.jobOfferRepo.Create(ctx, offer)
}

func (u *jobOfferUseCase) GetJobOffer(ctx context.Context, jobID primitive.ObjectID) (*models.JobOffer, error) {
	return u.jobOfferRepo.GetByID(ctx, jobID)
}

func (u *jobOfferUseCase) ListActiveJobOffers(ctx context.Context) ([]models.JobOffer, error) {
	return u.jobOfferRepo.ListActive(ctx)
}

func (u *jobOfferUseCase) ListJobOffersByCompany(ctx context.Context, companyID primitive.ObjectID) ([]models.JobOffer, error) {
	return u.jobOfferRepo.ListByCompany(ctx, companyID)
}

func (u *jobOfferUseCase) DeleteJobOffer(ctx context.Context, userID primitive.ObjectID, jobID primitive.ObjectID) error {
	offer, err := u.jobOfferRepo.GetByID(ctx, jobID)
	if err != nil {
		return err
	}
	if offer == nil {
		return errors.New("offre non trouvée")
	}

	// Validation de la permission de suppression:
	// Seul un membre autorisé (ex: CanManagePYW) ou propriétaire de la company peut supprimer ou désactiver l'offre
	hasPermission, err := u.companyUseCase.CheckUserPermission(ctx, offer.CompanyID, userID, "CanManagePYW")
	if err != nil {
		return err
	}
	if !hasPermission {
		return errors.New("action non autorisée : permissions insuffisantes pour supprimer cette offre")
	}

	return u.jobOfferRepo.Delete(ctx, jobID)
}
