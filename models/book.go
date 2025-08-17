package models

import (
	"time"

	"gorm.io/gorm"
)

// Book 图书模型
type Book struct {
	gorm.Model
	Title       string     `json:"title" gorm:"size:200;not null"`
	ISBN        string     `json:"isbn" gorm:"size:20;uniqueIndex;not null"`
	Description string     `json:"description" gorm:"type:text"`
	Publisher   string     `json:"publisher" gorm:"size:100"`
	PublishYear int        `json:"publish_year"`
	Authors     []Author   `json:"authors,omitempty" gorm:"many2many:book_authors;"`
	Copies      []BookCopy `json:"copies,omitempty" gorm:"foreignKey:BookID"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// Author 作者模型
type Author struct {
	gorm.Model
	Name      string    `json:"name" gorm:"size:100;not null"`
	Biography string    `json:"biography" gorm:"type:text"`
	Books     []Book    `json:"books,omitempty" gorm:"many2many:book_authors;"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BookCopy 图书副本模型
type BookCopy struct {
	gorm.Model
	BookID       uint       `json:"book_id" gorm:"type:bigint unsigned;not null"`
	Book         Book       `json:"book,omitempty" gorm:"foreignKey:BookID"`
	CopyNumber   int        `json:"copy_number" gorm:"not null"`
	Status       string     `json:"status" gorm:"size:20;default:available"`
	Borrowings   []Borrowing `json:"borrowings,omitempty" gorm:"foreignKey:BookCopyID"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// Borrowing 借阅记录模型
type Borrowing struct {
	gorm.Model
	UserID       uint      `json:"user_id" gorm:"type:bigint unsigned;not null"`
	User         User      `json:"user,omitempty" gorm:"foreignKey:UserID"`
	BookCopyID   uint      `json:"book_copy_id" gorm:"type:bigint unsigned;not null"`
	BookCopy     BookCopy  `json:"book_copy,omitempty" gorm:"foreignKey:BookCopyID"`
	BorrowDate   time.Time `json:"borrow_date" gorm:"not null"`
	DueDate      time.Time `json:"due_date" gorm:"not null"`
	ReturnDate   *time.Time `json:"return_date"`
	Status       string    `json:"status" gorm:"size:20;default:borrowed"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}