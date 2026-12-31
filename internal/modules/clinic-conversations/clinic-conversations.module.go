package clinicconversations

import (
	"context"
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/clinic-conversations/provider"
	"github.com/Adeyod/medicare-backend/internal/modules/clinic-conversations/repository"
	clinicservices "github.com/Adeyod/medicare-backend/internal/modules/clinic-services"
	clinicwidgets "github.com/Adeyod/medicare-backend/internal/modules/clinic-widgets"
	knowledgebase "github.com/Adeyod/medicare-backend/internal/modules/knowledge-base"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ClinicConversationsModule struct {
	ConversationRepository *repository.ClinicConversationRepository
	MessageRepository      *repository.ClinicMessageRepository
	Service                *ClinicConversationsService
	Controller             *ClinicConversationsController
}

func NewModule(
	database *mongo.Database,
	widgetService *clinicwidgets.ClinicWidgetsService,
	ollamaBaseURL string,
	openRouterBaseURL string,
	openRouterAPIKey string,
	openRouterTimeout time.Duration,
	knowledgeBaseService *knowledgebase.KnowledgeBaseService,
	clinicServicesService *clinicservices.ClinicServicesService,
) *ClinicConversationsModule {
	conversationRepository :=
		repository.NewClinicConversationRepository(database)

	messageRepository :=
		repository.NewClinicMessageRepository(database)

	ollamaProvider := provider.NewOllamaProvider(ollamaBaseURL)

	openRouterProvider := provider.NewOpenRouterProvider(
		openRouterBaseURL,
		openRouterAPIKey,
		openRouterTimeout,
	)

	providerRouter := provider.NewProviderRouter(
		ollamaProvider,
		openRouterProvider,
	)

	service := NewClinicConversationsService(
		conversationRepository,
		messageRepository,
		widgetService,
		providerRouter,
		knowledgeBaseService,
		clinicServicesService,
	)

	controller := NewClinicConversationsController(service)

	return &ClinicConversationsModule{
		ConversationRepository: conversationRepository,
		MessageRepository:      messageRepository,
		Service:                service,
		Controller:             controller,
	}
}

func (module *ClinicConversationsModule) EnsureIndexes(
	ctx context.Context,
) error {
	if err := module.ConversationRepository.EnsureIndexes(ctx); err != nil {
		return err
	}

	return module.MessageRepository.EnsureIndexes(ctx)
}
