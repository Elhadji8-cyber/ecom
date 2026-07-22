package usecase

import (
	"context"
	"errors"

	"server/internal/recruitment/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CompanyUseCase interface {
	CheckUserPermission(ctx context.Context, companyID primitive.ObjectID, userID primitive.ObjectID, permissionType string) (bool, error)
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
