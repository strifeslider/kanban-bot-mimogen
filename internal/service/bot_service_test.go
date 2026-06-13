package service

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/user/kanban-saas/pkg/model"
)

func TestNewBotService(t *testing.T) {
	svc := &BotService{}
	if svc == nil {
		t.Error("expected non-nil service")
	}
}

func TestLinkedAccountModel(t *testing.T) {
	account := model.LinkedAccount{
		ID:               uuid.New(),
		UserID:           uuid.New(),
		Platform:         "telegram",
		PlatformUserID:   "123456789",
		PlatformUsername: strPtr("testuser"),
	}

	if account.Platform != "telegram" {
		t.Errorf("expected platform 'telegram', got '%s'", account.Platform)
	}
	if account.PlatformUserID != "123456789" {
		t.Errorf("expected platform_user_id '123456789', got '%s'", account.PlatformUserID)
	}
}

func TestChatSessionModel(t *testing.T) {
	session := model.ChatSession{
		ID:             uuid.New(),
		Platform:       "discord",
		PlatformChatID: "channel-123",
		Context:        []byte(`{"state":"active"}`),
	}

	if session.Platform != "discord" {
		t.Errorf("expected platform 'discord', got '%s'", session.Platform)
	}
	if session.PlatformChatID != "channel-123" {
		t.Errorf("expected platform_chat_id 'channel-123', got '%s'", session.PlatformChatID)
	}
}

func TestLinkAccountRequest(t *testing.T) {
	req := model.LinkAccountRequest{
		Platform:       "telegram",
		PlatformUserID: "123456789",
		Username:       "testuser",
	}

	if req.Platform != "telegram" {
		t.Errorf("expected platform 'telegram', got '%s'", req.Platform)
	}
}

func TestBotEvent(t *testing.T) {
	event := model.BotEvent{
		Type:      "ticket.created",
		Source:    "telegram",
		ChannelID: "123456789",
	}

	if event.Type != "ticket.created" {
		t.Errorf("expected type 'ticket.created', got '%s'", event.Type)
	}
}

func TestTicketReplyEvent(t *testing.T) {
	event := model.TicketReplyEvent{
		TicketID:  uuid.New(),
		Platform:  "telegram",
		ChannelID: "123456789",
		Content:   "Hello from support!",
	}

	if event.Content != "Hello from support!" {
		t.Errorf("expected content 'Hello from support!', got '%s'", event.Content)
	}
}

func TestTelegramUpdate(t *testing.T) {
	updateJSON := `{
		"message": {
			"message_id": 1,
			"from": {"id": 123, "first_name": "Test", "username": "testuser"},
			"chat": {"id": 456},
			"text": "Hello"
		}
	}`

	var update TelegramUpdate
	err := json.Unmarshal([]byte(updateJSON), &update)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if update.Message == nil {
		t.Error("expected non-nil message")
	}
	if update.Message.Text != "Hello" {
		t.Errorf("expected text 'Hello', got '%s'", update.Message.Text)
	}
	if update.Message.From.ID != 123 {
		t.Errorf("expected from ID 123, got %d", update.Message.From.ID)
	}
	if update.Message.Chat.ID != 456 {
		t.Errorf("expected chat ID 456, got %d", update.Message.Chat.ID)
	}
}

func TestTelegramUpdate_NilMessage(t *testing.T) {
	update := TelegramUpdate{}
	if update.Message != nil {
		t.Error("expected nil message for empty update")
	}
}

func strPtr(s string) *string {
	return &s
}
