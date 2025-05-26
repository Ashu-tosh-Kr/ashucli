package models

type Setting struct {
	ID      uint           `gorm:"primaryKey"`
	GroupID uint           `db:"group_id"`
	Setting map[string]any `gorm:"serializer:json" db:"setting"`
}
