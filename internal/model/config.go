package model

type ConfigEntry struct {
	Key   string `gorm:"primaryKey"`
	Value string `gorm:"not null"`
}

func (ConfigEntry) TableName() string { return "config" }
