package models

import "time"

type Comment struct {
	ID        int
	RecipeID  int
	OwnerID   int
	Comment   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type RecipeCommentItem struct {
	ID              int
	Comment         string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	UserID          int
	UserDisplayName string
}
