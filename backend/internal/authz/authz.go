// Package authz holds the roles, the permissions and the single place where
// they are mapped to each other (RF-57 to RF-60). Endpoints check permissions,
// never role names.
package authz

import (
	"context"
	"slices"

	"github.com/google/uuid"
)

type Role string

const (
	RoleAdmin Role = "admin"
	// RoleDirector sees the whole organization and does not administer it
	// (spec 023, RF-6 to RF-9).
	RoleDirector Role = "director"
	RoleLead     Role = "lead"
	RoleMember   Role = "member"
	RoleViewer   Role = "viewer"
)

// Roles lists every role in descending priority (RF-57).
var Roles = []Role{RoleAdmin, RoleDirector, RoleLead, RoleMember, RoleViewer}

// ParseRole validates a role name.
func ParseRole(s string) (Role, bool) {
	r := Role(s)
	return r, slices.Contains(Roles, r)
}

// TopRole returns the highest-priority role, or "" when there is none.
func TopRole(roles []Role) Role {
	for _, r := range Roles {
		if slices.Contains(roles, r) {
			return r
		}
	}
	return ""
}

type Permission string

// Permissions ending in "all" apply to every user; those ending in "team" only
// to users in the actor's lead scope (see Principal.InTeamScope).
const (
	DirectoryRead     Permission = "directory:read"
	UsersReadFullAll  Permission = "users:read_full:all"
	UsersReadFullTeam Permission = "users:read_full:team"
	UsersCreateAll    Permission = "users:create:all"
	UsersCreateTeam   Permission = "users:create:team"
	UsersUpdateAll    Permission = "users:update:all"
	UsersUpdateTeam   Permission = "users:update:team"
	UsersStatusAll    Permission = "users:status:all"
	UsersStatusTeam   Permission = "users:status:team"
	UsersOffboard     Permission = "users:offboard"
	RolesAssignAll    Permission = "roles:assign:all"
	// RolesAssignBasic allows member and viewer only, inside the team scope.
	RolesAssignBasic  Permission = "roles:assign:basic"
	TeamMembersAll    Permission = "teams:members:all"
	TeamMembersTeam   Permission = "teams:members:team"
	TeamsManage       Permission = "teams:manage"
	AttributesManage  Permission = "attributes:manage"
	IdpMappingsManage Permission = "idp_mappings:manage"
	PasswordsSet      Permission = "passwords:set"
	AuditRead         Permission = "audit:read"
	SelfPassword      Permission = "self:password"

	// Spec 004. ":team" = projects or objectives whose team is in the lead
	// scope; ":owner" = the project or objective owner; ":participant" = see
	// Principal.IsParticipant.
	WorkRead                  Permission = "work:read"
	WorkComment               Permission = "work:comment" // spec 006: everyone but viewers (RF-23)
	TemplatesUse              Permission = "templates:use"
	TemplatesManage           Permission = "templates:manage"
	CatalogManage             Permission = "catalog:manage"
	ProjectsCreateAll         Permission = "projects:create:all"
	ProjectsCreateTeam        Permission = "projects:create:team"
	ProjectsManageAll         Permission = "projects:manage:all"
	ProjectsManageTeam        Permission = "projects:manage:team"
	ProjectsManageOwner       Permission = "projects:manage:owner"
	WorkItemsWriteAll         Permission = "workitems:write:all"
	WorkItemsWriteTeam        Permission = "workitems:write:team"
	WorkItemsWriteParticipant Permission = "workitems:write:participant"
	WorkItemsDeleteOwn        Permission = "workitems:delete:own"
	ObjectivesReadAll         Permission = "objectives:read:all" // spec 026: every objective
	ObjectivesCreateAll       Permission = "objectives:create:all"
	ObjectivesCreateTeam      Permission = "objectives:create:team"
	ObjectivesManageAll       Permission = "objectives:manage:all"
	ObjectivesManageTeam      Permission = "objectives:manage:team"
	ObjectivesManageOwner     Permission = "objectives:manage:owner"
	PortfolioManage           Permission = "portfolio:manage"    // spec 010: programs and their weights
	ProjectViewsShare         Permission = "project_views:share" // spec 012: views of the project list for everybody
	GamificationManage        Permission = "gamification:manage" // spec 014: point values, levels, adjustments
	SystemManage              Permission = "system:manage"       // spec 015: access, SSO, storage, appearance
	// Spec 013, change of 2026-11-06: see another person's panel, read only.
	DashboardOthersAll  Permission = "dashboard:others:all"
	DashboardOthersTeam Permission = "dashboard:others:team"
	// Spec 022: work items without a project, for oneself, for the people and
	// teams one leads, or for anybody and any team.
	LooseCreateOwn  Permission = "loose:create:own"
	LooseAssignTeam Permission = "loose:assign:team"
	LooseAssignAll  Permission = "loose:assign:all"
	// Spec 023: which projects one sees (see Principal.SeesProject), Portafolio
	// and Seguimiento, and skipping the workflow of a type.
	ProjectsReadAll  Permission = "projects:read:all"
	ProjectsReadTeam Permission = "projects:read:team"
	OversightView    Permission = "oversight:view"
	WorkflowOverride Permission = "workflow:override"
)

// rolePermissions is the permission matrix of specs 003 and 004.
var rolePermissions = map[Role][]Permission{
	RoleAdmin: {
		DirectoryRead, UsersReadFullAll, UsersCreateAll, UsersUpdateAll, UsersStatusAll,
		UsersOffboard, RolesAssignAll, TeamMembersAll, TeamsManage, AttributesManage,
		IdpMappingsManage, PasswordsSet, AuditRead, SelfPassword,
		WorkRead, WorkComment, TemplatesUse, TemplatesManage, CatalogManage, ProjectsCreateAll,
		ProjectsManageAll, WorkItemsWriteAll, ObjectivesReadAll, ObjectivesCreateAll, ObjectivesManageAll, PortfolioManage, ProjectViewsShare,
		GamificationManage, SystemManage, DashboardOthersAll, LooseCreateOwn, LooseAssignAll,
		ProjectsReadAll, OversightView, WorkflowOverride,
	},
	RoleDirector: {
		DirectoryRead, SelfPassword,
		WorkRead, WorkComment, TemplatesUse, ProjectsManageOwner, ProjectViewsShare, WorkItemsWriteParticipant, WorkItemsDeleteOwn,
		ObjectivesReadAll, ObjectivesManageOwner, DashboardOthersAll, LooseCreateOwn, ProjectsReadAll, OversightView,
	},
	RoleLead: {
		DirectoryRead, UsersReadFullTeam, UsersCreateTeam, UsersUpdateTeam, UsersStatusTeam,
		RolesAssignBasic, TeamMembersTeam, SelfPassword,
		WorkRead, WorkComment, TemplatesUse, ProjectsCreateTeam, ProjectsManageTeam, ProjectsManageOwner, ProjectViewsShare,
		WorkItemsWriteTeam, WorkItemsWriteParticipant, WorkItemsDeleteOwn,
		ObjectivesReadAll, ObjectivesCreateTeam, ObjectivesManageTeam, ObjectivesManageOwner,
		DashboardOthersTeam, LooseCreateOwn, LooseAssignTeam, ProjectsReadTeam, OversightView,
	},
	RoleMember: {
		DirectoryRead, SelfPassword,
		WorkRead, WorkComment, ProjectsManageOwner, WorkItemsWriteParticipant, WorkItemsDeleteOwn,
		ObjectivesManageOwner, LooseCreateOwn,
	},
	RoleViewer: {DirectoryRead, SelfPassword, WorkRead},
}

// PermissionsFor returns the union of the permissions of the roles (RF-58), sorted.
func PermissionsFor(roles []Role) []Permission {
	var out []Permission
	for _, r := range roles {
		for _, p := range rolePermissions[r] {
			if !slices.Contains(out, p) {
				out = append(out, p)
			}
		}
	}
	slices.Sort(out)
	return out
}

// Principal is the authenticated user as seen by the authorization checks.
type Principal struct {
	UserID      uuid.UUID
	Status      string
	Roles       []Role
	Permissions []Permission
	// ScopeTeams holds the teams the user leads plus all their subteams.
	ScopeTeams map[uuid.UUID]bool
	// ParticipantTeams holds the teams the user belongs to plus all their
	// ancestors: a project of any of them counts the user as participant.
	ParticipantTeams map[uuid.UUID]bool
	// ProjectRoles are the roles given on purpose in projects (spec 008).
	ProjectRoles map[uuid.UUID]ProjectRole
	// Spec 023: the teams the user belongs to, those plus their ancestors and
	// descendants, the projects where they have work items, and every project
	// they see, worked out once when the principal is loaded.
	Teams            map[uuid.UUID]bool
	SeenTeams        map[uuid.UUID]bool
	AssignedProjects map[uuid.UUID]bool
	visible          map[uuid.UUID]bool
	viaChild         map[uuid.UUID]bool // programs seen through a project under them
}

func NewPrincipal(id uuid.UUID, status string, roles []Role, scope []uuid.UUID) *Principal {
	p := &Principal{
		UserID: id, Status: status, Roles: roles, Permissions: PermissionsFor(roles),
		ScopeTeams: map[uuid.UUID]bool{}, ParticipantTeams: map[uuid.UUID]bool{}, ProjectRoles: map[uuid.UUID]ProjectRole{},
		Teams: map[uuid.UUID]bool{}, SeenTeams: map[uuid.UUID]bool{}, AssignedProjects: map[uuid.UUID]bool{}, visible: map[uuid.UUID]bool{}, viaChild: map[uuid.UUID]bool{},
	}
	for _, t := range scope {
		p.ScopeTeams[t] = true
	}
	return p
}

func (p *Principal) Has(perm Permission) bool { return slices.Contains(p.Permissions, perm) }

func (p *Principal) HasRole(r Role) bool { return slices.Contains(p.Roles, r) }

// Target describes the user an operation acts on.
type Target struct {
	UserID  uuid.UUID
	Roles   []Role
	TeamIDs []uuid.UUID
}

// InTeamScope reports whether the target belongs to a team the principal
// leads (directly or through a subteam) and is a member or viewer (RF-63).
func (p *Principal) InTeamScope(t Target) bool {
	if t.UserID == p.UserID {
		return false
	}
	if top := TopRole(t.Roles); top == RoleAdmin || top == RoleDirector || top == RoleLead {
		return false
	}
	for _, id := range t.TeamIDs {
		if p.ScopeTeams[id] {
			return true
		}
	}
	return false
}

// CanActOn checks a pair of all/team permissions against a target.
func (p *Principal) CanActOn(all, team Permission, t Target) bool {
	if p.Has(all) {
		return true
	}
	return team != "" && p.Has(team) && p.InTeamScope(t)
}

// CanReadFull reports whether the principal sees the full profile of the target.
// CanSeeDashboardOf reports whether the principal may see the target's panel:
// their own, anybody's for an admin, and those they lead for a lead (spec 013,
// change of 2026-11-06).
func (p *Principal) CanSeeDashboardOf(t Target) bool {
	return t.UserID == p.UserID || p.CanActOn(DashboardOthersAll, DashboardOthersTeam, t)
}

func (p *Principal) CanReadFull(t Target) bool {
	return t.UserID == p.UserID || p.CanActOn(UsersReadFullAll, UsersReadFullTeam, t)
}

// CanAssignRole checks RF-64 and RF-65 on top of the team scope.
func (p *Principal) CanAssignRole(role Role, t Target) bool {
	if p.Has(RolesAssignAll) {
		return true
	}
	if t.UserID == p.UserID {
		return false
	}
	return p.Has(RolesAssignBasic) && (role == RoleMember || role == RoleViewer) && p.InTeamScope(t)
}

type ctxKey struct{}

func WithPrincipal(ctx context.Context, p *Principal) context.Context {
	return context.WithValue(ctx, ctxKey{}, p)
}

// FromContext returns the principal set by the session middleware, or nil.
func FromContext(ctx context.Context) *Principal {
	p, _ := ctx.Value(ctxKey{}).(*Principal)
	return p
}
