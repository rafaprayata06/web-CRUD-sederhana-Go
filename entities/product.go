package entities

import "time"

type Product struct {
	Id          uint
	Name        string
	CategoryID  uint
	Category    Category
	Stock       int64
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
