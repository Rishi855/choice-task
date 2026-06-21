package main

import "time"

type Contact struct {
	ID          int       `gorm:"primaryKey" json:"id"`
	FirstName   string    `gorm:"not null" json:"first_name"`
	LastName    string    `gorm:"not null" json:"last_name"`
	CompanyName string    `json:"company_name"`
	Address     string    `json:"address"`
	City        string    `json:"city"`
	County      string    `json:"county"`
	Postal      string    `json:"postal"`
	Phone       string    `json:"phone"`
	Email       string    `gorm:"uniqueIndex; not null" json:"email"`
	Web         string    `json:"web"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type UpdateContactInput struct {
	FirstName   *string `json:"first_name"`
	LastName    *string `json:"last_name"`
	CompanyName *string `json:"company_name"`
	Address     *string `json:"address"`
	City        *string `json:"city"`
	County      *string `json:"county"`
	Postal      *string `json:"postal"`
	Phone       *string `json:"phone"`
	Email       *string `json:"email"`
	Web         *string `json:"web"`
}
