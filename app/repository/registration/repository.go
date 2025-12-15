package registration

import (
	"cheche-sms-api/db"
	"cheche-sms-api/repository"
	"cheche-sms-api/utils"
	"context"

	"github.com/google/uuid"
)

type registrationRepository struct {
	queries *db.Queries
}

func NewRegistrationRepository() repository.Registration {
	return &registrationRepository{
		queries: db.New(utils.DB),
	}
}

func (r *registrationRepository) CreateTenant(ctx context.Context, params db.CreateTenantParams) (db.Tenant, error) {
	return r.queries.CreateTenant(ctx, params)
}

func (r *registrationRepository) CreateUser(ctx context.Context, params db.CreateUserParams) (db.UserAccount, error) {
	return r.queries.CreateUser(ctx, params)
}

func (r *registrationRepository) GetTenantByName(ctx context.Context, name string) (db.Tenant, error) {
	return r.queries.GetTenantByName(ctx, name)
}

func (r *registrationRepository) GetUserByUsername(ctx context.Context, username string) (db.UserAccount, error) {
	return r.queries.GetUserByUsername(ctx, username)
}

func (r *registrationRepository) GetUserByEmail(ctx context.Context, email *string) (db.UserAccount, error) {
	return r.queries.GetUserByEmail(ctx, email)
}

func (r *registrationRepository) GetTenantByID(ctx context.Context, id uuid.UUID) (db.Tenant, error) {
	return r.queries.GetTenantByID(ctx, id)
}
