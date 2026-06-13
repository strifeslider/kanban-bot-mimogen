package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/user/kanban-saas/pkg/model"
)

type LinkedAccountRepository interface {
	Create(ctx context.Context, account *model.LinkedAccount) error
	GetByPlatformUser(ctx context.Context, platform, platformUserID string) (*model.LinkedAccount, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]model.LinkedAccount, error)
	Delete(ctx context.Context, userID uuid.UUID, platform string) error
	List(ctx context.Context) ([]model.LinkedAccount, error)
}

type ChatSessionRepository interface {
	Create(ctx context.Context, session *model.ChatSession) error
	GetByPlatformChat(ctx context.Context, platform, platformChatID string) (*model.ChatSession, error)
	GetByTicketID(ctx context.Context, ticketID uuid.UUID) (*model.ChatSession, error)
	Update(ctx context.Context, session *model.ChatSession) error
}
