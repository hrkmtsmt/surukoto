package model

import "time"

type Focus struct {
	ID         string    `gorm:"primaryKey"`
	Title      string    `gorm:"not null"`
	CreatedAt  time.Time `gorm:"not null"`
	PromotedAt time.Time `gorm:"not null"`
	Position   int       `gorm:"not null;default:0"`
}

func (Focus) TableName() string { return "focus" }
