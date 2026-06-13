package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/user/kanban-saas/pkg/model"
)

type LinkedAccountRepository struct {
	db *pgxpool.Pool
}

func NewLinkedAccountRepository(db *pgxpool.Pool) *LinkedAccountRepository {
	return &LinkedAccountRepository{db: db}
}

func (r *LinkedAccountRepository) Create(ctx context.Context, account *model.LinkedAccount) error {
	query := `
		INSERT INTO linked_accounts (id, user_id, platform, platform_user_id, platform_username)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING linked_at`

	return r.db.QueryRow(ctx, query,
		account.ID, account.UserID, account.Platform,
		account.PlatformUserID, account.PlatformUsername,
	).Scan(&account.LinkedAt)
}

func (r *LinkedAccountRepository) GetByPlatformUser(ctx context.Context, platform, platformUserID string) (*model.LinkedAccount, error) {
	query := `
		SELECT id, user_id, platform, platform_user_id, platform_username, linked_at
		FROM linked_accounts WHERE platform = $1 AND platform_user_id = $2`

	account := &model.LinkedAccount{}
	err := r.db.QueryRow(ctx, query, platform, platformUserID).Scan(
		&account.ID, &account.UserID, &account.Platform,
		&account.PlatformUserID, &account.PlatformUsername, &account.LinkedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get linked account: %w", err)
	}
	return account, nil
}

func (r *LinkedAccountRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]model.LinkedAccount, error) {
	query := `
		SELECT id, user_id, platform, platform_user_id, platform_username, linked_at
		FROM linked_accounts WHERE user_id = $1
		ORDER BY linked_at DESC`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list linked accounts: %w", err)
	}
	defer rows.Close()

	var accounts []model.LinkedAccount
	for rows.Next() {
		var a model.LinkedAccount
		if err := rows.Scan(&a.ID, &a.UserID, &a.Platform, &a.PlatformUserID, &a.PlatformUsername, &a.LinkedAt); err != nil {
			return nil, fmt.Errorf("scan linked account: %w", err)
		}
		accounts = append(accounts, a)
	}
	return accounts, nil
}

func (r *LinkedAccountRepository) Delete(ctx context.Context, userID uuid.UUID, platform string) error {
	query := `DELETE FROM linked_accounts WHERE user_id = $1 AND platform = $2`
	_, err := r.db.Exec(ctx, query, userID, platform)
	return err
}

func (r *LinkedAccountRepository) List(ctx context.Context) ([]model.LinkedAccount, error) {
	query := `
		SELECT id, user_id, platform, platform_user_id, platform_username, linked_at
		FROM linked_accounts ORDER BY linked_at DESC`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list all linked accounts: %w", err)
	}
	defer rows.Close()

	var accounts []model.LinkedAccount
	for rows.Next() {
		var a model.LinkedAccount
		if err := rows.Scan(&a.ID, &a.UserID, &a.Platform, &a.PlatformUserID, &a.PlatformUsername, &a.LinkedAt); err != nil {
			return nil, fmt.Errorf("scan linked account: %w", err)
		}
		accounts = append(accounts, a)
	}
	return accounts, nil
}
