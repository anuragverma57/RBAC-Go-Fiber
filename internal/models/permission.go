package models

import "gorm.io/gorm"

type Permission struct {
	gorm.Model
	Name        string `gorm:"uniqueIndex;not null"` // e.g. "users:read"
	Description string
	Roles       []Role `gorm:"many2many:role_permissions;"`
}
