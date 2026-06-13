package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/user/kanban-saas/pkg/auth"
)

func TestNewBotHandler(t *testing.T) {
	h := &BotHandler{}
	if h == nil {
		t.Error("expected non-nil handler")
	}
}

func TestNewInternalTicketReplyHandler(t *testing.T) {
	h := &InternalTicketReplyHandler{}
	if h == nil {
		t.Error("expected non-nil handler")
	}
}

func TestSetupRoutes(t *testing.T) {
	r := chi.NewRouter()
	bh := &BotHandler{}
	ih := &InternalTicketReplyHandler{}
	jwtCfg := auth.JWTConfig{Secret: "test"}

	SetupRoutes(r, bh, ih, jwtCfg)

	// Verify bot routes exist
	routes := []string{
		"/api/v1/bot/telegram/webhook",
		"/api/v1/bot/discord/interactions",
		"/api/v1/internal/ticket-reply",
	}

	for _, route := range routes {
		req := httptest.NewRequest("POST", route, nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code == http.StatusNotFound {
			t.Errorf("route %s not found", route)
		}
	}
}

func TestBotHandler_TelegramWebhook_EmptyBody(t *testing.T) {
	h := &BotHandler{}
	req := httptest.NewRequest("POST", "/api/v1/bot/telegram/webhook", nil)
	w := httptest.NewRecorder()

	h.TelegramWebhook(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

func TestBotHandler_DiscordInteractions_EmptyBody(t *testing.T) {
	h := &BotHandler{}
	req := httptest.NewRequest("POST", "/api/v1/bot/discord/interactions", bytes.NewBufferString("{}"))
	w := httptest.NewRecorder()

	h.DiscordInteractions(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
}

func TestInternalTicketReplyHandler_Handle_EmptyBody(t *testing.T) {
	h := &InternalTicketReplyHandler{}
	req := httptest.NewRequest("POST", "/api/v1/internal/ticket-reply", nil)
	w := httptest.NewRecorder()

	h.Handle(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}
