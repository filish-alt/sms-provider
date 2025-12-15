package registration

import (
	"cheche-sms-api/db"
	"cheche-sms-api/dto"
	"cheche-sms-api/modules"
	"cheche-sms-api/repository"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

type Service struct {
	repo repository.Registration
}

func NewService(repo repository.Registration) modules.Registration {
	return &Service{repo: repo}
}

func (s *Service) RegisterTenant(ctx context.Context, req *dto.TenantRegisterRequest) (*dto.TenantRegisterResponse, error) {
	// 1. Check if tenant exists
	_, err := s.repo.GetTenantByName(ctx, req.Name)
	if err == nil {
		return nil, fmt.Errorf("tenant with name %s already exists", req.Name)
	}

	// 2. Check if user exists
	_, err = s.repo.GetUserByUsername(ctx, req.AdminUsername)
	if err == nil {
		return nil, fmt.Errorf("username %s already taken", req.AdminUsername)
	}

	emailPtr := &req.AdminEmail
	_, err = s.repo.GetUserByEmail(ctx, emailPtr)
	if err == nil {
		return nil, fmt.Errorf("email %s already registered", req.AdminEmail)
	}

	// 3. Create Tenant
	tenantParams := db.CreateTenantParams{
		Name:   req.Name,
		Domain: &req.Domain,
		Type:   &req.Type,
	}
	tenant, err := s.repo.CreateTenant(ctx, tenantParams)
	if err != nil {
		return nil, fmt.Errorf("failed to create tenant: %w", err)
	}

	// 4. Create Admin User
	hashedPassword := hashPassword(req.AdminPassword)
	userParams := db.CreateUserParams{
		TenantID:     tenant.ID,
		Username:     req.AdminUsername,
		PasswordHash: &hashedPassword,
		FirstName:    &req.AdminFirstName,
		LastName:     &req.AdminLastName,
		PhoneNumber:  &req.AdminPhoneNumber,
		Email:        &req.AdminEmail,
	}

	user, err := s.repo.CreateUser(ctx, userParams)
	if err != nil {
		return nil, fmt.Errorf("failed to create admin user: %w", err)
	}

	return &dto.TenantRegisterResponse{
		TenantID:   tenant.ID,
		UserID:     user.ID,
		TenantName: tenant.Name,
		Username:   user.Username,
		Email:      *user.Email,
		Status:     string(tenant.Status),
		CreatedAt:  tenant.CreatedAt,
	}, nil
}

func hashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:])
}

