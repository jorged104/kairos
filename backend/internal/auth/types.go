package auth

import (
	"strings"

	"github.com/google/uuid"

	"openscum/internal/authz"
)

type RoleAssignment struct {
	Role   string `json:"role"`
	Source string `json:"source"`
}

type TeamAssignment struct {
	ID     uuid.UUID `json:"id"`
	Name   string    `json:"name"`
	Source string    `json:"source"`
}

// MeResponse is the session user's own view (RF-50).
type MeResponse struct {
	ID          uuid.UUID          `json:"id"`
	Name        string             `json:"name"`
	Email       string             `json:"email"`
	Status      string             `json:"status"`
	AuthMethod  string             `json:"auth_method"`
	HasPassword bool               `json:"has_password"`
	Roles       []RoleAssignment   `json:"roles"`
	Teams       []TeamAssignment   `json:"teams"`
	Permissions []authz.Permission `json:"permissions"`
	// SeesObjectives offers the objectives in the navigation (spec 026, RF-5).
	SeesObjectives bool `json:"sees_objectives"`
	// ThemeMode is light, dark or system (spec 015, RF-48 to RF-50).
	ThemeMode string `json:"theme_mode"`
}

// ConfigResponse tells the login screen which methods are enabled (RF-6, RF-12).
type ConfigResponse struct {
	LocalEnabled        bool `json:"local_enabled"`
	OIDCEnabled         bool `json:"oidc_enabled"`
	RegistrationEnabled bool `json:"registration_enabled"`
	// RegistrationByMail: registering asks for no password, it is created from
	// the link sent to the address (spec 027, RF-6).
	RegistrationByMail bool `json:"registration_by_mail"`
	// EmergencyEnabled offers the initial administrator's password form while
	// only SSO is on (spec 015, RF-20).
	EmergencyEnabled bool `json:"emergency_enabled"`
	// Theme is the appearance of the system, also for the login (spec 015, RF-45).
	Theme any `json:"theme"`
}

type preferencesRequest struct {
	ThemeMode string `json:"theme_mode" validate:"oneof=light dark system"`
}

type loginRequest struct {
	Email    string `json:"email" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type registerRequest struct {
	Name     string `json:"name" validate:"required,max=200"`
	Email    string `json:"email" validate:"required,email,max=320"`
	Password string `json:"password"`
}

func (r *registerRequest) Normalize() {
	r.Name = strings.TrimSpace(r.Name)
	r.Email = strings.TrimSpace(r.Email)
}

// registerResponse answers a registration that goes on in the mailbox.
type registerResponse struct {
	ConfirmByMail bool `json:"confirm_by_mail"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password"`
}

type logoutResponse struct {
	RedirectURL string `json:"redirect_url"`
}
