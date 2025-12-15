package registration

import (
	"cheche-sms-api/db"
	"cheche-sms-api/repository"
	"cheche-sms-api/utils"
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type registrationRepository struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

func NewRegistrationRepository() repository.Registration {
	return &registrationRepository{
		queries: db.New(utils.DB),
		pool:    utils.DB,
	}
}

func (r *registrationRepository) CreateTenant(ctx context.Context, params db.CreateTenantParams) (db.Tenant, error) {
	return r.queries.CreateTenant(ctx, params)
}

func (r *registrationRepository) CreateUser(ctx context.Context, params db.CreateUserParams) (db.UserAccount, error) {
	return r.queries.CreateUser(ctx, params)
}

func (r *registrationRepository) CreateCompanyWithUser(ctx context.Context, tenantParams db.CreateTenantParams, userParams db.CreateUserParams) (*db.Tenant, *db.UserAccount, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback(ctx)

	qtx := r.queries.WithTx(tx)

	tenant, err := qtx.CreateTenant(ctx, tenantParams)
	if err != nil {
		return nil, nil, err
	}

	userParams.TenantID = tenant.ID
	user, err := qtx.CreateUser(ctx, userParams)
	if err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, err
	}

	return &tenant, &user, nil
}

func (r *registrationRepository) GetTenantByName(ctx context.Context, name string) (db.Tenant, error) {
	return r.queries.GetTenantByName(ctx, name)
}

func (r *registrationRepository) GetTenantByID(ctx context.Context, id uuid.UUID) (db.Tenant, error) {
	return r.queries.GetTenantByID(ctx, id)
}
