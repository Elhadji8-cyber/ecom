package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"server/internal/recruitment/models"
	"server/internal/recruitment/usecase"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// --- MOCK COMPANY REPOSITORY ---
type mockCompanyRepository struct {
	companies  map[primitive.ObjectID]*models.Company
	workspaces map[primitive.ObjectID]*models.CompanyWorkspace
}

func (m *mockCompanyRepository) ListByUserID(ctx context.Context, userID primitive.ObjectID) ([]models.Company, error) {
	return nil, nil
}
func (m *mockCompanyRepository) Create(ctx context.Context, company *models.Company) error {
	m.companies[company.ID] = company
	return nil
}
func (m *mockCompanyRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*models.Company, error) {
	comp, ok := m.companies[id]
	if !ok {
		return nil, nil
	}
	return comp, nil
}
func (m *mockCompanyRepository) Update(ctx context.Context, company *models.Company) error {
	m.companies[company.ID] = company
	return nil
}
func (m *mockCompanyRepository) CreateCompany(ctx context.Context, company models.Company) (models.Company, error) {
	return company, nil
}
func (m *mockCompanyRepository) GetCompanyByID(ctx context.Context, id string) (models.Company, error) {
	return models.Company{}, nil
}
func (m *mockCompanyRepository) GetCompanyByOwner(ctx context.Context, ownerID string) (models.Company, error) {
	return models.Company{}, nil
}
func (m *mockCompanyRepository) AddMember(ctx context.Context, companyID string, memberID string) error {
	return nil
}
func (m *mockCompanyRepository) AddCompanyMember(ctx context.Context, companyID primitive.ObjectID, member *models.CompanyMember) error {
	comp, ok := m.companies[companyID]
	if !ok {
		return errors.New("not found")
	}
	comp.Members = append(comp.Members, *member)
	return nil
}
func (m *mockCompanyRepository) RemoveMember(ctx context.Context, companyID string, memberID string) error {
	return nil
}
func (m *mockCompanyRepository) ListCompanyMember(ctx context.Context, companyID string) ([]models.User, error) {
	return nil, nil
}
func (m *mockCompanyRepository) GetWorkspace(ctx context.Context, companyID primitive.ObjectID) (*models.CompanyWorkspace, error) {
	ws, ok := m.workspaces[companyID]
	if !ok {
		return nil, nil
	}
	return ws, nil
}
func (m *mockCompanyRepository) UpdateWorkspace(ctx context.Context, ws *models.CompanyWorkspace) error {
	m.workspaces[ws.CompanyID] = ws
	return nil
}

// --- MOCK JOB OFFER REPOSITORY ---
type mockJobOfferRepository struct {
	offers map[primitive.ObjectID]*models.JobOffer
}

func (m *mockJobOfferRepository) Create(ctx context.Context, offer *models.JobOffer) error {
	if offer.ID == primitive.NilObjectID {
		offer.ID = primitive.NewObjectID()
	}
	m.offers[offer.ID] = offer
	return nil
}
func (m *mockJobOfferRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*models.JobOffer, error) {
	offer, ok := m.offers[id]
	if !ok {
		return nil, nil
	}
	return offer, nil
}
func (m *mockJobOfferRepository) ListActive(ctx context.Context) ([]models.JobOffer, error) {
	return nil, nil
}
func (m *mockJobOfferRepository) ListByCompany(ctx context.Context, companyID primitive.ObjectID) ([]models.JobOffer, error) {
	return nil, nil
}
func (m *mockJobOfferRepository) Update(ctx context.Context, offer *models.JobOffer) error {
	m.offers[offer.ID] = offer
	return nil
}
func (m *mockJobOfferRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	if offer, ok := m.offers[id]; ok {
		offer.IsActive = false
		return nil
	}
	return errors.New("not found")
}

// --- MOCK JOB APPLICATION REPOSITORY ---
type mockJobApplicationRepository struct {
	applications map[primitive.ObjectID]*models.JobApplication
}

func (m *mockJobApplicationRepository) Create(ctx context.Context, application *models.JobApplication) error {
	if application.ID == primitive.NilObjectID {
		application.ID = primitive.NewObjectID()
	}
	m.applications[application.ID] = application
	return nil
}
func (m *mockJobApplicationRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*models.JobApplication, error) {
	app, ok := m.applications[id]
	if !ok {
		return nil, nil
	}
	return app, nil
}
func (m *mockJobApplicationRepository) GetByUserAndJob(ctx context.Context, userID, jobID primitive.ObjectID) (*models.JobApplication, error) {
	for _, app := range m.applications {
		if app.UserID == userID && app.JobID == jobID {
			return app, nil
		}
	}
	return nil, nil
}
func (m *mockJobApplicationRepository) ListByUser(ctx context.Context, userID primitive.ObjectID) ([]models.JobApplication, error) {
	var list []models.JobApplication
	for _, app := range m.applications {
		if app.UserID == userID {
			list = append(list, *app)
		}
	}
	return list, nil
}
func (m *mockJobApplicationRepository) ListByJob(ctx context.Context, jobID primitive.ObjectID) ([]models.JobApplication, error) {
	var list []models.JobApplication
	for _, app := range m.applications {
		if app.JobID == jobID {
			list = append(list, *app)
		}
	}
	return list, nil
}
func (m *mockJobApplicationRepository) Update(ctx context.Context, application *models.JobApplication) error {
	m.applications[application.ID] = application
	return nil
}
func (m *mockJobApplicationRepository) MarkSeen(ctx context.Context, id primitive.ObjectID, seen bool) error {
	if app, ok := m.applications[id]; ok {
		app.Seen = seen
		return nil
	}
	return errors.New("not found")
}

func TestRecruitmentSystem(t *testing.T) {
	ctx := context.Background()

	// Initialisation des données
	companyID := primitive.NewObjectID()
	ownerID := primitive.NewObjectID()
	memberID := primitive.NewObjectID()
	unauthorizedUserID := primitive.NewObjectID()

	compRepo := &mockCompanyRepository{
		companies:  make(map[primitive.ObjectID]*models.Company),
		workspaces: make(map[primitive.ObjectID]*models.CompanyWorkspace),
	}
	jobRepo := &mockJobOfferRepository{
		offers: make(map[primitive.ObjectID]*models.JobOffer),
	}
	appRepo := &mockJobApplicationRepository{
		applications: make(map[primitive.ObjectID]*models.JobApplication),
	}

	// 1. Création d'une entreprise avec propriétaire et membres autorisés
	company := &models.Company{
		ID:          companyID,
		CompanyName: "BTP France",
		OwnerID:     ownerID,
		Members: []models.CompanyMember{
			{
				UserID:            memberID,
				CompanyID:         companyID,
				IsActive:          true,
				CanPostPYW:        true, // Permission de publier
				CanManagePYW:      true, // Permission de gérer
				CanInviteMembers:  true, // Permission d'inviter des membres
			},
			{
				UserID:     unauthorizedUserID,
				CompanyID:  companyID,
				IsActive:   true,
				CanPostPYW: false, // Pas de permission de publier
			},
		},
		IsDeleted: false,
	}
	_ = compRepo.Create(ctx, company)

	companyUC := usecase.NewCompanyUseCase(compRepo)
	jobOfferUC := usecase.NewJobOfferUseCase(jobRepo, companyUC)
	jobAppUC := usecase.NewJobApplicationUseCase(appRepo, jobRepo, companyUC)

	// Test 1 : Un utilisateur non autorisé essaie de poster une offre d'emploi
	badOffer := &models.JobOffer{
		CompanyID:           companyID,
		Title:               "Chef de Chantier",
		Description:         "Super poste de chef de chantier",
		ApplicationDeadline: time.Now().Add(24 * time.Hour),
	}
	err := jobOfferUC.CreateJobOffer(ctx, unauthorizedUserID, badOffer)
	if err == nil {
		t.Fatal("Un membre non autorisé ne devrait pas pouvoir publier une offre")
	}

	// Test 2 : Un membre autorisé (ou le propriétaire) publie une offre avec succès
	goodOffer := &models.JobOffer{
		ID:                  primitive.NewObjectID(),
		CompanyID:           companyID,
		Title:               "Ingénieur structures BTP",
		Description:         "Conception de bâtiments de haute envergure",
		ApplicationDeadline: time.Now().UTC().Add(24 * time.Hour),
	}
	err = jobOfferUC.CreateJobOffer(ctx, memberID, goodOffer)
	if err != nil {
		t.Fatalf("Le membre autorisé aurait dû pouvoir publier l'offre: %v", err)
	}

	// Test 3 : Un candidat postule à cette offre
	candidateID := primitive.NewObjectID()
	application := &models.JobApplication{
		JobID:          goodOffer.ID,
		ResumeURL:      "https://storage.com/cv.pdf",
		CoverLetterURL: "https://storage.com/lettre.pdf",
	}

	err = jobAppUC.ApplyToJob(ctx, candidateID, application)
	if err != nil {
		t.Fatalf("Le candidat aurait dû pouvoir postuler à l'offre active: %v", err)
	}

	// Vérification de la coopération des use cases : le compteur de candidatures de l'offre d'emploi a-t-il augmenté ?
	updatedOffer, _ := jobRepo.GetByID(ctx, goodOffer.ID)
	if updatedOffer.ApplicationCount != 1 {
		t.Fatalf("Le compteur de candidatures devrait être à 1, valeur trouvée : %d", updatedOffer.ApplicationCount)
	}

	// Test 4 : Le même candidat essaie de postuler à nouveau (Unicité)
	err = jobAppUC.ApplyToJob(ctx, candidateID, application)
	if err == nil {
		t.Fatal("Le candidat ne devrait pas pouvoir postuler deux fois à la même offre")
	}

	// Test 5 : Postuler après la date limite
	lateOffer := &models.JobOffer{
		ID:                  primitive.NewObjectID(),
		CompanyID:           companyID,
		Title:               "Maçon Qualifié",
		Description:         "Maçonnerie générale",
		ApplicationDeadline: time.Now().UTC().Add(-1 * time.Hour), // Date passée
	}
	_ = jobRepo.Create(ctx, lateOffer)

	lateApp := &models.JobApplication{
		JobID:     lateOffer.ID,
		ResumeURL: "https://storage.com/cv_macon.pdf",
	}
	err = jobAppUC.ApplyToJob(ctx, candidateID, lateApp)
	if err == nil {
		t.Fatal("Le candidat ne devrait pas pouvoir postuler si la date limite est dépassée")
	}

	// Test 6 : Recruteur membre gère la candidature (Consulter et changer statut)
	applicationsList, err := jobAppUC.ListApplicationsForJob(ctx, memberID, goodOffer.ID)
	if err != nil {
		t.Fatalf("Le recruteur devrait pouvoir lister les candidatures: %v", err)
	}
	if len(applicationsList) != 1 {
		t.Fatalf("La liste devrait contenir 1 candidature, trouvée: %d", len(applicationsList))
	}

	// Changer le statut en accepté
	targetAppID := applicationsList[0].ID
	err = jobAppUC.UpdateApplicationStatus(ctx, ownerID, targetAppID, models.StatusAccepted, "Excellent profil, entretien concluant !")
	if err != nil {
		t.Fatalf("Le propriétaire de l'entreprise devrait pouvoir accepter le candidat: %v", err)
	}

	updatedApp, _ := appRepo.GetByID(ctx, targetAppID)
	if updatedApp.Status != models.StatusAccepted {
		t.Fatalf("Le statut de la candidature devrait être 'Accepted', trouvé : %s", updatedApp.Status)
	}
	if updatedApp.RecruiterNote != "Excellent profil, entretien concluant !" {
		t.Fatalf("La note du recruteur n'a pas été mise à jour correctement")
	}
}

func TestWorkspaceLimits(t *testing.T) {
	ctx := context.Background()

	companyID := primitive.NewObjectID()
	ownerID := primitive.NewObjectID()

	compRepo := &mockCompanyRepository{
		companies:  make(map[primitive.ObjectID]*models.Company),
		workspaces: make(map[primitive.ObjectID]*models.CompanyWorkspace),
	}
	jobRepo := &mockJobOfferRepository{
		offers: make(map[primitive.ObjectID]*models.JobOffer),
	}

	company := &models.Company{
		ID:          companyID,
		CompanyName: "Limit Test Corp",
		OwnerID:     ownerID,
		Members:     []models.CompanyMember{},
		IsDeleted:   false,
	}
	_ = compRepo.Create(ctx, company)

	// Workspace avec des limites très strictes
	ws := &models.CompanyWorkspace{
		CompanyID:    companyID,
		MemberLimit:  2,
		MemberCount:  1, // 1/2 membres actuellement
		PYWLimit:     1,
		PYWCount:     0, // 0/1 offres d'emploi publiées
		StorageLimit: 1000, // 1000 octets max
		StorageUsed:  500,  // 500 octets utilisés
	}
	_ = compRepo.UpdateWorkspace(ctx, ws)

	companyUC := usecase.NewCompanyUseCase(compRepo)
	jobOfferUC := usecase.NewJobOfferUseCase(jobRepo, companyUC)

	// 1. Test d'ajout de membre dans la limite (devrait passer)
	newMember1 := &models.CompanyMember{
		UserID: primitive.NewObjectID(),
	}
	err := companyUC.AddCompanyMember(ctx, ownerID, companyID, newMember1)
	if err != nil {
		t.Fatalf("L'ajout du premier membre aurait dû réussir dans les limites : %v", err)
	}

	// 2. Test d'ajout de membre au-delà de la limite (devrait échouer)
	newMember2 := &models.CompanyMember{
		UserID: primitive.NewObjectID(),
	}
	err = companyUC.AddCompanyMember(ctx, ownerID, companyID, newMember2)
	if err == nil {
		t.Fatal("L'ajout d'un membre au-delà de la limite aurait dû échouer")
	}

	// 3. Test de publication d'offre d'emploi dans la limite (devrait passer)
	offer1 := &models.JobOffer{
		ID:        primitive.NewObjectID(),
		CompanyID: companyID,
		Title:     "Offre 1",
	}
	err = jobOfferUC.CreateJobOffer(ctx, ownerID, offer1)
	if err != nil {
		t.Fatalf("La publication de la première offre aurait dû réussir : %v", err)
	}

	// 4. Test de publication d'offre d'emploi au-delà de la limite (devrait échouer)
	offer2 := &models.JobOffer{
		ID:        primitive.NewObjectID(),
		CompanyID: companyID,
		Title:     "Offre 2",
	}
	err = jobOfferUC.CreateJobOffer(ctx, ownerID, offer2)
	if err == nil {
		t.Fatal("La publication d'une offre au-delà de la limite aurait dû échouer")
	}

	// 5. Test de limite de stockage
	// 500 used + 400 upload = 900 <= 1000 (Succeeds)
	allowed, err := companyUC.CheckStorageLimit(ctx, companyID, 400)
	if err != nil || !allowed {
		t.Fatalf("Le stockage à 900 octets aurait dû être accepté")
	}

	// 900 used + 200 upload = 1100 > 1000 (Fails)
	allowed, err = companyUC.CheckStorageLimit(ctx, companyID, 200)
	if err != nil || allowed {
		t.Fatal("Le stockage à 1100 octets aurait dû être refusé")
	}
}
