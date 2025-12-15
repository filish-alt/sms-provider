package registration

import (
	"cheche-sms-api/db"
	"cheche-sms-api/dto"
	"cheche-sms-api/modules"
	"cheche-sms-api/modules/auth"
	"cheche-sms-api/repository"
	"context"
	"fmt"

	"github.com/google/uuid"
)

type Service struct {
	repo    repository.Registration
	authSvc *auth.Service
}

func NewService(repo repository.Registration, authSvc *auth.Service) modules.Registration {
	return &Service{
		repo:    repo,
		authSvc: authSvc,
	}
}

func (s *Service) RegisterCompany(ctx context.Context, req *dto.RegisterCompanyAndAdminRequest) (*dto.RegisterCompanyAndAdminResponse, error) {
	// 1. Check if company (tenant) exists
	_, err := s.repo.GetTenantByName(ctx, req.CompanyName)
	if err == nil {
		return nil, fmt.Errorf("company with name %s already exists", req.CompanyName)
	}

	// 2. Create or Link Admin User in External Auth Service
	var authUserID uuid.UUID
	existingUser, err := s.authSvc.GetUserByMobile(ctx, req.AdminPhoneNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to check for existing user: %w", err)
	}

	if existingUser == nil {
		// User does not exist, create new one
		authReq := &dto.AuthSignupRequest{
			FirstName:  req.AdminFirstName,
			MiddleName: req.AdminMiddleName,
			LastName:   req.AdminLastName,
			Mobile:     req.AdminPhoneNumber,
			Password:   req.AdminPassword,
			Email:      req.AdminEmail,
		}
		signupResp, err := s.authSvc.SignUp(ctx, authReq)
		if err != nil {
			return nil, fmt.Errorf("failed to create user in auth service: %w", err)
		}
		// Parse the user ID string to UUID
		parsedID, err := uuid.Parse(signupResp.UserID)
		if err != nil {
			return nil, fmt.Errorf("failed to parse user ID from auth service: %w", err)
		}
		authUserID = parsedID
	} else {
		// User exists, we proceed to link them to this new tenant locally.
		// The user is now in a nested field
		if existingUser.User.ID != nil {
			authUserID = *existingUser.User.ID
		} else {
			return nil, fmt.Errorf("existing user has no ID")
		}
	}

	// 3. Create Company and Local User Reference Transactionally
	tenantParams := db.CreateTenantParams{
		Name:   req.CompanyName,
		Domain: &req.Domain,
		Type:   &req.CompanyType,
	}

	userParams := db.CreateUserParams{
		UserID: authUserID,
	}

	tenant, _, err := s.repo.CreateCompanyWithUser(ctx, tenantParams, userParams)
	if err != nil {
		return nil, fmt.Errorf("failed to create company and admin user reference locally: %w", err)
	}

	return &dto.RegisterCompanyAndAdminResponse{
		TenantID:    tenant.ID,
		UserID:      authUserID,
		CompanyName: tenant.Name,
		Username:    req.AdminUsername, // Note: We might want to use the auth service internal username if available, but for now echoing request
		Email:       req.AdminEmail,
		Status:      string(tenant.Status),
		CreatedAt:   tenant.CreatedAt, // db.Timestamp to time.Time
	}, nil
}
