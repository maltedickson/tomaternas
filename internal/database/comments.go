package database

import (
	"context"
	"fmt"

	"github.com/maltedickson/tomaternas/internal/models"
)

func (db *DB) CreateComment(ctx context.Context, comment *models.Comment) (int, error) {
	query := `
		INSERT INTO comments (recipe_id, owner_id, comment)
		VALUES (?, ?, ?)
	`

	result, err := db.ExecContext(
		ctx,
		query,
		comment.RecipeID,
		comment.OwnerID,
		comment.Comment,
	)
	if err != nil {
		return 0, fmt.Errorf("inserting comment into database: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("retrieving ID of inserted comment: %w", err)
	}

	return int(id), nil
}

func (db *DB) UpdateComment(ctx context.Context, id int, comment string) error {
	query := `
		UPDATE comments
		SET comment = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`
	_, err := db.ExecContext(
		ctx,
		query,
		comment,
		id,
	)
	if err != nil {
		return fmt.Errorf("executing query to update comment %d: %w", id, err)
	}
	return nil
}

func (db *DB) DeleteCommentByID(ctx context.Context, id int) error {
	query := `
		DELETE FROM comments
		WHERE id = ?
	`
	_, err := db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("executing query to delete comment %d from database: %w", id, err)
	}
	return nil
}

func (db *DB) GetCommentByID(ctx context.Context, id int) (*models.Comment, error) {
	query := `
		SELECT id, recipe_id, owner_id, comment, created_at, updated_at
		FROM comments
		WHERE id = ?
	`
	var comment models.Comment
	err := db.QueryRowContext(ctx, query, id).Scan(
		&comment.ID,
		&comment.RecipeID,
		&comment.OwnerID,
		&comment.Comment,
		&comment.CreatedAt,
		&comment.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("fetching comment with id %d: %w", id, err)
	}
	return &comment, nil
}

func (db *DB) GetCommentsForRecipe(ctx context.Context, recipeID int) ([]models.Comment, error) {
	query := `
		SELECT id, recipe_id, owner_id, comment, created_at, updated_at
		FROM comments
		WHERE recipe_id = ?
	`
	rows, err := db.QueryContext(ctx, query, recipeID)
	if err != nil {
		return nil, fmt.Errorf("fetching comments for recipe %d from database: %w", recipeID, err)
	}
	defer rows.Close()
	var comments []models.Comment
	for rows.Next() {
		var comment models.Comment

		err := rows.Scan(
			&comment.ID,
			&comment.RecipeID,
			&comment.OwnerID,
			&comment.Comment,
			&comment.CreatedAt,
			&comment.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning database row: %w", err)
		}
		comments = append(comments, comment)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating rows fetched from database: %w", err)
	}
	return comments, nil
}

func (db *DB) GetRecipeCommentItems(ctx context.Context, recipeID int) ([]models.RecipeCommentItem, error) {
	query := `
		SELECT
			comments.id,
			comments.comment,
			comments.created_at,
			comments.updated_at,
			users.id,
			users.display_name
		FROM
			comments
		JOIN
			users ON comments.owner_id = users.id
		WHERE
			comments.recipe_id = ?
		ORDER BY
			comments.created_at ASC;
	`
	rows, err := db.QueryContext(ctx, query, recipeID)
	if err != nil {
		return nil, fmt.Errorf("fetching comments (+ user id, display name) for recipe %d from database: %w", recipeID, err)
	}
	defer rows.Close()
	var items []models.RecipeCommentItem
	for rows.Next() {
		var item models.RecipeCommentItem

		err := rows.Scan(
			&item.ID,
			&item.Comment,
			&item.CreatedAt,
			&item.UpdatedAt,
			&item.UserID,
			&item.UserDisplayName,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning database row: %w", err)
		}
		items = append(items, item)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating rows fetched from database: %w", err)
	}
	return items, nil
}
