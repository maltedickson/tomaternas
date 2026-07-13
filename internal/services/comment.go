package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/maltedickson/tomaternas/internal/apperrors"
	"github.com/maltedickson/tomaternas/internal/database"
	"github.com/maltedickson/tomaternas/internal/models"
)

type CommentService struct {
	db *database.DB
}

func NewCommentService(db *database.DB) *CommentService {
	return &CommentService{db: db}
}

func (s *CommentService) GetRecipeCommentItems(ctx context.Context, recipeID int) ([]models.RecipeCommentItem, error) {
	return s.db.GetRecipeCommentItems(ctx, recipeID)
}

type CommentValidationError struct {
	CommentEmpty bool
}

func (vErr CommentValidationError) Error() string {
	return "comment validation failed"
}

// CreateComment creates a comment on a recipe.
// Returns ErrNotFound if recipe does not exist,
// and CommentValidationError on validation failure.
func (s *CommentService) CreateComment(ctx context.Context, comment string, recipeID int, userID int) (int, error) {
	_, err := s.db.GetRecipeByID(ctx, recipeID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			return 0, err
		}
		return 0, fmt.Errorf("getting recipe (to verify that it exists): %w", err)
	}

	comment = strings.TrimSpace(comment)
	if err := validateCommentInput(comment); err != nil {
		return 0, err
	}

	commentID, err := s.db.CreateComment(ctx, &models.Comment{
		RecipeID: recipeID,
		OwnerID:  userID,
		Comment:  comment,
	})
	if err != nil {
		return 0, err
	}
	return commentID, nil
}

// UpdateComment returns ErrNotFound if the user has no comment for that recipe,
// ErrForbidden if the user is not allowed to manage the comment, and a
// CommentValidationError on validation failure.
func (s *CommentService) UpdateComment(ctx context.Context, user models.User, commentID int, newComment string) error {
	existingComment, err := s.db.GetCommentByID(ctx, commentID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			return err
		}
		return fmt.Errorf("getting existing comment: %w", err)
	}
	if !canManageComment(user, *existingComment) {
		return apperrors.ErrForbidden
	}
	newComment = strings.TrimSpace(newComment)
	if err := validateCommentInput(newComment); err != nil {
		return err
	}
	if err := s.db.UpdateComment(ctx, commentID, newComment); err != nil {
		return err
	}
	return nil
}

// DeleteComment returns ErrNotFound if the user has no comment for that recipe,
// and ErrForbidden if the user is not allowed to manage the comment.
func (s *CommentService) DeleteComment(ctx context.Context, user models.User, commentID int) error {
	existingComment, err := s.db.GetCommentByID(ctx, commentID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			return err
		}
		return fmt.Errorf("getting existing comment: %w", err)
	}
	if !canManageComment(user, *existingComment) {
		return apperrors.ErrForbidden
	}
	if err := s.db.DeleteCommentByID(ctx, existingComment.ID); err != nil {
		return err
	}
	return nil
}

func validateCommentInput(comment string) error {
	var vErr CommentValidationError
	if len(comment) == 0 {
		vErr.CommentEmpty = true
	}
	if vErr != (CommentValidationError{}) {
		return vErr
	}
	return nil
}

func canManageComment(user models.User, comment models.Comment) bool {
	return user.ID == comment.OwnerID || user.Role == models.RoleAdmin
}
