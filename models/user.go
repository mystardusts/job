package models

import (
	"time"

	"gorm.io/gorm"
)

// Role 用户角色类型
type Role string

const (
	// RoleAdmin 管理员角色
	RoleAdmin Role = "admin"
	// RoleUser 普通用户角色
	RoleUser Role = "user"
)

// User 用户模型
type User struct {
	gorm.Model
	Name         string     `json:"name" gorm:"size:100;not null"`
	Email        string     `json:"email" gorm:"size:100;uniqueIndex;not null"`
	Password     string     `json:"-" gorm:"size:100;not null"`
	Role         Role       `json:"role" gorm:"size:20;default:user"`
	GoogleID     string     `json:"google_id,omitempty" gorm:"size:100;uniqueIndex"`
	AppleID      string     `json:"apple_id,omitempty" gorm:"size:100;uniqueIndex"`
	Borrowings   []Borrowing `json:"borrowings,omitempty" gorm:"foreignKey:UserID"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}