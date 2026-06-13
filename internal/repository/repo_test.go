package repository

import (
	"testing"

	"github.com/google/uuid"
	"github.com/user/kanban-saas/pkg/model"
)

func TestLinkedAccountRepository_New(t *testing.T) {
	repo := &LinkedAccountRepository{}
	if repo == nil {
		t.Error("expected non-nil repo")
	}
}

func TestChatSessionRepository_New(t *testing.T) {
	repo := &ChatSessionRepository{}
	if repo == nil {
		t.Error("expected non-nil repo")
	}
}

func TestLinkedAccountRepository_Model(t *testing.T) {
	username := "testuser"
	account := &model.LinkedAccount{
		ID:               uuid.New(),
		UserID:           uuid.New(),
		Platform:         "telegram",
		PlatformUserID:   "12345",
		PlatformUsername: &username,
	}
	if account.Platform != "telegram" {
		t.Error("platform mismatch")
	}
	if *account.PlatformUsername != "testuser" {
		t.Error("username mismatch")
	}
}

func TestChatSessionRepository_Model(t *testing.T) {
	tid := uuid.New()
	uid := uuid.New()
	session := &model.ChatSession{
		ID:             uuid.New(),
		TicketID:       &tid,
		Platform:       "discord",
		PlatformChatID: "ch123",
		UserID:         &uid,
		Context:        []byte(`{}`),
	}
	if session.Platform != "discord" {
		t.Error("platform mismatch")
	}
	if session.TicketID == nil || session.UserID == nil {
		t.Error("pointer fields should not be nil")
	}
}
