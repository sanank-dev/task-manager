package models

type User struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Email    string `gorm:"unique" json:"email" binding:"required,email"`
	Password string ` json:"password"  binding:"required"`
}
