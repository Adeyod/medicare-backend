package clinicagents

import (
	"github.com/Adeyod/medicare-backend/internal/modules/clinic-agents/repository"
	clinics "github.com/Adeyod/medicare-backend/internal/modules/clinics"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ClinicAgentsModule struct {
	Repository *repository.ClinicAgentRepository
	Service    *ClinicAgentsService
	Controller *ClinicAgentsController
}

func NewModule(
	database *mongo.Database,
	clinicsService *clinics.ClinicsService,
) *ClinicAgentsModule {
	agentRepository := repository.NewClinicAgentRepository(database)

	agentService := NewClinicAgentsService(
		agentRepository,
		clinicsService,
	)

	agentController := NewClinicAgentsController(agentService)

	return &ClinicAgentsModule{
		Repository: agentRepository,
		Service:    agentService,
		Controller: agentController,
	}
}
