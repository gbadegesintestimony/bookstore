package models

import "gorm.io/gorm"

type Author struct {
	gorm.Model
	Name  string `gorm:"size:255;not null" json:"name"`
	Bio   string `gorm:"type:text" json:"bio,omitempty"`
	Books []Book `gorm:"constraint:OnDelete:SET NULL" json:"books,omitempty"`
}
