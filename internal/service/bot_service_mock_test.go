package service

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/user/kanban-saas/pkg/mock"
	"github.com/user/kanban-saas/pkg/model"
)

func newTestBotService() (*BotService, *mock.MockLinkedAccountRepo, *mock.MockChatSessionRepo) {
	linkedAccountRepo := mock.NewMockLinkedAccountRepo()
	sessionRepo := mock.NewMockChatSessionRepo()
	svc := NewBotService(linkedAccountRepo, sessionRepo, "http://localhost:8084")
	return svc, linkedAccountRepo, sessionRepo
}

func TestBotService_LinkAccount(t *testing.T) {
	svc, _, _ := newTestBotService()
	ctx := context.Background()

	account, err := svc.LinkAccount(ctx, uuid.New(), model.LinkAccountRequest{
		Platform:       "telegram",
		PlatformUserID: "12345",
		Username:       "testuser",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if account.Platform != "telegram" {
		t.Errorf("expected platform 'telegram', got '%s'", account.Platform)
	}
}

func TestBotService_UnlinkAccount(t *testing.T) {
	svc, linkedAccountRepo, _ := newTestBotService()
	ctx := context.Background()

	userID := uuid.New()
	linkedAccountRepo.Accounts[uuid.New()] = &model.LinkedAccount{
		UserID:   userID,
		Platform: "telegram",
	}

	err := svc.UnlinkAccount(ctx, userID, "telegram")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestBotService_ListLinkedAccounts(t *testing.T) {
	svc, linkedAccountRepo, _ := newTestBotService()
	ctx := context.Background()

	userID := uuid.New()
	linkedAccountRepo.Accounts[uuid.New()] = &model.LinkedAccount{
		UserID:   userID,
		Platform: "telegram",
	}

	accounts, err := svc.ListLinkedAccounts(ctx, userID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(accounts) != 1 {
		t.Errorf("expected 1 account, got %d", len(accounts))
	}
}

func TestBotService_GetLinkedAccount(t *testing.T) {
	svc, linkedAccountRepo, _ := newTestBotService()
	ctx := context.Background()

	linkedAccountRepo.Accounts[uuid.New()] = &model.LinkedAccount{
		Platform:       "telegram",
		PlatformUserID: "12345",
	}

	account, err := svc.GetLinkedAccount(ctx, "telegram", "12345")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if account == nil {
		t.Error("expected account")
	}
}

func TestBotService_GetOrCreateSession_Existing(t *testing.T) {
	svc, _, _ := newTestBotService()
	ctx := context.Background()

	session, err := svc.GetOrCreateSession(ctx, "telegram", "existing-chat", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if session == nil {
		t.Error("expected session")
	}
}

func TestBotService_GetOrCreateSession_New(t *testing.T) {
	svc, _, _ := newTestBotService()
	ctx := context.Background()

	session, err := svc.GetOrCreateSession(ctx, "telegram", "new-chat", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if session.Platform != "telegram" {
		t.Errorf("expected platform 'telegram', got '%s'", session.Platform)
	}
}

func TestNewBotService(t *testing.T) {
	svc, _, _ := newTestBotService()
	if svc == nil {
		t.Error("expected non-nil service")
	}
}
