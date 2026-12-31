package clinicconversations

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net/mail"
	"strings"
	"time"

	appointmentsdto "github.com/Adeyod/medicare-backend/internal/modules/appointments/dto"
	"github.com/Adeyod/medicare-backend/internal/modules/clinic-conversations/dto"
	"github.com/Adeyod/medicare-backend/internal/modules/clinic-conversations/provider"
	"github.com/Adeyod/medicare-backend/internal/modules/clinic-conversations/repository"
	"github.com/Adeyod/medicare-backend/internal/modules/clinic-conversations/schema"
	clinicservices "github.com/Adeyod/medicare-backend/internal/modules/clinic-services"
	clinicservicesschema "github.com/Adeyod/medicare-backend/internal/modules/clinic-services/schema"
	clinicwidgets "github.com/Adeyod/medicare-backend/internal/modules/clinic-widgets"
	knowledgebase "github.com/Adeyod/medicare-backend/internal/modules/knowledge-base"
	knowledgebaseSchema "github.com/Adeyod/medicare-backend/internal/modules/knowledge-base/schema"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ClinicConversationsService struct {
	conversations  *repository.ClinicConversationRepository
	messages       *repository.ClinicMessageRepository
	widgets        *clinicwidgets.ClinicWidgetsService
	aiProvider     provider.AIProvider
	knowledgeBase  *knowledgebase.KnowledgeBaseService
	clinicServices *clinicservices.ClinicServicesService
}

func NewClinicConversationsService(
	conversations *repository.ClinicConversationRepository,
	messages *repository.ClinicMessageRepository,
	widgets *clinicwidgets.ClinicWidgetsService,
	aiProvider provider.AIProvider,
	knowledgeBase *knowledgebase.KnowledgeBaseService,
	clinicServices *clinicservices.ClinicServicesService,
) *ClinicConversationsService {
	return &ClinicConversationsService{
		conversations:  conversations,
		messages:       messages,
		widgets:        widgets,
		aiProvider:     aiProvider,
		knowledgeBase:  knowledgeBase,
		clinicServices: clinicServices,
	}
}

func generateSessionToken() (string, error) {
	randomBytes := make([]byte, 32)

	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}

	return hex.EncodeToString(randomBytes), nil
}

func hashSessionToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func (service *ClinicConversationsService) validateSessionToken(
	storedHash string,
	token string,
) bool {
	if storedHash == "" || token == "" {
		return false
	}

	providedHash := hashSessionToken(token)

	return subtle.ConstantTimeCompare(
		[]byte(storedHash),
		[]byte(providedHash),
	) == 1
}

func (service *ClinicConversationsService) SendPublicMessage(
	ctx context.Context,
	publicID string,
	origin string,
	input dto.SendPublicMessageDto,
) (*dto.PublicMessageResponse, error) {
	messageContent := strings.TrimSpace(input.Message)

	if messageContent == "" {
		return nil, apperrors.BadRequest("Message cannot be empty.")
	}

	if len(messageContent) > 4000 {
		return nil, apperrors.BadRequest("Message cannot exceed 4000 characters.")
	}

	widget, agent, err := service.widgets.ResolvePublicChat(
		ctx,
		publicID,
		origin,
	)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()

	var conversation *schema.ClinicConversation
	var sessionToken string

	// ---------------------------------------------------------
	// 1. CREATE OR LOAD CONVERSATION
	// ---------------------------------------------------------

	if strings.TrimSpace(input.ConversationID) == "" {
		if strings.TrimSpace(input.SessionToken) != "" {
			return nil, apperrors.BadRequest(
				"Do not provide a session token when starting a new conversation.",
			)
		}

		sessionToken, err = generateSessionToken()
		if err != nil {
			return nil, err
		}

		conversation = &schema.ClinicConversation{
			ID:               bson.NewObjectID(),
			ClinicID:         widget.ClinicID,
			WidgetID:         widget.ID,
			AgentID:          agent.ID,
			SessionTokenHash: hashSessionToken(sessionToken),
			Channel:          schema.ExternalWidgetChannel,
			Status:           schema.ConversationActive,
			BookingProgress:  schema.BookingNotStarted,
			LastMessageAt:    now,
			CreatedAt:        now,
			UpdatedAt:        now,
		}

		conversation, err = service.conversations.Create(
			ctx,
			conversation,
		)
		if err != nil {
			return nil, err
		}
	} else {
		conversationID, parseErr := bson.ObjectIDFromHex(
			input.ConversationID,
		)
		if parseErr != nil {
			return nil, apperrors.BadRequest("Invalid conversation ID.")
		}

		if strings.TrimSpace(input.SessionToken) == "" {
			return nil, apperrors.Unauthorized(
				"A valid conversation session token is required.",
			)
		}

		sessionToken = input.SessionToken

		conversation, err = service.conversations.FindByID(
			ctx,
			widget.ClinicID,
			conversationID,
		)

		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.NotFound("Conversation not found.")
		}
		if err != nil {
			return nil, err
		}

		if conversation.WidgetID != widget.ID ||
			conversation.AgentID != agent.ID {
			return nil, apperrors.NotFound("Conversation not found.")
		}

		if conversation.Status != schema.ConversationActive {
			return nil, apperrors.BadRequest(
				"This conversation is no longer active.",
			)
		}

		if !service.validateSessionToken(
			conversation.SessionTokenHash,
			input.SessionToken,
		) {
			return nil, apperrors.Unauthorized(
				"Invalid conversation session token.",
			)
		}
	}

	// ---------------------------------------------------------
	// 2. SAVE USER MESSAGE
	// ---------------------------------------------------------

	userMessage := &schema.ClinicMessage{
		ID:             bson.NewObjectID(),
		ClinicID:       widget.ClinicID,
		ConversationID: conversation.ID,
		AgentID:        agent.ID,
		Role:           schema.UserMessageRole,
		Content:        messageContent,
		CreatedAt:      now,
	}

	savedUserMessage, err := service.messages.Create(
		ctx,
		userMessage,
	)
	if err != nil {
		return nil, err
	}

	if err := service.conversations.UpdateLastMessageAt(
		ctx,
		conversation.ID,
		now,
	); err != nil {
		return nil, err
	}

	// ---------------------------------------------------------
	// 3. LOAD CONVERSATION HISTORY
	// ---------------------------------------------------------

	history, err := service.messages.FindRecentByConversationID(
		ctx,
		widget.ClinicID,
		conversation.ID,
		20,
	)
	if err != nil {
		return nil, err
	}

	// ---------------------------------------------------------
	// 4. RETRIEVE CLINIC KNOWLEDGE
	// ---------------------------------------------------------

	knowledgeChunks, err := service.knowledgeBase.SearchKnowledge(
		ctx,
		widget.ClinicID,
		messageContent,
		5,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"retrieve clinic knowledge: %w",
			err,
		)
	}

	knowledgeContext := buildKnowledgeContext(knowledgeChunks)

	// ---------------------------------------------------------
	// 5. LOAD ACTIVE BOOKABLE CLINIC SERVICES
	// ---------------------------------------------------------

	clinicServicesList, err := service.clinicServices.FindActiveClinicServiceByClinicID(
		ctx,
		widget.ClinicID,
		1,
		100,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"load active clinic services: %w",
			err,
		)
	}

	servicesContext := buildClinicServicesContext(
		clinicServicesList,
	)

	bookingDraftContext := buildBookingDraftContext(
		conversation.BookingDraft,
	)

	// ---------------------------------------------------------
	// 6. BUILD AI PROMPT
	// ---------------------------------------------------------

	systemPrompt := buildClinicConversationSystemPrompt(
		agent.SystemPrompt,
		servicesContext,
		bookingDraftContext,
		knowledgeContext,
	)

	aiMessages := make(
		[]provider.ChatMessage,
		0,
		len(history)+1,
	)

	aiMessages = append(aiMessages, provider.ChatMessage{
		Role:    "system",
		Content: systemPrompt,
	})

	for _, item := range history {
		role := "user"

		if item.Role == schema.AssistantMessageRole {
			role = "assistant"
		}

		aiMessages = append(aiMessages, provider.ChatMessage{
			Role:    role,
			Content: item.Content,
		})
	}

	// ---------------------------------------------------------
	// 7. GENERATE AI RESPONSE
	// ---------------------------------------------------------

	rawResponse, err := service.aiProvider.Generate(
		ctx,
		agent,
		aiMessages,
	)
	if err != nil {
		return nil, err
	}

	aiResponse, err := parseAIConversationResponse(rawResponse)
	if err != nil {
		log.Printf(
			"Failed to parse AI conversation response: %v",
			err,
		)

		return nil, apperrors.Internal(
			"Unable to process the assistant response.",
		)
	}

	// ---------------------------------------------------------
	// 8. VALIDATE SERVICE ASSESSMENT AGAINST RAG
	// ---------------------------------------------------------

	verifiedAssessment := validateServiceAssessment(
		aiResponse.ServiceAssessment,
		knowledgeChunks,
	)

	assistantCreatedAt := time.Now().UTC()

	// ---------------------------------------------------------
	// 9. PREPARE BOOKING STATE
	// ---------------------------------------------------------

	conversationAction := dto.ConversationAction{
		Type: dto.ActionNone,
	}

	bookingProgress := conversation.BookingProgress

	if bookingProgress == "" {
		bookingProgress = schema.BookingNotStarted
	}

	draft := conversation.BookingDraft

	if draft == nil {
		draft = &schema.BookingDraft{}
	}

	bookingDraftChanged := false

	bookingIntent := aiResponse.BookingIntent

	explicitBookingRequest :=
		bookingIntent == dto.AIBookingIntentRequestBooking

	// A completed booking must not be reused for a new booking.
	if bookingProgress == schema.BookingCompleted &&
		explicitBookingRequest {

		draft = &schema.BookingDraft{}
		bookingProgress = schema.BookingNotStarted
		bookingDraftChanged = true
	}

	bookingRequested :=
		bookingIntent == dto.AIBookingIntentRequestBooking ||
			bookingIntent == dto.AIBookingIntentProvideBookingPreference ||
			bookingIntent == dto.AIBookingIntentSelectAppointmentSlot ||
			(!draft.ClinicServiceID.IsZero() &&
				bookingProgress != schema.BookingNotStarted &&
				bookingProgress != schema.BookingCompleted)

// ---------------------------------------------------------
// 10. IDENTIFY THE REQUESTED BOOKABLE SERVICE
// ---------------------------------------------------------

var matchedService *clinicservicesschema.ClinicService

var matchingServices []*clinicservicesschema.ClinicService

requestedSpecialization := strings.TrimSpace(
    aiResponse.BookingDetails.RequestedSpecialization,
)

requestedService := strings.TrimSpace(
    aiResponse.BookingDetails.RequestedService,
)

// First, match using the requested specialization.
// This is the primary matching mechanism.
if requestedSpecialization != "" {
    matchingServices = findMatchingBookableServicesBySpecialization(
        clinicServicesList,
        requestedSpecialization,
    )

    if len(matchingServices) == 1 {
        matchedService = matchingServices[0]
    }
}

// Retain exact service-name matching as a fallback for cases
// where the guest explicitly names a catalogue service.
if matchedService == nil &&
    requestedSpecialization == "" &&
    requestedService != "" {

    matchedService = findMatchingBookableService(
        clinicServicesList,
        requestedService,
    )

    if matchedService != nil {
        matchingServices = []*clinicservicesschema.ClinicService{
            matchedService,
        }
    }
}

// If continuing an existing booking, reuse its active service
// only when this message is not requesting a different specialization.
newServiceRequested := requestedSpecialization != "" ||
    requestedService != ""

if matchedService == nil &&
    len(matchingServices) == 0 &&
    !newServiceRequested &&
    !draft.ClinicServiceID.IsZero() &&
    bookingRequested {

    existingService, lookupErr :=
        service.clinicServices.FindActiveClinicServiceByServiceID(
            ctx,
            widget.ClinicID,
            draft.ClinicServiceID,
        )

    if lookupErr == nil {
        matchedService = existingService
    }
}

ambiguousServiceMatch := len(matchingServices) > 1

	// ---------------------------------------------------------
	// 11. UPDATE BOOKING DRAFT
	// ---------------------------------------------------------

	if bookingRequested && matchedService != nil &&
    !ambiguousServiceMatch {
		details := aiResponse.BookingDetails

		// If the guest changes service, invalidate the old
		// doctor, appointment type, date and selected time.
		serviceChanged :=
			!draft.ClinicServiceID.IsZero() &&
				draft.ClinicServiceID != matchedService.ID

		if serviceChanged {
			draft.DoctorPreference = ""
			draft.DoctorUserID = bson.NilObjectID
			draft.AppointmentType = ""
			draft.PreferredDate = ""
			draft.SelectedSlotStartAt = ""

			bookingProgress = schema.BookingCollectingPreferences
		}

		draft.ClinicServiceID = matchedService.ID
		draft.ClinicServiceName = matchedService.Name

		if serviceChanged {
			bookingDraftChanged = true
		}

		// -----------------------------------------------------
		// DOCTOR PREFERENCE
		// -----------------------------------------------------

		doctorPreference := strings.ToUpper(
			strings.TrimSpace(details.DoctorPreference),
		)

		doctorName := strings.TrimSpace(details.DoctorName)

		if doctorPreference == "SPECIFIC" && doctorName != "" {
			newPreference := "SPECIFIC:" + doctorName

			if draft.DoctorPreference != newPreference {
				draft.DoctorPreference = newPreference
				draft.DoctorUserID = bson.NilObjectID
				draft.SelectedSlotStartAt = ""

				bookingDraftChanged = true
			}
		} else if doctorPreference == "ANY" {
			if draft.DoctorPreference != "ANY" {
				draft.DoctorPreference = "ANY"
				draft.DoctorUserID = bson.NilObjectID
				draft.SelectedSlotStartAt = ""

				bookingDraftChanged = true
			}
		}

		// -----------------------------------------------------
		// APPOINTMENT TYPE
		// -----------------------------------------------------

		appointmentType := strings.ToUpper(
			strings.TrimSpace(details.AppointmentType),
		)

		if appointmentType != "" {
			for _, supportedType := range matchedService.SupportedAppointmentTypes {
				if appointmentType == supportedType {
					if draft.AppointmentType != appointmentType {
						draft.AppointmentType = appointmentType
						draft.SelectedSlotStartAt = ""

						bookingDraftChanged = true
					}

					break
				}
			}
		}

		// -----------------------------------------------------
		// PREFERRED DATE
		// -----------------------------------------------------

		preferredDate := strings.TrimSpace(
			details.PreferredDate,
		)

		if preferredDate != "" &&
			draft.PreferredDate != preferredDate {

			draft.PreferredDate = preferredDate
			draft.SelectedSlotStartAt = ""

			// Preserve DoctorUserID. The guest may have
			// specifically requested that doctor.

			bookingDraftChanged = true
		}

		draft.UpdatedAt = assistantCreatedAt

		// Initialise preference collection only when starting
		// a booking. Never reset later booking stages.
		if bookingProgress == schema.BookingNotStarted ||
			bookingProgress == schema.BookingCollectingPreferences {

			bookingProgress = schema.BookingCollectingPreferences
			conversationAction.Type = dto.ActionCollectBookingPreferences
		}

		bookingDraftChanged = true

	} else if bookingRequested && matchedService == nil {
		// A service that is not in the active catalogue
		// cannot be booked.
		conversationAction.Type = dto.ActionNone
	}

	// ---------------------------------------------------------
	// 11A. RETRIEVE AND VALIDATE REAL APPOINTMENT AVAILABILITY
	// ---------------------------------------------------------

	var availableSlots []dto.AvailableAppointmentSlot
	var selectedSlotLabel string

	slotSelectionAccepted := false
	selectedSlotStillAvailable := false
	selectedSlotExpired := false

	bookingReadyForAvailability :=
		!draft.ClinicServiceID.IsZero() &&
			draft.AppointmentType != "" &&
			draft.PreferredDate != "" &&
			draft.DoctorPreference != ""

	if bookingReadyForAvailability {
		if strings.HasPrefix(draft.DoctorPreference, "SPECIFIC:") &&
			draft.DoctorUserID.IsZero() {

			conversationAction.Type = dto.ActionCollectBookingPreferences

			if strings.TrimSpace(input.SelectedSlotStartAt) != "" {
				return nil, apperrors.BadRequest(
					"Please select a doctor before selecting an appointment time.",
				)
			}

		} else if draft.DoctorPreference == "ANY" ||
			!draft.DoctorUserID.IsZero() {

			doctorUserID := ""

			if draft.DoctorPreference != "ANY" &&
				!draft.DoctorUserID.IsZero() {

				doctorUserID = draft.DoctorUserID.Hex()
			}

			availability, availabilityErr :=
				service.widgets.ListPublicServiceAvailableSlots(
					ctx,
					publicID,
					draft.ClinicServiceID,
					origin,
					appointmentsdto.ListAvailableSlotsDto{
						Date:         draft.PreferredDate,
						DoctorUserID: doctorUserID,
					},
				)

			if availabilityErr != nil {
				return nil, availabilityErr
			}

			for _, slot := range availability.Slots {
				availableSlots = append(
					availableSlots,
					dto.AvailableAppointmentSlot{
						StartAt:          slot.StartAt,
						EndAt:            slot.EndAt,
						Label:            slot.Label,
						AvailableDoctors: slot.AvailableDoctors,
					},
				)
			}

			// Prefer a newly submitted slot. Otherwise,
			// revalidate the previously selected slot.
			requestedSlot := strings.TrimSpace(
				input.SelectedSlotStartAt,
			)

			newSlotSelection := requestedSlot != ""

			if requestedSlot == "" {
				requestedSlot = strings.TrimSpace(
					draft.SelectedSlotStartAt,
				)
			}

			if requestedSlot != "" {
				var selectedSlot *dto.AvailableAppointmentSlot

				for i := range availableSlots {
					if availableSlots[i].StartAt == requestedSlot {
						selectedSlot = &availableSlots[i]
						break
					}
				}

				if selectedSlot == nil {
					if newSlotSelection {
						return nil, apperrors.BadRequest(
							"This appointment time is no longer available. Please select another available time.",
						)
					}

					// Previously selected slot has expired.
					draft.SelectedSlotStartAt = ""
					draft.UpdatedAt = assistantCreatedAt

					if draft.DoctorPreference == "ANY" {
						draft.DoctorUserID = bson.NilObjectID
					}

					bookingDraftChanged = true
					selectedSlotExpired = true
					bookingProgress = schema.BookingSelectingSlot

					if len(availableSlots) > 0 {
						conversationAction = dto.ConversationAction{
							Type:            dto.ActionShowAvailableSlots,
							ServiceID:       availability.ServiceID,
							ServiceName:     availability.ServiceName,
							Date:            availability.Date,
							Timezone:        availability.Timezone,
							DurationMinutes: availability.DurationMinutes,
							AvailableSlots:  availableSlots,
						}
					} else {
						conversationAction.Type = dto.ActionCollectBookingPreferences
					}

				} else if len(selectedSlot.AvailableDoctors) == 0 {
					return nil, apperrors.BadRequest(
						"No doctor is currently available for this appointment time.",
					)

				} else {
					if draft.DoctorPreference == "ANY" {
						selectedDoctorID, parseErr :=
							bson.ObjectIDFromHex(
								selectedSlot.AvailableDoctors[0],
							)

						if parseErr != nil {
							return nil, apperrors.Internal(
								"Unable to process the selected appointment slot.",
							)
						}

						draft.DoctorUserID = selectedDoctorID

					} else {
						doctorAvailable := false

						for _, availableDoctorID := range selectedSlot.AvailableDoctors {
							if availableDoctorID == draft.DoctorUserID.Hex() {
								doctorAvailable = true
								break
							}
						}

						if !doctorAvailable {
							return nil, apperrors.BadRequest(
								"The selected doctor is not available at this time.",
							)
						}
					}

					selectedSlotStillAvailable = true
					selectedSlotLabel = selectedSlot.Label

					if newSlotSelection {
						draft.SelectedSlotStartAt = selectedSlot.StartAt
						draft.UpdatedAt = assistantCreatedAt

						bookingProgress = schema.BookingAwaitingDetails
						bookingDraftChanged = true
						slotSelectionAccepted = true

						conversationAction.Type = dto.ActionNone
					}
				}

			} else if len(availableSlots) > 0 {
				conversationAction = dto.ConversationAction{
					Type:            dto.ActionShowAvailableSlots,
					ServiceID:       availability.ServiceID,
					ServiceName:     availability.ServiceName,
					Date:            availability.Date,
					Timezone:        availability.Timezone,
					DurationMinutes: availability.DurationMinutes,
					AvailableSlots:  availableSlots,
				}

				bookingProgress = schema.BookingSelectingSlot

			} else {
				conversationAction.Type = dto.ActionCollectBookingPreferences
				bookingProgress = schema.BookingCollectingPreferences
			}
		}
	}

	// ---------------------------------------------------------
	// 11B. COLLECT AND VALIDATE GUEST DETAILS
	// ---------------------------------------------------------

	if bookingProgress == schema.BookingAwaitingDetails ||
		bookingProgress == schema.BookingAwaitingConfirmation {

		details := aiResponse.BookingDetails

		if value := strings.TrimSpace(details.FirstName); value != "" {
			if draft.FirstName != value {
				draft.FirstName = value
				bookingDraftChanged = true
			}
		}

		if value := strings.TrimSpace(details.LastName); value != "" {
			if draft.LastName != value {
				draft.LastName = value
				bookingDraftChanged = true
			}
		}

		if value := strings.TrimSpace(details.Phone); value != "" {
			if draft.Phone != value {
				draft.Phone = value
				bookingDraftChanged = true
			}
		}

		if value := strings.TrimSpace(details.Email); value != "" {
			if draft.Email != value {
				draft.Email = value
				bookingDraftChanged = true
			}
		}

		if bookingDraftChanged {
			draft.UpdatedAt = assistantCreatedAt
		}

		if !selectedSlotExpired &&
			strings.TrimSpace(draft.SelectedSlotStartAt) != "" &&
			bookingProgress == schema.BookingAwaitingDetails {

			if !selectedSlotStillAvailable {
				return nil, apperrors.BadRequest(
					"The selected appointment time could not be revalidated. Please select another time.",
				)
			}
		}

		if strings.TrimSpace(draft.FirstName) != "" &&
			strings.TrimSpace(draft.LastName) != "" &&
			len(strings.TrimSpace(draft.Phone)) >= 7 &&
			strings.TrimSpace(draft.Email) != "" {

			emailAddress, emailErr := mail.ParseAddress(
				strings.TrimSpace(draft.Email),
			)

			if emailErr == nil &&
				strings.EqualFold(
					emailAddress.Address,
					strings.TrimSpace(draft.Email),
				) {

				bookingProgress = schema.BookingAwaitingConfirmation
			}
		}
	}

	// ---------------------------------------------------------
	// 11C. EXPLICIT BOOKING CONFIRMATION
	// ---------------------------------------------------------

	confirmationRequested :=
		conversation.BookingProgress == schema.BookingAwaitingConfirmation &&
			isExplicitBookingConfirmation(messageContent)

	bookingCreated := false

	if confirmationRequested {
		if draft.AppointmentID.IsZero() {
			if bookingProgress != schema.BookingAwaitingConfirmation ||
				draft.ClinicServiceID.IsZero() ||
				draft.DoctorUserID.IsZero() ||
				draft.SelectedSlotStartAt == "" ||
				draft.FirstName == "" ||
				draft.LastName == "" ||
				draft.Phone == "" ||
				draft.Email == "" {

				return nil, apperrors.BadRequest(
					"Your booking details are incomplete. Please complete them before confirming.",
				)
			}

			if !selectedSlotStillAvailable {
				return nil, apperrors.Conflict(
					"The selected appointment time is no longer available. Please choose another time.",
				)
			}

			startAt, parseErr := time.Parse(
				time.RFC3339Nano,
				draft.SelectedSlotStartAt,
			)

			if parseErr != nil {
				return nil, apperrors.Internal(
					"Unable to process the selected appointment time.",
				)
			}

			appointment, createErr :=
				service.widgets.CreatePublicAppointment(
					ctx,
					widget.ClinicID,
					nil,
					appointmentsdto.CreateAppointmentDto{
						ClinicServiceID: draft.ClinicServiceID.Hex(),
						DoctorUserID:    draft.DoctorUserID.Hex(),
						FirstName:       draft.FirstName,
						LastName:        draft.LastName,
						Phone:           draft.Phone,
						Email:           draft.Email,
						AppointmentType: draft.AppointmentType,
						StartAt:         startAt,
					},
				)

			if createErr != nil {
				return nil, createErr
			}

			draft.AppointmentID = appointment.ID
			draft.UpdatedAt = assistantCreatedAt

			bookingProgress = schema.BookingCompleted
			bookingDraftChanged = true
			bookingCreated = true

			conversationAction = dto.ConversationAction{
				Type: dto.ActionBookingCreated,
			}
		} else {
			// The appointment already exists. Never create another.
			bookingProgress = schema.BookingCompleted
			bookingCreated = true

			conversationAction = dto.ConversationAction{
				Type: dto.ActionBookingCreated,
			}
		}
	}

	// ---------------------------------------------------------
	// 12. PERSIST SERVICE ASSESSMENT AND BOOKING STATE
	// ---------------------------------------------------------

	assessmentToPersist := conversation.ServiceAssessment

	if verifiedAssessment.Status != schema.ServiceUnknown {
		assessmentToPersist = &schema.ConversationServiceAssessment{
			Status: schema.ServiceAssessmentStatus(
				verifiedAssessment.Status,
			),
			Service: strings.TrimSpace(
				aiResponse.ServiceAssessment.Service,
			),
			Evidence: strings.TrimSpace(
				aiResponse.ServiceAssessment.Evidence,
			),
			UpdatedAt: assistantCreatedAt,
		}
	}

	if err := service.conversations.UpdateConversationState(
		ctx,
		conversation.ID,
		assessmentToPersist,
		bookingProgress,
		assistantCreatedAt,
	); err != nil {
		return nil, err
	}

	// ---------------------------------------------------------
	// 13. PERSIST BOOKING DRAFT
	// ---------------------------------------------------------

	if bookingDraftChanged {
		if err := service.conversations.UpdateBookingDraft(
			ctx,
			conversation.ID,
			draft,
			bookingProgress,
			assistantCreatedAt,
		); err != nil {
			return nil, err
		}

		conversation.BookingDraft = draft
	}

	// ---------------------------------------------------------
	// 14. PREPARE ASSISTANT RESPONSE
	// ---------------------------------------------------------

	assistantContent := strings.TrimSpace(aiResponse.Message)

	if assistantContent == "" {
		assistantContent = "How can I help you?"
	}

	if ambiguousServiceMatch {
    var serviceNames []string

    for _, item := range matchingServices {
        serviceNames = append(serviceNames, item.Name)
    }

    assistantContent = fmt.Sprintf(
        "We have multiple bookable services for that specialization: %s. Which one would you like to book?",
        strings.Join(serviceNames, ", "),
    )
}

	if ambiguousServiceMatch {
		assistantContent = "The appointment time you previously selected is no longer available. Please choose another available time."

	} else if slotSelectionAccepted {
		assistantContent = fmt.Sprintf(
			"That appointment time is available for %s. Please provide your first name, last name, phone number and email address so I can prepare your booking.",
			draft.ClinicServiceName,
		)

	} else if bookingReadyForAvailability &&
		strings.HasPrefix(draft.DoctorPreference, "SPECIFIC:") &&
		draft.DoctorUserID.IsZero() {

		assistantContent = "I have your doctor preference. Please choose a doctor from the clinic's available doctor options, or let me know if you have no doctor preference so I can show you available appointment times."

	} else if bookingReadyForAvailability &&
		len(availableSlots) == 0 &&
		conversationAction.Type == dto.ActionCollectBookingPreferences {

		assistantContent = fmt.Sprintf(
			"There are currently no available appointment times for %s on %s. Would you like to try another date?",
			draft.ClinicServiceName,
			draft.PreferredDate,
		)

	} else if bookingProgress == schema.BookingAwaitingConfirmation &&
		!bookingCreated {

		doctorDisplay := "A clinic-selected available doctor"

		if strings.HasPrefix(draft.DoctorPreference, "SPECIFIC:") {
			doctorDisplay = strings.TrimPrefix(
				draft.DoctorPreference,
				"SPECIFIC:",
			)
		}

		assistantContent = fmt.Sprintf(
			"Please review your booking details:\n\n"+
				"Service: %s\n"+
				"Doctor: %s\n"+
				"Appointment type: %s\n"+
				"Date: %s\n"+
				"Time: %s\n"+
				"Name: %s %s\n"+
				"Phone: %s\n"+
				"Email: %s\n\n"+
				"Would you like me to confirm this appointment?",
			draft.ClinicServiceName,
			doctorDisplay,
			draft.AppointmentType,
			draft.PreferredDate,
			selectedSlotLabel,
			draft.FirstName,
			draft.LastName,
			draft.Phone,
			draft.Email,
		)

	} else if bookingCreated {
		assistantContent = fmt.Sprintf(
			"Your appointment has been successfully submitted. Your appointment reference is %s. The clinic will process your appointment according to its booking policy.",
			draft.AppointmentID.Hex(),
		)
	}

	// ---------------------------------------------------------
	// 15. SAVE ASSISTANT RESPONSE
	// ---------------------------------------------------------

	assistantMessage := &schema.ClinicMessage{
		ID:             bson.NewObjectID(),
		ClinicID:       widget.ClinicID,
		ConversationID: conversation.ID,
		AgentID:        agent.ID,
		Role:           schema.AssistantMessageRole,
		Content:        assistantContent,
		CreatedAt:      assistantCreatedAt,
	}

	savedAssistantMessage, err := service.messages.Create(
		ctx,
		assistantMessage,
	)
	if err != nil {
		return nil, err
	}

	if err := service.conversations.UpdateLastMessageAt(
		ctx,
		conversation.ID,
		assistantCreatedAt,
	); err != nil {
		return nil, err
	}

	// ---------------------------------------------------------
	// 16. RETURN RESPONSE
	// ---------------------------------------------------------

	return &dto.PublicMessageResponse{
		ConversationID:     conversation.ID.Hex(),
		SessionToken:       sessionToken,
		UserMessage:        savedUserMessage,
		AssistantMessage:   savedAssistantMessage,
		ServiceAssessment:  verifiedAssessment,
		ConversationAction: conversationAction,
	}, nil
}

func buildKnowledgeContext(
	chunks []knowledgebaseSchema.RetrievedKnowledgeChunk,
) string {
	if len(chunks) == 0 {
		return "No relevant clinic knowledge was found for this question."
	}

	var builder strings.Builder

	builder.WriteString("RETRIEVED CLINIC KNOWLEDGE:\n\n")

	for i, chunk := range chunks {
		builder.WriteString(
			fmt.Sprintf(
				"Knowledge %d\nTitle: %s\nCategory: %s\nContent: %s\n\n",
				i+1,
				chunk.Title,
				chunk.Category,
				chunk.Content,
			),
		)
	}
	return builder.String()
}

func findMatchingBookableService(
	services []clinicservicesschema.ClinicService,
	requestedName string,
) *clinicservicesschema.ClinicService {
	requestedName = normalizeBookingServiceName(requestedName)

	if requestedName == "" {
		return nil
	}

	for i := range services {
		if normalizeBookingServiceName(services[i].Name) == requestedName {
			return &services[i]
		}
	}

	return nil
}

func buildClinicServicesContext(
    services []clinicservicesschema.ClinicService,
) string {
    if len(services) == 0 {
        return "No active bookable services are currently available."
    }

    var builder strings.Builder

    builder.WriteString("ACTIVE BOOKABLE CLINIC SERVICES:\n\n")

    for _, item := range services {
        builder.WriteString(fmt.Sprintf(
            "- Service ID: %s\n"+
                "  Service name: %s\n"+
                "  Description: %s\n"+
                "  Required specializations: %s\n"+
                "  Supported appointment types: %s\n"+
                "  Duration: %d minutes\n"+
                "  Fee: %s %.2f\n\n",
            item.ID.Hex(),
            item.Name,
            item.Description,
            strings.Join(item.RequiredSpecializations, ", "),
            strings.Join(item.SupportedAppointmentTypes, ", "),
            item.DurationMinutes,
            item.Currency,
            item.ConsultationFee,
        ))
    }

    return builder.String()
}

func buildBookingDraftContext(
	draft *schema.BookingDraft,
) string {
	if draft == nil {
		return "No booking has been started."
	}

	return fmt.Sprintf(
		"Service: %s\n"+
			"Doctor preference: %s\n"+
			"Appointment type: %s\n"+
			"Preferred date: %s\n"+
			"Selected slot: %s",
		draft.ClinicServiceName,
		draft.DoctorPreference,
		draft.AppointmentType,
		draft.PreferredDate,
		draft.SelectedSlotStartAt,
	)
}

func normalizeBookingServiceName(value string) string {
	return strings.Join(
		strings.Fields(
			strings.ToLower(strings.TrimSpace(value)),
		),
		" ",
	)
}

func isExplicitBookingConfirmation(message string) bool {
	message = strings.ToLower(
		strings.TrimSpace(message),
	)

	message = strings.TrimRight(message, ".!?")

	switch message {
	case "yes",
		"yes please",
		"yes, please",
		"confirm",
		"confirm booking",
		"please confirm",
		"yes, confirm",
		"yes, confirm my appointment",
		"i confirm",
		"i confirm the appointment",
		"book it",
		"go ahead",
		"proceed",
		"everything is correct",
		"that's correct",
		"that is correct":
		return true
	default:
		return false
	}
}

func normalizeSpecialization(value string) string {
    value = strings.ToUpper(strings.TrimSpace(value))

    replacer := strings.NewReplacer(
        "-", "",
        "_", "",
        " ", "",
        ".", "",
    )

    return replacer.Replace(value)
}

func findMatchingBookableServicesBySpecialization(
    services []clinicservicesschema.ClinicService,
    requestedSpecialization string,
) []*clinicservicesschema.ClinicService {
    requested := normalizeSpecialization(requestedSpecialization)

    if requested == "" {
        return nil
    }

    var matches []*clinicservicesschema.ClinicService

    for i := range services {
        for _, requiredSpecialization := range services[i].RequiredSpecializations {
            if normalizeSpecialization(requiredSpecialization) == requested {
                matches = append(matches, &services[i])
                break
            }
        }
    }

    return matches
}
