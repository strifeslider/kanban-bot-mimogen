package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/user/kanban-saas/pkg/auth"
	apperr "github.com/user/kanban-saas/pkg/errors"
	"github.com/user/kanban-saas/pkg/model"
	"github.com/user/kanban-saas/services/bot/internal/service"
)

type BotHandler struct {
	botService *service.BotService
}

func NewBotHandler(botService *service.BotService) *BotHandler {
	return &BotHandler{botService: botService}
}

func (h *BotHandler) TelegramWebhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		apperr.RespondError(w, apperr.BadRequest("failed to read body"))
		return
	}

	var update service.TelegramUpdate
	if err := json.Unmarshal(body, &update); err != nil {
		apperr.RespondError(w, apperr.BadRequest("invalid update"))
		return
	}

	if err := h.botService.HandleTelegramMessage(r.Context(), update); err != nil {
		apperr.RespondError(w, apperr.Internal("failed to handle message"))
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *BotHandler) DiscordInteractions(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		apperr.RespondError(w, apperr.BadRequest("failed to read body"))
		return
	}

	var interaction struct {
		Type int `json:"type"`
		Data struct {
			Name string `json:"name"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &interaction); err != nil {
		apperr.RespondError(w, apperr.BadRequest("invalid interaction"))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"type": 4,
		"data": map[string]interface{}{
			"content": "Bot is running!",
		},
	})
}

func (h *BotHandler) LinkAccount(w http.ResponseWriter, r *http.Request) {
	userID := auth.GetUserID(r)

	var req model.LinkAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperr.RespondError(w, apperr.BadRequest("invalid request body"))
		return
	}

	if req.Platform == "" || req.PlatformUserID == "" {
		apperr.RespondError(w, apperr.BadRequest("platform and platform_user_id are required"))
		return
	}

	account, err := h.botService.LinkAccount(r.Context(), userID, req)
	if err != nil {
		apperr.RespondError(w, err)
		return
	}

	apperr.RespondJSON(w, http.StatusCreated, account)
}

func (h *BotHandler) UnlinkAccount(w http.ResponseWriter, r *http.Request) {
	userID := auth.GetUserID(r)
	platform := chi.URLParam(r, "platform")

	if platform == "" {
		apperr.RespondError(w, apperr.BadRequest("platform is required"))
		return
	}

	if err := h.botService.UnlinkAccount(r.Context(), userID, platform); err != nil {
		apperr.RespondError(w, err)
		return
	}

	apperr.RespondJSON(w, http.StatusOK, map[string]string{"message": "account unlinked"})
}

func (h *BotHandler) ListLinkedAccounts(w http.ResponseWriter, r *http.Request) {
	userID := auth.GetUserID(r)

	accounts, err := h.botService.ListLinkedAccounts(r.Context(), userID)
	if err != nil {
		apperr.RespondError(w, err)
		return
	}

	apperr.RespondJSON(w, http.StatusOK, accounts)
}

type InternalTicketReplyHandler struct {
	botService *service.BotService
}

func NewInternalTicketReplyHandler(botService *service.BotService) *InternalTicketReplyHandler {
	return &InternalTicketReplyHandler{botService: botService}
}

func (h *InternalTicketReplyHandler) Handle(w http.ResponseWriter, r *http.Request) {
	var event model.TicketReplyEvent
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		apperr.RespondError(w, apperr.BadRequest("invalid event"))
		return
	}

	if err := h.botService.HandleTicketReply(r.Context(), event); err != nil {
		apperr.RespondError(w, apperr.Internal("failed to deliver reply"))
		return
	}

	apperr.RespondJSON(w, http.StatusOK, map[string]string{"message": "reply delivered"})
}
