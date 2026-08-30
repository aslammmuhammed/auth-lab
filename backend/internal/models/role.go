package models

// Role bundles a set of Permissions. Users are granted Roles (not permissions
// directly), and application code checks Permissions (not roles) — so adding or
// reshaping a role never means editing handler code.
//
// Roles and Permissions are small, slow-changing REFERENCE tables, so a simple
// auto-increment uint PK is appropriate here (unlike User/Task, which use uuid).
type Role struct {
	ID          uint         `gorm:"primaryKey"                 json:"id"`
	Name        string       `gorm:"uniqueIndex;not null"       json:"name"`
	Permissions []Permission `gorm:"many2many:role_permissions" json:"permissions,omitempty"`
}

// Permission is a single capability in "resource:action" form, e.g. task:create.
type Permission struct {
	ID   uint   `gorm:"primaryKey"           json:"id"`
	Name string `gorm:"uniqueIndex;not null" json:"name"`
}
