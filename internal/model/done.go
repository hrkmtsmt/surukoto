package model

import "time"

type Done struct {
	ID          string    `gorm:"primaryKey"`
	Title       string    `gorm:"not null"`
	CreatedAt   time.Time `gorm:"not null"`
	CompletedAt time.Time `gorm:"not null"`
}

func (Done) TableName() string { return "done" }
