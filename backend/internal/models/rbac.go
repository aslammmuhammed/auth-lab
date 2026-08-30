package models

// Canonical role names.
const (
	RoleAdmin  = "admin"
	RoleMember = "member"
	RoleViewer = "viewer"
)

// Canonical permission names, in "resource:action" form. Referencing these
// constants everywhere (routes, seeder, checks) means a typo is a compile
// error, not a silently-failing authorization check.
const (
	PermTaskCreate = "task:create"
	PermTaskRead   = "task:read"
	PermTaskUpdate = "task:update"
	PermTaskDelete = "task:delete"
	PermUserRead   = "user:read"
	PermUserManage = "user:manage"
)

// AllPermissions is every permission the system knows about — the seeder
// inserts exactly this set into the permissions table.
var AllPermissions = []string{
	PermTaskCreate, PermTaskRead, PermTaskUpdate, PermTaskDelete,
	PermUserRead, PermUserManage,
}

// RolePermissions is the SINGLE SOURCE OF TRUTH for which permissions each role
// carries. The seeder reads this to populate role_permissions. Change a role's
// powers here and a restart reconciles the DB — no handler edits.
var RolePermissions = map[string][]string{
	RoleAdmin:  AllPermissions,
	RoleMember: {PermTaskCreate, PermTaskRead, PermTaskUpdate, PermTaskDelete},
	RoleViewer: {PermTaskRead},
}

// DefaultRole is granted to every newly registered user.
const DefaultRole = RoleMember
