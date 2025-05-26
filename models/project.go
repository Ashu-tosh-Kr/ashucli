package models

import (
	"time"

	"gorm.io/gorm"
)

// Project represents a project entity in the database
type Project struct {
	ID             uint      `gorm:"primaryKey"`
	GroupID        int       `gorm:"column:group_id"`
	TeamID         int       `gorm:"column:team_id"`
	DataSource     string    `gorm:"column:data_source"`
	ImportedBy     string    `gorm:"column:imported_by"`
	ImportedOn     time.Time `gorm:"column:imported_on"`
	Name           string    `gorm:"column:name"`
	ProjectKey     string    `gorm:"column:project_key"`
	IsEnabled      bool      `gorm:"column:is_enabled;default:false"`
	LastImportedOn time.Time `gorm:"column:last_imported_on"`
	SyncedEntities int       `gorm:"column:synced_entities"`
	CreatedAt      time.Time `gorm:"column:created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at"`
}

// TableName overrides the table name used by Project to `projects`
func (Project) TableName() string {
	return "Projects" // or any other name you want
}

// GetProjectsByUser retrieves all projects imported by a specific user
func GetProjectsByGroupId(db *gorm.DB, groupId int) ([]Project, error) {
	var projects []Project
	if err := db.Where("group_id = ?", groupId).Find(&projects).Error; err != nil {
		return nil, err
	}
	return projects, nil
}
