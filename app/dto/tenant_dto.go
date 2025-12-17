package dto

import (
	"time"

	"github.com/google/uuid"
)

type RegisterCompanyAndAdminRequest struct {
	CompanyName      string `json:"company_name" binding:"required"`
	Domain           string `json:"domain"`
	CompanyType      string `json:"company_type" binding:"required,oneof=Individual Business Enterprise Education"`
	AdminUsername    string `json:"admin_username" binding:"required,min=4"`
	AdminPassword    string `json:"admin_password" binding:"required,min=8"`
	AdminFirstName   string `json:"admin_first_name" binding:"required"`
	AdminMiddleName  string `json:"admin_middle_name"`
	AdminLastName    string `json:"admin_last_name" binding:"required"`
	AdminEmail       string `json:"admin_email" binding:"required,email"`
	AdminPhoneNumber string `json:"admin_phone_number" binding:"required"`
}

type RegisterCompanyAndAdminResponse struct {
	TenantID    uuid.UUID `json:"tenant_id"`
	UserID      uuid.UUID `json:"user_id"`
	CompanyName string    `json:"company_name"`
	Username    string    `json:"username"`
	Email       string    `json:"email"`
	Status      string    `json:"status"`
	RoleName    string    `json:"role_name"`
	RoleID      uuid.UUID `json:"role_id"`
	UserRoleID  uuid.UUID `json:"user_role_id"`
	IsNewUser   bool      `json:"is_new_user"`
	Message     string    `json:"message"`
	CreatedAt   time.Time `json:"created_at"`
}
