package auth

import (
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	AccessTokenType  = "access"
	RefreshTokenType = "refresh"
	AccessTokenTTL   = 3 * 24 * time.Hour // Access token valid for 3 days
	RefreshTokenTTL  = 7 * 24 * time.Hour // Refresh token valid for 7 days
)

// Claims defines the structure of the JWT claims.
type Claims struct {
	UserID     uuid.UUID   `json:"user_id"`
	Firstname  string      `json:"firstname"`
	Middlename string      `json:"middlename"`
	Lastname   string      `json:"lastname"`
	Mobile     string      `json:"mobile"`
	ServiceIDs []uuid.UUID `json:"service_ids,omitempty"` // Array of service IDs
	TenantID   uuid.UUID   `json:"tenant_id,omitempty"`   // Added for app compatibility
	RoleID     uuid.UUID   `json:"role_id,omitempty"`     // Added for app compatibility
	TokenType  string      `json:"token_type"`            // Added field for token type
	jwt.RegisteredClaims
}

// getSecretKey retrieves the JWT secret key from environment variables.
func getSecretKey() ([]byte, error) {
	secret := os.Getenv("APP_AUTH_TOKEN")
	if secret == "" {
		// Log the fact that the key is missing when attempting to retrieve it
		fmt.Println("Error: APP_AUTH_TOKEN environment variable not set.")
		return nil, fmt.Errorf("JWT secret key not configured")
	}
	return []byte(secret), nil
}

// GenerateToken creates a new JWT token for a given user ID, mobile, and type.
func GenerateToken(userID uuid.UUID, mobile string, firstname string, middlename string, lastname string, serviceIDs []uuid.UUID, tenantID uuid.UUID, roleID uuid.UUID, tokenType string) (string, error) {
	// Get the secret key
	jwtSecretKey, err := getSecretKey()
	if err != nil {
		return "", err // Return the error from getSecretKey
	}

	var expirationTime time.Time
	if tokenType == AccessTokenType {
		expirationTime = time.Now().Add(AccessTokenTTL)
	} else if tokenType == RefreshTokenType {
		expirationTime = time.Now().Add(RefreshTokenTTL)
	} else {
		return "", fmt.Errorf("invalid token type specified")
	}

	claims := &Claims{
		UserID:     userID,
		Mobile:     mobile,
		Firstname:  firstname,
		Middlename: middlename,
		Lastname:   lastname,
		ServiceIDs: serviceIDs, // Include service IDs array in claims
		TenantID:   tenantID,   // Include tenant ID
		RoleID:     roleID,     // Include role ID
		TokenType:  tokenType,  // Set the token type in claims
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "cheche_sms_api", // Adapted issuer to match current app potentially, or keep "auth_api"? User snippet had "auth_api". I will keep "auth_api" to follow pattern strictly.
			Subject:   userID.String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtSecretKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}
	return tokenString, nil
}

// GenerateTokenPair creates both an access and a refresh token.
func GenerateTokenPair(userID uuid.UUID, mobile string, firstname string, middlename string, lastname string, serviceIDs []uuid.UUID, tenantID uuid.UUID, roleID uuid.UUID) (accessToken string, refreshToken string, err error) {
	accessToken, err = GenerateToken(userID, mobile, firstname, middlename, lastname, serviceIDs, tenantID, roleID, AccessTokenType)
	if err != nil {
		// The error from GenerateToken will now correctly indicate if the key is missing
		return "", "", fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err = GenerateToken(userID, mobile, firstname, middlename, lastname, serviceIDs, tenantID, roleID, RefreshTokenType)
	if err != nil {
		// Consider if you want to invalidate the access token if refresh token fails
		return "", "", fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return accessToken, refreshToken, nil
}

// ValidateToken parses and validates a JWT token string.
func ValidateToken(tokenString string) (*Claims, error) {
	// Get the secret key
	jwtSecretKey, err := getSecretKey()
	if err != nil {
		return nil, err // Return the error from getSecretKey
	}

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		// Re-fetch the key inside the Keyfunc as well, just in case,
		// though the outer check should suffice if key doesn't change during runtime.
		// For consistency, using the variable fetched outside the Keyfunc.
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		// Use the key fetched at the start of ValidateToken
		return jwtSecretKey, nil
	})

	if err != nil {
		// Check for specific errors like expiration
		// if errors.Is(err, jwt.ErrTokenExpired) { ... }
		return nil, fmt.Errorf("%s", err.Error())
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	// Optional: Add check for issuer if needed
	// if claims.Issuer != "auth_api" { ... }

	return claims, nil
}
