package models

import "gorm.io/gorm"

type Book struct {
	gorm.Model
	Title     string  `gorm:"size:500;not null" json:"title"`
	Content   string  `gorm:"type:text" json:"content,omitempty"`
	Publisher string  `gorm:"size:255" json:"publisher,omitempty"`
	Year      int     `json:"year,omitempty"`
	ISBN      string  `gorm:"size:100;uniqueIndex" json:"isbn,omitempty"`
	AuthorID  *uint   `json:"author_id,omitempty"`
	Author    *Author `json:"author,omitempty"`
}
