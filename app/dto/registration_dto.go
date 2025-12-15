package dto

import (
	"time"

	"github.com/google/uuid"
)

type TenantRegisterRequest struct {
	Name            string `json:"name" binding:"required"`
	Domain          string `json:"domain"`
	Type            string `json:"type" binding:"required,oneof=Individual Business Enterprise"`
	AdminUsername   string `json:"admin_username" binding:"required,min=4"`
	AdminPassword   string `json:"admin_password" binding:"required,min=8"`
	AdminFirstName  string `json:"admin_first_name" binding:"required"`
	AdminLastName   string `json:"admin_last_name" binding:"required"`
	AdminEmail      string `json:"admin_email" binding:"required,email"`
	AdminPhoneNumber string `json:"admin_phone_number" binding:"required"`
}

type TenantRegisterResponse struct {
	TenantID   uuid.UUID `json:"tenant_id"`
	UserID     uuid.UUID `json:"user_id"`
	TenantName string    `json:"tenant_name"`
	Username   string    `json:"username"`
	Email      string    `json:"email"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}
