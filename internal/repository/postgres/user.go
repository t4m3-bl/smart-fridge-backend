package postgres

import (
	"context"
	"errors"
	"fmt"
	"smart-fridge-backend/internal/domain"
	"smart-fridge-backend/internal/repository/postgres/sqlc"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const pgUniqueViolation = "23505"

type UserRepository struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool, q: sqlc.New(pool)}
}

func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	userID := uuid.UUID(user.ID)

	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		qtx := r.q.WithTx(tx)

		if err := qtx.CreateUser(ctx, sqlc.CreateUserParams{
			ID:           userID,
			Email:        string(user.Email),
			PasswordHash: nilIfEmpty(user.PasswordHash),
		}); err != nil {
			return mapWriteErr("create user", err)
		}

		for _, identity := range user.Identities {
			if err := qtx.CreateIdentity(ctx, sqlc.CreateIdentityParams{
				UserID:         userID,
				Provider:       string(identity.Provider),
				ProviderUserID: identity.ProviderUserID,
			}); err != nil {
				return mapWriteErr("create identity", err)
			}
		}

		if err := qtx.CreateDefaultSettings(ctx, userID); err != nil {
			return fmt.Errorf("create default settings: %w", err)
		}

		return nil
	})
}

func (r *UserRepository) FindByEmail(ctx context.Context, email domain.Email) (*domain.User, error) {
	row, err := r.q.GetUserByEmail(ctx, string(email))
	if err != nil {
		return nil, mapReadErr("find user by email", err)
	}

	return r.hydrate(ctx, row)
}

func (r *UserRepository) FindByID(ctx context.Context, id domain.UserID) (*domain.User, error) {
	row, err := r.q.GetUserByID(ctx, uuid.UUID(id))
	if err != nil {
		return nil, mapReadErr("find user by id", err)
	}

	return r.hydrate(ctx, row)
}

func (r *UserRepository) FindByIdentity(
	ctx context.Context,
	provider domain.Provider,
	providerUserID string,
) (*domain.User, error) {
	row, err := r.q.GetUserByIdentity(ctx, sqlc.GetUserByIdentityParams{
		Provider:       string(provider),
		ProviderUserID: providerUserID,
	})
	if err != nil {
		return nil, mapReadErr("find user by identity", err)
	}

	return r.hydrate(ctx, row)
}

func (r *UserRepository) hydrate(ctx context.Context, row sqlc.User) (*domain.User, error) {
	rows, err := r.q.GetIdentitiesByUserID(ctx, row.ID)
	if err != nil {
		return nil, fmt.Errorf("get identities: %w", err)
	}

	identities := make([]domain.Identity, 0, len(rows))
	for _, ir := range rows {
		provider, err := domain.ToProvider(ir.Provider)
		if err != nil {
			return nil, fmt.Errorf("identity provider %q: %w", ir.Provider, err)
		}

		identities = append(identities, domain.Identity{
			Provider:       provider,
			ProviderUserID: ir.ProviderUserID,
		})
	}

	return &domain.User{
		ID:           domain.UserID(row.ID),
		Email:        domain.Email(row.Email),
		PasswordHash: derefString(row.PasswordHash),
		Identities:   identities,
	}, nil
}

func mapReadErr(op string, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%s: %w", op, domain.ErrNotFound)
	}

	return fmt.Errorf("%s: %w", op, err)
}

func mapWriteErr(op string, err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == pgUniqueViolation {
		return fmt.Errorf("%s: %w", op, domain.ErrAlreadyExists)
	}

	return fmt.Errorf("%s: %w", op, err)
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
