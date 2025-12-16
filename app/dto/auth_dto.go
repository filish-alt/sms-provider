package dto

import "github.com/google/uuid"

// AuthSignupRequest represents the payload for creating a user in the Auth Service
type AuthSignupRequest struct {
	FirstName  string `json:"firstname" binding:"required"`
	MiddleName string `json:"middlename"`
	LastName   string `json:"lastname" binding:"required"`
	Mobile     string `json:"mobile" binding:"required"` // E.164 format
	Password   string `json:"password" binding:"required,min=8"`
	Email      string `json:"email,omitempty"`
}

// AuthSignupResponse represents the response when a user is created
type AuthSignupResponse struct {
	Message string         `json:"message"`
	UserID  string         `json:"user_id"` // String format to handle various UUID formats
	User    AuthUserDetail `json:"user"`
}

// AuthUserDetail represents the detailed user object in signup/get responses
type AuthUserDetail struct {
	ID                  *uuid.UUID `json:"id"`
	Firstname           *string    `json:"firstname"`
	Middlename          *string    `json:"middlename"`
	Lastname            *string    `json:"lastname"`
	MotherName          *string    `json:"mother_name"`
	DateOfBirth         *string    `json:"date_of_birth"`
	Sex                 *string    `json:"sex"`
	Mobile              *string    `json:"mobile"`
	Email               *string    `json:"email"`
	ReferralPhone       *string    `json:"referral_phone"`
	Status              *string    `json:"status"`
	Address             *string    `json:"address"`
	AvatarUrl           *string    `json:"avatar_url"`
	CreatedAt           *string    `json:"created_at"`
	UpdatedAt           *string    `json:"updated_at"`
	FailedLoginAttempts int        `json:"failed_login_attempts"`
	LastFailedAttempt   *string    `json:"last_failed_attempt"`
	LockedOutUntil      *string    `json:"locked_out_until"`
}

// AuthSigninRequest represents the login payload
type AuthSigninRequest struct {
	Mobile   string `json:"mobile" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// AuthSigninResponse represents the tokens returned by Auth Service
type AuthSigninResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	Message      string `json:"message"`
	UserID       string `json:"user_id,omitempty"` // Sometimes returned, or extracted from token
}

// AuthErrorResponse represents the standard error format from Auth Service
type AuthErrorResponse struct {
	Error string `json:"error"`
}

// AuthUserResponse represents a user returned by GetUserByMobile
type AuthUserResponse struct {
	User AuthUserDetail `json:"user"`
}

// SendOTPRequest represents the payload for sending an OTP
type SendOTPRequest struct {
	Mobile string `json:"mobile" binding:"required"`
}

// VerifyOTPRequest represents the payload for verifying an OTP
type VerifyOTPRequest struct {
	Mobile string `json:"mobile" binding:"required"`
	OTP    string `json:"otp" binding:"required"`
}

// VerifyOTPResponse represents the response after successful OTP verification
type VerifyOTPResponse struct {
	Message string `json:"message"`
}
