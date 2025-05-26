package models

import "gorm.io/gorm"

type Group struct {
	GroupID uint `gorm:"primaryKey" db:"group_id"`
	IsPaid  uint `gorm:"default:0" db:"is_paid"`
}

func (Group) TableName() string {
	return "Groups" // or any other name you want
}

func GetGroupByID(db *gorm.DB, id uint) (*Group, error) {
	var group Group
	if err := db.First(&group, id).Error; err != nil {
		return nil, err
	}
	return &group, nil
}
