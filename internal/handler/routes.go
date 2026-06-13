package handler

import (
	"github.com/go-chi/chi/v5"
	"github.com/user/kanban-saas/pkg/auth"
)

func SetupRoutes(
	r chi.Router,
	botHandler *BotHandler,
	internalHandler *InternalTicketReplyHandler,
	jwtCfg auth.JWTConfig,
) {
	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/bot/telegram/webhook", botHandler.TelegramWebhook)
		r.Post("/bot/discord/interactions", botHandler.DiscordInteractions)
		r.Post("/internal/ticket-reply", internalHandler.Handle)

		r.Group(func(r chi.Router) {
			r.Use(auth.RequireAuth(jwtCfg))
			r.Post("/bot/link", botHandler.LinkAccount)
			r.Delete("/bot/link/{platform}", botHandler.UnlinkAccount)
			r.Get("/bot/linked", botHandler.ListLinkedAccounts)
		})
	})
}
