package auth

import (
	"bytes"
	"cheche-sms-api/dto"
	libauth "cheche-sms-api/pkg/auth"
	"cheche-sms-api/repository"
	"cheche-sms-api/utils"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Service struct {
	config *utils.Config
	client *http.Client
	repo   repository.Tenant
}

func NewService(cfg *utils.Config, repo repository.Tenant) *Service {
	return &Service{
		config: cfg,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		repo: repo,
	}
}

// SignUp calls the external Auth Service to create a new user (password-based)
func (s *Service) SignUp(ctx context.Context, req *dto.AuthSignupRequest) (*dto.AuthSignupResponse, error) {
	url := fmt.Sprintf("%s/users/signup/password", s.config.AuthAPIURL)

	// Add service_id as query parameter if configured
	if s.config.ServiceID != "" {
		url = fmt.Sprintf("%s?service_id=%s", url, s.config.ServiceID)
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("User-Agent", "CheChe-SMS-API/1.0")
	httpReq.Header.Set("Connection", "close")
	if s.config.AppAuthToken != "" {
		httpReq.Header.Set("Authorization", s.config.AppAuthToken)
	}

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to call auth service: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		var errResp dto.AuthErrorResponse
		if err := json.Unmarshal(respBody, &errResp); err == nil && errResp.Error != "" {
			return nil, fmt.Errorf("auth service error: %s", errResp.Error)
		}
		return nil, fmt.Errorf("auth service returned status %d: %s", resp.StatusCode, string(respBody))
	}

	// Parse the full response from Auth API
	// The response includes: message, user_id (as string), and a full user object
	var signupResp dto.AuthSignupResponse
	if err := json.Unmarshal(respBody, &signupResp); err != nil {
		return nil, fmt.Errorf("failed to parse signup response: %w", err)
	}

	// Extract user ID - try from user_id field first, then from user.id
	var userID uuid.UUID
	if signupResp.UserID != "" {
		parsed, err := uuid.Parse(signupResp.UserID)
		if err != nil {
			return nil, fmt.Errorf("failed to parse user_id: %w", err)
		}
		userID = parsed
	} else if signupResp.User.ID != nil {
		userID = *signupResp.User.ID
	} else {
		return nil, fmt.Errorf("no user ID found in signup response")
	}

	// Return the complete response with the parsed UUID
	signupResp.UserID = userID.String()
	return &signupResp, nil
}

// GetUserByMobile checks if a user exists by mobile number
func (s *Service) GetUserByMobile(ctx context.Context, mobile string) (*dto.AuthUserResponse, error) {
	// Encode mobile parameter
	// Mobile numbers often contain '+', which must be encoded as %2B
	// But standard api values usually don't need double encoding if client handles it?
	// net/url Values Encode does it.

	// Doing manual construction to match user request style or standard
	// "get-user-by-mobile-api-key?mobile=%2B..."
	// We'll use URL builder.

	reqURL := fmt.Sprintf("%s/users/get-user-by-mobile-api-key", s.config.AuthAPIURL)

	httpReq, err := http.NewRequestWithContext(ctx, "GET", reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	q := httpReq.URL.Query()
	q.Add("mobile", mobile)
	httpReq.URL.RawQuery = q.Encode()

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("User-Agent", "CheChe-SMS-API/1.0")
	httpReq.Header.Set("Connection", "close")

	// User requested X-API-Key header
	// We assume s.config.AppAuthToken holds the API key logic or value
	if s.config.AppAuthToken != "" {
		httpReq.Header.Set("X-API-Key", s.config.AppAuthToken)
	}

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to call auth service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil // User not found
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("auth service returned status %d: %s", resp.StatusCode, string(respBody))
	}

	// Parse User
	var user dto.AuthUserResponse
	if err := json.Unmarshal(respBody, &user); err != nil {
		return nil, fmt.Errorf("failed to parse user response: %w", err)
	}

	return &user, nil
}

// Login calls the external Auth Service to sign in
func (s *Service) Login(ctx context.Context, req *dto.AuthSigninRequest) (*dto.AuthSigninResponse, error) {
	url := fmt.Sprintf("%s/users/signin/password", s.config.AuthAPIURL)

	body, err := json.Marshal(req)
	// ... (rest unchanged until logging part)

	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("User-Agent", "CheChe-SMS-API/1.0")
	httpReq.Header.Set("Connection", "close")

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to call auth service: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errResp dto.AuthErrorResponse
		if err := json.Unmarshal(respBody, &errResp); err == nil && errResp.Error != "" {
			return nil, fmt.Errorf("auth service error: %s", errResp.Error)
		}
		return nil, fmt.Errorf("auth service returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var loginResp dto.AuthSigninResponse
	if err := json.Unmarshal(respBody, &loginResp); err != nil {
		return nil, fmt.Errorf("failed to parse login response: %w", err)
	}

	// Token Enrichment Logic
	var userIDStr string
	if loginResp.UserID != "" {
		userIDStr = loginResp.UserID
	} else {
		// Fallback: Try to extract UserID from access_token (unverified decode if needed, or assume verified if shared secret)
		// For now, assuming UserID is in response or we can parse it.
		// If explicit UserID is missing, we try to parse the token.
		// Note: utils.ParseToken uses local secret. If upstream uses different secret, this fail.
		// We'll attempt a simple unverified parse for "sub" claim if needed.
		parser := jwt.Parser{}
		token, _, err := parser.ParseUnverified(loginResp.AccessToken, jwt.MapClaims{})
		if err == nil {
			if claims, ok := token.Claims.(jwt.MapClaims); ok {
				if sub, ok := claims["user_id"].(string); ok {
					userIDStr = sub
				} else if sub, ok := claims["sub"].(string); ok {
					userIDStr = sub
				}
			}
		}
	}

	if userIDStr == "" {
		// Cannot proceed without UserID
		// Log warning but return original response? Or fail?
		// User requested enrichment, so we should probably fail or return original.
		return &loginResp, nil
	}

	authUserID, err := uuid.Parse(userIDStr)
	if err != nil {
		return &loginResp, nil // return original if invalid UUID
	}

	// Lookup Local User Account
	// The UserID from Auth Service is different from Local UserAccount ID
	userAccount, err := s.repo.GetUserAccountByAuthUserID(ctx, utils.UuidToNull(authUserID))
	if err != nil {
		// User might not be synced locally yet
		return &loginResp, nil
	}

	// Fetch Roles using Local User ID
	roles, err := s.repo.GetUserRolesByUserID(ctx, utils.UuidToNull(userAccount.ID))
	if err != nil {
		return &loginResp, nil
	}

	if len(roles) > 0 {
		// Enrichment Logic
		// Enrich Token
		// Use the first role found (Primary role)
		role := roles[0]

		// Parse the original access token to get user details
		// We use ParseUnverified because the upstream auth service uses a different private key
		// than what we have configured, so ValidateToken would fail on signature check.
		parser := jwt.Parser{}
		upstreamClaims := jwt.MapClaims{}
		_, _, err := parser.ParseUnverified(loginResp.AccessToken, upstreamClaims)
		if err != nil {
			fmt.Printf("Warning: Failed to parse upstream token: %v\n", err)
			return &loginResp, nil
		}

		mobile, _ := upstreamClaims["mobile"].(string)
		firstname, _ := upstreamClaims["firstname"].(string)
		middlename, _ := upstreamClaims["middlename"].(string)
		lastname, _ := upstreamClaims["lastname"].(string)

		// Extract service_ids if present (assuming array of strings or UUIDs in JSON)
		var serviceIDs []uuid.UUID
		if sids, ok := upstreamClaims["service_ids"].([]interface{}); ok {
			for _, sid := range sids {
				if sidStr, ok := sid.(string); ok {
					if parsed, err := uuid.Parse(sidStr); err == nil {
						serviceIDs = append(serviceIDs, parsed)
					}
				}
			}
		}

		tenantID := uuid.Nil
		if role.TenantID.Valid {
			tenantID = role.TenantID.UUID
		}
		roleID := uuid.Nil
		if role.RoleID.Valid {
			roleID = role.RoleID.UUID
		}

		log.Println("enriching token")

		newAccessToken, err := libauth.GenerateToken(
			authUserID,
			mobile,
			firstname,
			middlename,
			lastname,
			serviceIDs,
			tenantID,
			roleID,
			libauth.AccessTokenType,
		)

		if err == nil {
			loginResp.AccessToken = newAccessToken

		}
	}

	return &loginResp, nil
}

// SendOTP triggers an OTP to be sent to the given mobile number
func (s *Service) SendOTP(ctx context.Context, mobile string) error {
	url := fmt.Sprintf("%s/users/send-otp", s.config.AuthAPIURL)

	req := dto.SendOTPRequest{
		Mobile: mobile,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("User-Agent", "CheChe-SMS-API/1.0")
	httpReq.Header.Set("Connection", "close")
	if s.config.AppAuthToken != "" {
		httpReq.Header.Set("Authorization", s.config.AppAuthToken)
	}

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("failed to call auth service: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	fmt.Printf("DEBUG: SendOTP Response Status: %d, Body: %s\n", resp.StatusCode, string(respBody))

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("auth service returned status %d: %s", resp.StatusCode, string(respBody))
	}

	return nil
}

// VerifyOTP verifies the OTP for the given mobile number
func (s *Service) VerifyOTP(ctx context.Context, mobile, otp string) error {
	url := fmt.Sprintf("%s/users/verify-otp", s.config.AuthAPIURL)

	req := dto.VerifyOTPRequest{
		Mobile: mobile,
		OTP:    otp,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("User-Agent", "CheChe-SMS-API/1.0")
	httpReq.Header.Set("Connection", "close")
	if s.config.AppAuthToken != "" {
		httpReq.Header.Set("Authorization", s.config.AppAuthToken)
	}

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("failed to call auth service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("auth service returned status %d: %s", resp.StatusCode, string(respBody))
	}

	return nil
}
