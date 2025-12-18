package tenant

import (
	"cheche-sms-api/db"
	"cheche-sms-api/repository"
	"cheche-sms-api/utils"
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type tenantRepository struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

func NewTenantRepository() repository.Tenant {
	return &tenantRepository{
		queries: db.New(utils.DB),
		pool:    utils.DB,
	}
}

func (r *tenantRepository) CreateTenant(ctx context.Context, params db.CreateTenantParams) (db.Tenant, error) {
	return r.queries.CreateTenant(ctx, params)
}

func (r *tenantRepository) CreateUser(ctx context.Context, params db.CreateUserParams) (db.UserAccount, error) {
	return r.queries.CreateUser(ctx, params)
}

func (r *tenantRepository) RegisterCompanyAndAdmin(ctx context.Context, tenantParams db.CreateTenantParams, userParams db.CreateUserParams) (*db.Tenant, *db.UserAccount, *db.Role, *db.UserRole, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	defer tx.Rollback(ctx)

	qtx := r.queries.WithTx(tx)

	// 1. Create Tenant
	tenant, err := qtx.CreateTenant(ctx, tenantParams)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	// 2. Create User
	userParams.TenantID = utils.UuidToNull(tenant.ID)
	user, err := qtx.CreateUser(ctx, userParams)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	// 3. Create Admin Role for this tenant
	description := "Administrator role with full permissions"
	role, err := qtx.CreateRole(ctx, db.CreateRoleParams{
		ID:          uuid.New(),
		TenantID:   utils.UuidToNull(tenant.ID),
		Name:        "admin",
		Description: &description,
		CreatedAt:   tenant.CreatedAt,
		CreatedBy:   utils.UuidToNull(user.ID), // Set to the newly created local user ID
	})
	if err != nil {
		return nil, nil, nil, nil, err
	}

	// 4. Assign Admin Role to User
	userRole, err := qtx.CreateUserRole(ctx, db.CreateUserRoleParams{
		ID:        uuid.New(),
		UserID:    utils.UuidToNull(user.ID), // Fix: Use local User ID (PK) to satisfy FK constraint
		RoleID:    utils.UuidToNull(role.ID),
		CreatedAt: tenant.CreatedAt,
		CreatedBy: utils.UuidToNull(user.ID),
	})
	if err != nil {
		return nil, nil, nil, nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, nil, nil, err
	}

	return &tenant, &user, &role, &userRole, nil
}

func (r *tenantRepository) GetTenantByName(ctx context.Context, name string) (db.Tenant, error) {
	return r.queries.GetTenantByName(ctx, name)
}

func (r *tenantRepository) GetTenantByID(ctx context.Context, id uuid.UUID) (db.Tenant, error) {
	return r.queries.GetTenantByID(ctx, id)
}

func (r *tenantRepository) GetUserRolesByUserID(ctx context.Context, userID uuid.NullUUID) ([]db.GetUserRolesByUserIDRow, error) {
	return r.queries.GetUserRolesByUserID(ctx, userID)
}

func (r *tenantRepository) GetUserAccountByAuthUserID(ctx context.Context, authUserID uuid.NullUUID) (*db.UserAccount, error) {
	query := `SELECT id, tenant_id, user_id FROM user_accounts WHERE user_id = $1 LIMIT 1`
	row := r.pool.QueryRow(ctx, query, authUserID)
	var i db.UserAccount
	err := row.Scan(
		&i.ID,
		&i.TenantID,
		&i.UserID,
	)
	if err != nil {
		return nil, err
	}
	return &i, nil
}
