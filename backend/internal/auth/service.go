package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"openscum/internal/apperr"
	"openscum/internal/audit"
	"openscum/internal/authz"
	"openscum/internal/config"
	"openscum/internal/db"
	"openscum/internal/db/sqlc"
)

// NormalizeEmail compares emails ignoring case and outer spaces (RF-10).
func NormalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

// IsUniqueViolation reports a duplicate key error.
func IsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

type Service struct {
	cfg     func() config.AuthConfig // the settings of the system in force (spec 015)
	store   *db.Store
	loader  *PrincipalLoader
	hasher  *Hasher
	limiter *RateLimiter
	// registers limits the open registration (spec 027, RF-5).
	registers *RateLimiter
	confirmer Confirmer
	logger    *slog.Logger
}

// Confirmer proves by mail that the address of a registration belongs to who
// registers: it prepares, in the transaction, the link to create the password
// and returns how to send it afterwards (spec 027, RF-6, RF-7).
type Confirmer interface {
	Ready() bool
	Confirm(ctx context.Context, q *sqlc.Queries, u sqlc.User) (send func(), err error)
	// Reconfirm is for an address already registered; false when its account
	// is not waiting for a password.
	Reconfirm(ctx context.Context, q *sqlc.Queries, email string) (send func(), pending bool, err error)
}

// SetConfirmer plugs in the mail of the registrations.
func (s *Service) SetConfirmer(c Confirmer) { s.confirmer = c }

// RegistersByMail reports whether registering ends in the mailbox (spec 027, RF-6).
func (s *Service) RegistersByMail() bool { return s.confirmer != nil && s.confirmer.Ready() }

func NewService(cfg func() config.AuthConfig, store *db.Store, loader *PrincipalLoader, hasher *Hasher, limiter *RateLimiter, logger *slog.Logger) *Service {
	return &Service{cfg: cfg, store: store, loader: loader, hasher: hasher, limiter: limiter, registers: newRegisterLimiter(), logger: logger}
}

// Login checks a local email and password (RF-7 to RF-10, RF-46). With only
// SSO, the initial administrator keeps a way in (spec 015, RF-19 to RF-22).
func (s *Service) Login(ctx context.Context, email, password, ip string) (uuid.UUID, error) {
	cfg := s.cfg()
	email = NormalizeEmail(email)
	emergency := !cfg.LocalEnabled()
	if emergency && (cfg.BootstrapAdminEmail == "" || email != cfg.BootstrapAdminEmail) {
		return uuid.Nil, errLocalAuthDisabled
	}
	keys := []string{emailKey(email), ipKey(ip)}
	done, ok := s.limiter.Begin(keys...)
	if !ok {
		return uuid.Nil, errTooManyAttempts
	}
	failed := false
	defer func() { done(failed) }()

	u, hash, err := s.credentials(ctx, email)
	if err != nil {
		return uuid.Nil, err
	}
	// Verify runs even for unknown emails so both failures look the same (RF-8).
	if !s.hasher.Verify(password, hash) {
		failed = true
		return uuid.Nil, errInvalidCredentials
	}
	s.limiter.Reset(emailKey(email))

	if u.Status != "active" {
		return uuid.Nil, apperr.ErrAccountInactive
	}
	if err := s.store.InTx(ctx, func(_ pgx.Tx, q *sqlc.Queries) error {
		if emergency {
			if err := audit.Record(ctx, q, audit.Entry{
				Actor: audit.Actor{ID: &u.ID, Kind: audit.ActorUser}, Action: "auth.emergency_login", TargetType: "user", TargetID: u.ID.String(),
			}); err != nil {
				return err
			}
		}
		return s.ApplyBootstrap(ctx, q, u.ID, u.EmailNormalized)
	}); err != nil {
		return uuid.Nil, err
	}
	return u.ID, nil
}

// credentials returns the user and its password hash; hash is "" when either is missing.
func (s *Service) credentials(ctx context.Context, email string) (sqlc.User, string, error) {
	u, err := s.store.GetUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, "", nil
	}
	if err != nil {
		return u, "", fmt.Errorf("buscar usuario: %w", err)
	}
	cred, err := s.store.GetCredential(ctx, u.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, "", nil
	}
	if err != nil {
		return u, "", fmt.Errorf("buscar credencial: %w", err)
	}
	return u, cred.PasswordHash, nil
}

// Register creates an active user with the default role and no team (RF-11 to
// RF-14). With mail, the account has no password yet and confirm is true: the
// link to create it goes to the address (spec 027, RF-6).
func (s *Service) Register(ctx context.Context, req registerRequest, ip string) (id uuid.UUID, confirm bool, err error) {
	cfg := s.cfg()
	if !cfg.LocalEnabled() {
		return uuid.Nil, false, errLocalAuthDisabled
	}
	if !cfg.RegistrationEnabled {
		return uuid.Nil, false, errRegistrationDisabled
	}
	confirm = s.RegistersByMail()
	email := NormalizeEmail(req.Email)
	if !confirm {
		if err := CheckPasswordLength(req.Password); err != nil {
			return uuid.Nil, false, err
		}
		// Nothing proves here whose address it is (spec 027, RF-9).
		if email == cfg.BootstrapAdminEmail && !isLoopback(cfg.PublicURL) {
			return uuid.Nil, false, errBootstrapReserved
		}
	}
	done, ok := s.registers.Begin(ipKey(ip))
	if !ok {
		return uuid.Nil, false, errTooManyRegistrations
	}
	defer done(true)

	hash := ""
	if !confirm {
		if hash, err = s.hasher.Hash(req.Password); err != nil {
			return uuid.Nil, false, err
		}
	}
	var send func()
	err = s.store.InTx(ctx, func(_ pgx.Tx, q *sqlc.Queries) error {
		if confirm {
			again, pending, err := s.confirmer.Reconfirm(ctx, q, email)
			if err != nil {
				return err
			}
			if pending {
				send = again
				return nil
			}
		}
		u, err := q.CreateUser(ctx, sqlc.CreateUserParams{
			Name: strings.TrimSpace(req.Name), Email: strings.TrimSpace(req.Email),
			EmailNormalized: email, Status: "active",
		})
		if IsUniqueViolation(err) {
			return errEmailConflict
		}
		if err != nil {
			return fmt.Errorf("crear usuario: %w", err)
		}
		id = u.ID
		if err := audit.Record(ctx, q, audit.Entry{
			Actor: audit.Actor{ID: &u.ID, Kind: audit.ActorUser}, Action: "user.registered",
			TargetType: "user", TargetID: u.ID.String(), After: map[string]string{"name": u.Name, "email": u.Email, "status": u.Status},
		}); err != nil {
			return err
		}
		if cfg.DefaultRole != "" {
			if err := AddRole(ctx, q, audit.System, u.ID, cfg.DefaultRole, "manual"); err != nil {
				return err
			}
		}
		if confirm {
			send, err = s.confirmer.Confirm(ctx, q, u)
			return err // the initial administrator gets the role on login (RF-55)
		}
		if err := q.UpsertCredential(ctx, sqlc.UpsertCredentialParams{UserID: u.ID, PasswordHash: hash}); err != nil {
			return fmt.Errorf("guardar credencial: %w", err)
		}
		return s.ApplyBootstrap(ctx, q, u.ID, u.EmailNormalized)
	})
	if err == nil && send != nil {
		send()
	}
	return id, confirm, err
}

// isLoopback reports whether Kairos is opened only from its own machine.
func isLoopback(publicURL string) bool {
	u, err := url.Parse(publicURL)
	if err != nil {
		return false
	}
	ip := net.ParseIP(u.Hostname())
	return u.Hostname() == "localhost" || ip != nil && ip.IsLoopback()
}

// ChangeOwnPassword replaces the user's local password after checking the current one (RF-80, RF-82).
func (s *Service) ChangeOwnPassword(ctx context.Context, p *authz.Principal, current, next string) error {
	if !s.cfg().LocalEnabled() {
		return errLocalAuthDisabled
	}
	if !p.Has(authz.SelfPassword) {
		return apperr.ErrForbidden
	}
	cred, err := s.store.GetCredential(ctx, p.UserID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("buscar credencial: %w", err)
	}
	if !s.hasher.Verify(current, cred.PasswordHash) {
		return errWrongPassword
	}
	if err := CheckPasswordLength(next); err != nil {
		return err
	}
	hash, err := s.hasher.Hash(next)
	if err != nil {
		return err
	}
	return s.store.UpsertCredential(ctx, sqlc.UpsertCredentialParams{UserID: p.UserID, PasswordHash: hash})
}

// ApplyBootstrap makes the bootstrap email an admin while no active admin
// exists (RF-54 to RF-56).
func (s *Service) ApplyBootstrap(ctx context.Context, q *sqlc.Queries, userID uuid.UUID, email string) error {
	if s.cfg().BootstrapAdminEmail == "" || email != s.cfg().BootstrapAdminEmail {
		return nil
	}
	if err := q.LockAdmins(ctx); err != nil {
		return fmt.Errorf("bloquear administradores: %w", err)
	}
	n, err := q.CountActiveAdmins(ctx)
	if err != nil {
		return fmt.Errorf("contar administradores: %w", err)
	}
	if n > 0 {
		return nil
	}
	s.logger.Info("bootstrap: se asigna el rol admin", slog.String("user_id", userID.String()))
	if err := AddRole(ctx, q, audit.System, userID, string(authz.RoleAdmin), "manual"); err != nil {
		return err
	}
	s.loader.Invalidate(userID)
	return nil
}

// AddRole assigns a role with its source and audits it. A manual assignment
// upgrades an IdP one; an IdP assignment never touches a manual one (RF-32).
func AddRole(ctx context.Context, q *sqlc.Queries, actor audit.Actor, userID uuid.UUID, role, source string) error {
	before, err := q.GetUserRole(ctx, sqlc.GetUserRoleParams{UserID: userID, Role: role})
	existed := err == nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("leer rol: %w", err)
	}
	if existed && (before.Source == source || before.Source == "manual") {
		return nil
	}
	if source == "manual" {
		err = q.AddManualRole(ctx, sqlc.AddManualRoleParams{UserID: userID, Role: role})
	} else {
		_, err = q.AddIdpRole(ctx, sqlc.AddIdpRoleParams{UserID: userID, Role: role})
	}
	if err != nil {
		return fmt.Errorf("asignar rol: %w", err)
	}
	var prev any
	if existed {
		prev = map[string]string{"role": role, "source": before.Source}
	}
	return audit.Record(ctx, q, audit.Entry{
		Actor: actor, Action: "user.role_added", TargetType: "user", TargetID: userID.String(),
		Before: prev, After: map[string]string{"role": role, "source": source},
	})
}
