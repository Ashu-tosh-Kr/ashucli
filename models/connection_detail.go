package models

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// ConnectionDetail represents a database connection configuration
type ConnectionDetail struct {
	GroupID    int             `json:"group_id" db:"group_id"`
	UserID     int             `json:"user_id" db:"user_id"`
	Key        string          `json:"key" db:"key"`
	DataSource string          `json:"data_source" db:"data_source"`
	Email      string          `json:"email" db:"email"`
	Host       string          `json:"host" db:"host"`
	Meta       json.RawMessage `json:"meta" db:"meta"`
	CreatedAt  time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at" db:"updated_at"`
}

// TableName returns the table name for the ConnectionDetail model
func (cd *ConnectionDetail) TableName() string {
	return "ConnectionDetails"
}

func GetConnectionDetailsByGroupID(db *gorm.DB, groupID int) ([]ConnectionDetail, error) {
	var connectionDetails []ConnectionDetail
	// Assuming db is a global variable representing the database connection
	if err := db.Where("group_id = ?", groupID).Find(&connectionDetails).Error; err != nil {
		return nil, err
	}
	return connectionDetails, nil
}
