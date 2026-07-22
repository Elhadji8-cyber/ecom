package usecase

import (
	"context"
	"errors"

	"server/internal/recruitment/models"
	"server/internal/recruitment/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CompanyUseCase interface {
	CheckUserPermission(ctx context.Context, companyID primitive.ObjectID, userID primitive.ObjectID, permissionType string) (bool, error)
	AddCompanyMember(ctx context.Context, requesterID primitive.ObjectID, companyID primitive.ObjectID, newMember *models.CompanyMember) error
	CheckStorageLimit(ctx context.Context, companyID primitive.ObjectID, uploadSize int64) (bool, error)
	GetWorkspace(ctx context.Context, companyID primitive.ObjectID) (*models.CompanyWorkspace, error)
	UpdateWorkspace(ctx context.Context, ws *models.CompanyWorkspace) error
}

type companyUseCase struct {
	companyRepo repository.CompanyRepository
}

func NewCompanyUseCase(companyRepo repository.CompanyRepository) CompanyUseCase {
	return &companyUseCase{companyRepo: companyRepo}
}

func (u *companyUseCase) CheckUserPermission(ctx context.Context, companyID primitive.ObjectID, userID primitive.ObjectID, permissionType string) (bool, error) {
	company, err := u.companyRepo.GetByID(ctx, companyID)
	if err != nil {
		return false, err
	}
	if company == nil || company.IsDeleted {
		return false, errors.New("entreprise non trouvée ou supprimée")
	}

	// Le propriétaire a toutes les permissions
	if company.OwnerID == userID {
		return true, nil
	}

	// Rechercher parmi les membres de l'entreprise
	for _, member := range company.Members {
		if member.UserID == userID && member.IsActive {
			switch permissionType {
			case "CanUpload":
				return member.CanUpload, nil
			case "CanPostPYW":
				return member.CanPostPYW, nil
			case "CanManageProjects":
				return member.CanManageProjects, nil
			case "CanManageMembers":
				return member.CanManageMembers, nil
			case "CanInviteMembers":
				return member.CanInviteMembers, nil
			case "CanManagePYW":
				return member.CanManagePYW, nil
			default:
				return false, nil
			}
		}
	}

	return false, nil
}

func (u *companyUseCase) AddCompanyMember(ctx context.Context, requesterID primitive.ObjectID, companyID primitive.ObjectID, newMember *models.CompanyMember) error {
	// 1. Vérifier si le demandeur a le droit d'inviter/gérer les membres
	hasPermission, err := u.CheckUserPermission(ctx, companyID, requesterID, "CanInviteMembers")
	if err != nil {
		return err
	}
	if !hasPermission {
		return errors.New("action non autorisée : permissions insuffisantes pour inviter des membres")
	}

	// 2. Récupérer l'espace de travail (workspace)
	ws, err := u.companyRepo.GetWorkspace(ctx, companyID)
	if err != nil {
		return err
	}

	// S'il existe un espace de travail, on applique les limites de membres
	if ws != nil {
		if ws.MemberLimit > 0 && ws.MemberCount >= ws.MemberLimit {
			return errors.New("la limite de membres autorisés pour cet espace de travail a été atteinte")
		}
		// Incrémenter le compteur du workspace
		ws.MemberCount++
		err = u.companyRepo.UpdateWorkspace(ctx, ws)
		if err != nil {
			return err
		}
	}

	// 3. Ajouter effectivement le membre
	newMember.CompanyID = companyID
	newMember.IsActive = true
	return u.companyRepo.AddCompanyMember(ctx, companyID, newMember)
}

func (u *companyUseCase) CheckStorageLimit(ctx context.Context, companyID primitive.ObjectID, uploadSize int64) (bool, error) {
	ws, err := u.companyRepo.GetWorkspace(ctx, companyID)
	if err != nil {
		return false, err
	}
	if ws == nil {
		// Pas de workspace = pas de restriction configurée
		return true, nil
	}

	if ws.StorageLimit > 0 && (ws.StorageUsed+uploadSize) > ws.StorageLimit {
		return false, nil
	}

	// Mettre à jour la taille de stockage utilisée (simulée ou réelle)
	ws.StorageUsed += uploadSize
	err = u.companyRepo.UpdateWorkspace(ctx, ws)
	if err != nil {
		return false, err
	}

	return true, nil
}

func (u *companyUseCase) GetWorkspace(ctx context.Context, companyID primitive.ObjectID) (*models.CompanyWorkspace, error) {
	return u.companyRepo.GetWorkspace(ctx, companyID)
}

func (u *companyUseCase) UpdateWorkspace(ctx context.Context, ws *models.CompanyWorkspace) error {
	return u.companyRepo.UpdateWorkspace(ctx, ws)
}
