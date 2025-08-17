package models

import "time"

type Task struct {
	ID        uint		`gorm:"primaryKey" json:"id"`
	Title     string		`json:"title" binding:"required"`
	Completed bool  		`json:"completed"`
	UserID    uint			`json:"user_id"`
	CreatedAt time.Time
}