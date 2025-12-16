package auth

import (
	"bytes"
	"cheche-sms-api/dto"
	"cheche-sms-api/utils"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	config *utils.Config
	client *http.Client
}

func NewService(cfg *utils.Config) *Service {
	return &Service{
		config: cfg,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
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
