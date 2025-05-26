package models

import (
	"log"
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID                  uint      `gorm:"primaryKey"`
	Name                string    `gorm:"column:name"`
	Username            string    `gorm:"column:username"`
	Email               string    `gorm:"column:email"`
	Role                string    `gorm:"column:role"`
	OnboardingStage     string    `gorm:"column:onboarding_stage"`
	OnboardingSetupTool string    `gorm:"column:onboarding_setup_tool"`
	BrowserstackGroupID int       `gorm:"column:browserstack_group_id"`
	BrowserstackTeamID  int       `gorm:"column:browserstack_team_id"`
	BrowserstackUserID  int       `gorm:"column:browserstack_user_id"`
	AdminAccess         bool      `gorm:"column:admin_access;default:false"`
	IsFirstLogin        bool      `gorm:"column:is_first_login;default:true"`
	CreatedAt           time.Time `gorm:"column:created_at"`
	UpdatedAt           time.Time `gorm:"column:updated_at"`
}

func (User) TableName() string {
	return "Users" // or any other name you want
}

func GetUserByID(db *gorm.DB, id uint) (*User, error) {
	var user User
	if err := db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func AddUser(db *gorm.DB, user *User) {

	if err := db.Create(&user).Error; err != nil {
		log.Fatal("Error adding user:", err)
	}

}
