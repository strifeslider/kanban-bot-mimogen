package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"

	"github.com/user/kanban-saas/pkg/model"
	"github.com/user/kanban-saas/services/bot/internal/repository"
)

type BotService struct {
	linkedAccountRepo *repository.LinkedAccountRepository
	sessionRepo       *repository.ChatSessionRepository
	supportServiceURL string
	httpClient        *http.Client
}

func NewBotService(
	linkedAccountRepo *repository.LinkedAccountRepository,
	sessionRepo *repository.ChatSessionRepository,
	supportServiceURL string,
) *BotService {
	return &BotService{
		linkedAccountRepo: linkedAccountRepo,
		sessionRepo:       sessionRepo,
		supportServiceURL: supportServiceURL,
		httpClient:        &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *BotService) LinkAccount(ctx context.Context, userID uuid.UUID, req model.LinkAccountRequest) (*model.LinkedAccount, error) {
	account := &model.LinkedAccount{
		ID:               uuid.New(),
		UserID:           userID,
		Platform:         req.Platform,
		PlatformUserID:   req.PlatformUserID,
		PlatformUsername: &req.Username,
	}

	if err := s.linkedAccountRepo.Create(ctx, account); err != nil {
		return nil, fmt.Errorf("link account: %w", err)
	}

	return account, nil
}

func (s *BotService) UnlinkAccount(ctx context.Context, userID uuid.UUID, platform string) error {
	return s.linkedAccountRepo.Delete(ctx, userID, platform)
}

func (s *BotService) ListLinkedAccounts(ctx context.Context, userID uuid.UUID) ([]model.LinkedAccount, error) {
	return s.linkedAccountRepo.GetByUserID(ctx, userID)
}

func (s *BotService) GetLinkedAccount(ctx context.Context, platform, platformUserID string) (*model.LinkedAccount, error) {
	return s.linkedAccountRepo.GetByPlatformUser(ctx, platform, platformUserID)
}

func (s *BotService) GetOrCreateSession(ctx context.Context, platform, platformChatID string, userID *uuid.UUID) (*model.ChatSession, error) {
	session, err := s.sessionRepo.GetByPlatformChat(ctx, platform, platformChatID)
	if err == nil && session != nil {
		return session, nil
	}

	session = &model.ChatSession{
		ID:             uuid.New(),
		Platform:       platform,
		PlatformChatID: platformChatID,
		UserID:         userID,
		Context:        []byte(`{}`),
	}

	if err := s.sessionRepo.Create(ctx, session); err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}

	return session, nil
}

func (s *BotService) HandleTelegramMessage(ctx context.Context, update TelegramUpdate) error {
	if update.Message == nil {
		return nil
	}

	chatID := fmt.Sprintf("%d", update.Message.Chat.ID)
	userID := fmt.Sprintf("%d", update.Message.From.ID)
	text := update.Message.Text

	linked, _ := s.linkedAccountRepo.GetByPlatformUser(ctx, "telegram", userID)

	var authUserID *uuid.UUID
	if linked != nil {
		authUserID = &linked.UserID
	}

	session, err := s.GetOrCreateSession(ctx, "telegram", chatID, authUserID)
	if err != nil {
		return fmt.Errorf("get session: %w", err)
	}

	switch {
	case text == "/start":
		return s.handleStart(ctx, session, update)
	case text == "/status":
		return s.handleStatus(ctx, session, update)
	case text == "/cancel":
		return s.handleCancel(ctx, session, update)
	default:
		return s.handleMessage(ctx, session, update)
	}
}

func (s *BotService) handleStart(ctx context.Context, session *model.ChatSession, update TelegramUpdate) error {
	text := "Welcome to Kanban Support! \n\n"
	if session.UserID != nil {
		text += "Your account is linked. How can we help you?"
	} else {
		text += "To link your account, use /link <code> in the web app."
	}

	s.sendTelegramMessage(update.Message.Chat.ID, text)
	return nil
}

func (s *BotService) handleStatus(ctx context.Context, session *model.ChatSession, update TelegramUpdate) error {
	if session.TicketID == nil {
		s.sendTelegramMessage(update.Message.Chat.ID, "You have no active tickets.")
		return nil
	}

	s.sendTelegramMessage(update.Message.Chat.ID, fmt.Sprintf("Your current ticket: #%s", session.TicketID.String()[:8]))
	return nil
}

func (s *BotService) handleCancel(ctx context.Context, session *model.ChatSession, update TelegramUpdate) error {
	if session.TicketID == nil {
		s.sendTelegramMessage(update.Message.Chat.ID, "No active ticket to cancel.")
		return nil
	}

	event := map[string]interface{}{
		"type":      "ticket.message",
		"source":    "telegram",
		"channel_id": fmt.Sprintf("%d", update.Message.Chat.ID),
		"data": map[string]interface{}{
			"ticket_id":   session.TicketID.String(),
			"sender_id":   uuid.Nil.String(),
			"sender_type": "user",
			"content":     "User cancelled the conversation",
			"external_id": fmt.Sprintf("%d", update.Message.MessageID),
		},
	}

	s.sendInternalEvent(event)
	s.sendTelegramMessage(update.Message.Chat.ID, "Ticket cancelled. Create a new one anytime!")
	return nil
}

func (s *BotService) handleMessage(ctx context.Context, session *model.ChatSession, update TelegramUpdate) error {
	if session.TicketID == nil {
		event := map[string]interface{}{
			"type":      "ticket.created",
			"source":    "telegram",
			"channel_id": fmt.Sprintf("%d", update.Message.Chat.ID),
			"user_id":   session.UserID,
			"data": map[string]interface{}{
				"workspace_id": "00000000-0000-0000-0000-000000000000",
				"subject":      "Support request from Telegram",
				"priority":     "medium",
				"content":      update.Message.Text,
			},
		}

		resp, err := s.sendInternalEvent(event)
		if err != nil {
			s.sendTelegramMessage(update.Message.Chat.ID, "Failed to create ticket. Please try again.")
			return err
		}

		var ticket model.Ticket
		if err := json.Unmarshal(resp, &ticket); err == nil {
			session.TicketID = &ticket.ID
			s.sessionRepo.Update(ctx, session)
		}

		s.sendTelegramMessage(update.Message.Chat.ID, "Your support request has been created. An agent will respond shortly.")
		return nil
	}

	event := map[string]interface{}{
		"type":      "ticket.message",
		"source":    "telegram",
		"channel_id": fmt.Sprintf("%d", update.Message.Chat.ID),
		"data": map[string]interface{}{
			"ticket_id":   session.TicketID.String(),
			"sender_id":   uuid.Nil.String(),
			"sender_type": "user",
			"content":     update.Message.Text,
			"external_id": fmt.Sprintf("%d", update.Message.MessageID),
		},
	}

	_, err := s.sendInternalEvent(event)
	return err
}

func (s *BotService) HandleTicketReply(ctx context.Context, event model.TicketReplyEvent) error {
	session, err := s.sessionRepo.GetByTicketID(ctx, event.TicketID)
	if err != nil {
		return fmt.Errorf("get session: %w", err)
	}

	if session == nil || session.Platform != event.Platform {
		return nil
	}

	switch event.Platform {
	case "telegram":
		var chatID int64
		fmt.Sscanf(session.PlatformChatID, "%d", &chatID)
		return s.sendTelegramMessage(chatID, event.Content)
	case "discord":
		return s.sendDiscordMessage(session.PlatformChatID, event.Content)
	}

	return nil
}

func (s *BotService) sendInternalEvent(event interface{}) ([]byte, error) {
	data, err := json.Marshal(event)
	if err != nil {
		return nil, err
	}

	resp, err := s.httpClient.Post(
		s.supportServiceURL+"/api/v1/internal/events",
		"application/json",
		bytes.NewBuffer(data),
	)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

func (s *BotService) sendTelegramMessage(chatID int64, text string) error {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		return fmt.Errorf("telegram bot token not set")
	}

	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", token)
	payload := map[string]interface{}{
		"chat_id": chatID,
		"text":    text,
	}

	data, _ := json.Marshal(payload)
	resp, err := s.httpClient.Post(url, "application/json", bytes.NewBuffer(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}

func (s *BotService) sendDiscordMessage(channelID, content string) error {
	token := os.Getenv("DISCORD_BOT_TOKEN")
	if token == "" {
		return fmt.Errorf("discord bot token not set")
	}

	url := fmt.Sprintf("https://discord.com/api/v10/channels/%s/messages", channelID)
	payload := map[string]interface{}{
		"content": content,
	}

	data, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(data))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bot "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}

type TelegramUpdate struct {
	Message *TelegramMessage `json:"message"`
}

type TelegramMessage struct {
	MessageID int `json:"message_id"`
	From      struct {
		ID        int64  `json:"id"`
		FirstName string `json:"first_name"`
		Username  string `json:"username"`
	} `json:"from"`
	Chat struct {
		ID int64 `json:"id"`
	} `json:"chat"`
	Text string `json:"text"`
}
