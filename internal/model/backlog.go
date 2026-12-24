package model

import "time"

type Backlog struct {
	ID        string    `gorm:"primaryKey"`
	Title     string    `gorm:"not null"`
	CreatedAt time.Time `gorm:"not null"`
}

func (Backlog) TableName() string { return "backlog" }
