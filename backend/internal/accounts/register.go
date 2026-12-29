package accounts

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"openscum/internal/audit"
	"openscum/internal/auth"
	"openscum/internal/db/sqlc"
)

// The open registration and the initial administrator (spec 027).

// Ready reports whether registrations are confirmed by mail (RF-6).
func (s *Service) Ready() bool { return s.mailCfg().Ready() }

// Confirm prepares the link for a new account to create its password (RF-6).
func (s *Service) Confirm(ctx context.Context, q *sqlc.Queries, u sqlc.User) (func(), error) {
	link, expires, err := s.newLink(ctx, q, u.ID, PurposeInvite, nil, InviteTTL)
	if err != nil {
		return nil, err
	}
	m := message(u.Email, "Confirma tu correo en Kairos",
		"Hola, "+u.Name+":", "Te has registrado en Kairos. Crea tu contraseña desde este enlace, que vale durante 7 días y una sola vez:", link,
		"Si no fuiste tú, ignora este correo: nadie podrá entrar con tu dirección.")
	return func() { s.send(m) }, audit.Record(ctx, q, audit.Entry{Actor: audit.System, Action: "user.invitation_sent", TargetType: "user", TargetID: u.ID.String(),
		After: map[string]any{"kind": "password", "expires_at": expires}})
}

// Reconfirm sends another link to an account still waiting for its password,
// at most MaxResets an hour (RF-7).
func (s *Service) Reconfirm(ctx context.Context, q *sqlc.Queries, email string) (func(), bool, error) {
	u, err := q.GetUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && u.Status != "active" {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("leer usuario: %w", err)
	}
	if _, err := q.PendingInvitation(ctx, u.ID); errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	} else if err != nil {
		return nil, false, fmt.Errorf("leer invitación: %w", err)
	}
	n, err := q.CountRecentRegistrations(ctx, sqlc.CountRecentRegistrationsParams{UserID: u.ID, Since: s.now().Add(-time.Hour)})
	if err != nil {
		return nil, false, fmt.Errorf("contar enlaces: %w", err)
	}
	if n >= MaxResets {
		return func() {}, true, nil
	}
	send, err := s.Confirm(ctx, q, u)
	return send, true, err
}

// AdminLink returns a link to set the password of the initial administrator,
// whose account it creates if needed (RF-10). Only the server's command calls it.
func (s *Service) AdminLink(ctx context.Context) (string, error) {
	cfg := s.authCfg()
	if cfg.BootstrapAdminEmail == "" {
		return "", errors.New("falta la variable de entorno BOOTSTRAP_ADMIN_EMAIL")
	}
	var link string
	err := s.store.InTx(ctx, func(_ pgx.Tx, q *sqlc.Queries) error {
		u, err := q.GetUserByEmail(ctx, cfg.BootstrapAdminEmail)
		if errors.Is(err, pgx.ErrNoRows) {
			name, _, _ := strings.Cut(cfg.BootstrapAdminEmail, "@")
			if u, err = q.CreateUser(ctx, sqlc.CreateUserParams{Name: name, Email: cfg.BootstrapAdminEmail, EmailNormalized: auth.NormalizeEmail(cfg.BootstrapAdminEmail), Status: "active"}); err != nil {
				return fmt.Errorf("crear usuario: %w", err)
			}
			if err := audit.Record(ctx, q, audit.Entry{Actor: audit.System, Action: "user.created", TargetType: "user", TargetID: u.ID.String(),
				After: map[string]string{"name": u.Name, "email": u.Email, "status": u.Status}}); err != nil {
				return err
			}
			if cfg.DefaultRole != "" {
				if err := auth.AddRole(ctx, q, audit.System, u.ID, cfg.DefaultRole, "manual"); err != nil {
					return err
				}
			}
		} else if err != nil {
			return fmt.Errorf("leer usuario: %w", err)
		}
		if u.Status != "active" {
			return errors.New("la cuenta del administrador inicial no está activa")
		}
		var expires time.Time
		if link, expires, err = s.newLink(ctx, q, u.ID, PurposeReset, nil, ResetTTL); err != nil {
			return err
		}
		return audit.Record(ctx, q, audit.Entry{Actor: audit.System, Action: "user.password_link_sent", TargetType: "user", TargetID: u.ID.String(),
			After: map[string]any{"expires_at": expires}})
	})
	return link, err
}
