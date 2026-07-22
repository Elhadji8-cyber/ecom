package usecase

import (
	"context"
	"errors"
	"time"

	"server/internal/recruitment/models"
	"server/internal/recruitment/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type JobApplicationUseCase interface {
	ApplyToJob(ctx context.Context, userID primitive.ObjectID, appInput *models.JobApplication) error
	ListApplicationsForJob(ctx context.Context, requesterID primitive.ObjectID, jobID primitive.ObjectID) ([]models.JobApplication, error)
	ListUserApplications(ctx context.Context, userID primitive.ObjectID) ([]models.JobApplication, error)
	UpdateApplicationStatus(ctx context.Context, recruiterID primitive.ObjectID, appID primitive.ObjectID, status models.ApplicationStatus, note string) error
	MarkApplicationSeen(ctx context.Context, recruiterID primitive.ObjectID, appID primitive.ObjectID, seen bool) error
}

type jobApplicationUseCase struct {
	jobAppRepo     repository.JobApplicationRepository
	jobOfferRepo   repository.JobOfferRepository
	companyUseCase CompanyUseCase
}

func NewJobApplicationUseCase(
	jobAppRepo repository.JobApplicationRepository,
	jobOfferRepo repository.JobOfferRepository,
	companyUseCase CompanyUseCase,
) JobApplicationUseCase {
	return &jobApplicationUseCase{
		jobAppRepo:     jobAppRepo,
		jobOfferRepo:   jobOfferRepo,
		companyUseCase: companyUseCase,
	}
}

func (u *jobApplicationUseCase) ApplyToJob(ctx context.Context, userID primitive.ObjectID, appInput *models.JobApplication) error {
	if appInput.JobID == primitive.NilObjectID {
		return errors.New("id d'offre d'emploi invalide")
	}

	// 1. Récupérer l'offre d'emploi
	offer, err := u.jobOfferRepo.GetByID(ctx, appInput.JobID)
	if err != nil {
		return err
	}
	if offer == nil {
		return errors.New("l'offre d'emploi spécifiée n'existe pas")
	}

	// 2. Vérifier si l'offre d'emploi est active et que la date limite n'est pas dépassée
	if !offer.IsActive {
		return errors.New("l'offre d'emploi n'est plus active")
	}
	if !offer.ApplicationDeadline.IsZero() && time.Now().UTC().After(offer.ApplicationDeadline) {
		return errors.New("la date limite de dépôt des candidatures est dépassée")
	}

	// 3. Vérifier si le candidat a déjà postulé (unicité de la candidature)
	existingApp, err := u.jobAppRepo.GetByUserAndJob(ctx, userID, appInput.JobID)
	if err != nil {
		return err
	}
	if existingApp != nil {
		return errors.New("vous avez déjà postulé à cette offre d'emploi")
	}

	// 4. Initialiser la candidature
	appInput.UserID = userID
	appInput.Status = models.StatusPending
	appInput.ApplicationDate = time.Now().UTC()
	appInput.CreatedAt = time.Now().UTC()
	appInput.UpdatedAt = time.Now().UTC()
	appInput.Seen = false

	// 5. Enregistrer la candidature
	err = u.jobAppRepo.Create(ctx, appInput)
	if err != nil {
		return err
	}

	// 6. Mettre à jour le compteur de candidatures de l'offre d'emploi (Coopération Métier entre UseCases/Repositories)
	offer.ApplicationCount++
	_ = u.jobOfferRepo.Update(ctx, offer) // l'erreur est optionnelle ou loggée dans un vrai système de prod

	return nil
}

func (u *jobApplicationUseCase) ListApplicationsForJob(ctx context.Context, requesterID primitive.ObjectID, jobID primitive.ObjectID) ([]models.JobApplication, error) {
	offer, err := u.jobOfferRepo.GetByID(ctx, jobID)
	if err != nil {
		return nil, err
	}
	if offer == nil {
		return nil, errors.New("l'offre d'emploi n'existe pas")
	}

	// Vérifier que l'utilisateur qui demande la liste a le droit de gérer l'entreprise associée
	hasPermission, err := u.companyUseCase.CheckUserPermission(ctx, offer.CompanyID, requesterID, "CanManagePYW")
	if err != nil {
		return nil, err
	}
	if !hasPermission {
		return nil, errors.New("action non autorisée : permissions de gestion insuffisantes pour cette entreprise")
	}

	return u.jobAppRepo.ListByJob(ctx, jobID)
}

func (u *jobApplicationUseCase) ListUserApplications(ctx context.Context, userID primitive.ObjectID) ([]models.JobApplication, error) {
	return u.jobAppRepo.ListByUser(ctx, userID)
}

func (u *jobApplicationUseCase) UpdateApplicationStatus(ctx context.Context, recruiterID primitive.ObjectID, appID primitive.ObjectID, status models.ApplicationStatus, note string) error {
	app, err := u.jobAppRepo.GetByID(ctx, appID)
	if err != nil {
		return err
	}
	if app == nil {
		return errors.New("candidature non trouvée")
	}

	offer, err := u.jobOfferRepo.GetByID(ctx, app.JobID)
	if err != nil {
		return err
	}
	if offer == nil {
		return errors.New("offre d'emploi associée introuvable")
	}

	// Vérifier les permissions du recruteur
	hasPermission, err := u.companyUseCase.CheckUserPermission(ctx, offer.CompanyID, recruiterID, "CanManagePYW")
	if err != nil {
		return err
	}
	if !hasPermission {
		return errors.New("action non autorisée : permissions de gestion insuffisantes")
	}

	app.Status = status
	app.RecruiterNote = note
	app.UpdatedAt = time.Now().UTC()

	return u.jobAppRepo.Update(ctx, app)
}

func (u *jobApplicationUseCase) MarkApplicationSeen(ctx context.Context, recruiterID primitive.ObjectID, appID primitive.ObjectID, seen bool) error {
	app, err := u.jobAppRepo.GetByID(ctx, appID)
	if err != nil {
		return err
	}
	if app == nil {
		return errors.New("candidature non trouvée")
	}

	offer, err := u.jobOfferRepo.GetByID(ctx, app.JobID)
	if err != nil {
		return err
	}
	if offer == nil {
		return errors.New("offre d'emploi associée introuvable")
	}

	// Vérifier les permissions
	hasPermission, err := u.companyUseCase.CheckUserPermission(ctx, offer.CompanyID, recruiterID, "CanManagePYW")
	if err != nil {
		return err
	}
	if !hasPermission {
		return errors.New("action non autorisée : permissions de gestion insuffisantes")
	}

	return u.jobAppRepo.MarkSeen(ctx, appID, seen)
}
