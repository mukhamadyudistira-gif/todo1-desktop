package models

import "time"

type Task struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Title        string    `json:"title" gorm:"size:180;not null"`
	Description  string    `json:"description"`
	Category     string    `json:"category" gorm:"size:60"`
	Priority     string    `json:"priority" gorm:"size:20;default:Sedang"`
	DueAt        time.Time `json:"due_at"`
	Completed    bool      `json:"completed" gorm:"default:false"`
	ReminderSent bool      `json:"reminder_sent" gorm:"default:false"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
