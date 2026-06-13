package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/user/kanban-saas/pkg/model"
)

type ChatSessionRepository struct {
	db *pgxpool.Pool
}

func NewChatSessionRepository(db *pgxpool.Pool) *ChatSessionRepository {
	return &ChatSessionRepository{db: db}
}

func (r *ChatSessionRepository) Create(ctx context.Context, session *model.ChatSession) error {
	query := `
		INSERT INTO chat_sessions (id, ticket_id, platform, platform_chat_id, user_id, context)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING created_at, updated_at`

	return r.db.QueryRow(ctx, query,
		session.ID, session.TicketID, session.Platform,
		session.PlatformChatID, session.UserID, session.Context,
	).Scan(&session.CreatedAt, &session.UpdatedAt)
}

func (r *ChatSessionRepository) GetByPlatformChat(ctx context.Context, platform, platformChatID string) (*model.ChatSession, error) {
	query := `
		SELECT id, ticket_id, platform, platform_chat_id, user_id, context, created_at, updated_at
		FROM chat_sessions WHERE platform = $1 AND platform_chat_id = $2
		ORDER BY updated_at DESC LIMIT 1`

	session := &model.ChatSession{}
	err := r.db.QueryRow(ctx, query, platform, platformChatID).Scan(
		&session.ID, &session.TicketID, &session.Platform,
		&session.PlatformChatID, &session.UserID, &session.Context,
		&session.CreatedAt, &session.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get chat session: %w", err)
	}
	return session, nil
}

func (r *ChatSessionRepository) GetByTicketID(ctx context.Context, ticketID uuid.UUID) (*model.ChatSession, error) {
	query := `
		SELECT id, ticket_id, platform, platform_chat_id, user_id, context, created_at, updated_at
		FROM chat_sessions WHERE ticket_id = $1
		ORDER BY updated_at DESC LIMIT 1`

	session := &model.ChatSession{}
	err := r.db.QueryRow(ctx, query, ticketID).Scan(
		&session.ID, &session.TicketID, &session.Platform,
		&session.PlatformChatID, &session.UserID, &session.Context,
		&session.CreatedAt, &session.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get chat session by ticket: %w", err)
	}
	return session, nil
}

func (r *ChatSessionRepository) Update(ctx context.Context, session *model.ChatSession) error {
	query := `
		UPDATE chat_sessions SET ticket_id = $2, user_id = $3, context = $4, updated_at = NOW()
		WHERE id = $1
		RETURNING updated_at`

	return r.db.QueryRow(ctx, query,
		session.ID, session.TicketID, session.UserID, session.Context,
	).Scan(&session.UpdatedAt)
}
