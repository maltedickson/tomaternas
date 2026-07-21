package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/maltedickson/tomaternas/internal/apperrors"
	"github.com/maltedickson/tomaternas/internal/config"
	"github.com/maltedickson/tomaternas/internal/database"
	"github.com/maltedickson/tomaternas/internal/models"
	"github.com/maltedickson/tomaternas/internal/passwords"
)

type UserService struct {
	db *database.DB
}

func NewUserService(db *database.DB) *UserService {
	return &UserService{db: db}
}

var validRoles = map[string]models.UserRole{
	string(models.RoleAdmin): models.RoleAdmin,
	string(models.RoleUser):  models.RoleUser,
}

func GetRole(roleStr string) (models.UserRole, bool) {
	role, ok := validRoles[roleStr]
	return role, ok
}

func (s *UserService) CreateUser(
	ctx context.Context,
	username,
	displayName,
	password string,
	confirmPassword string,
	roleStr string,
) (*models.User, error) {
	username = strings.TrimSpace(username)
	displayName = strings.TrimSpace(displayName)

	var errs models.CreateUserError
	if username == "" {
		errs.UsernameMissing = true
	}
	if len(displayName) < 1 || len(displayName) > 64 {
		errs.DisplayNameNotBetween1And64Chars = true
	}
	if len(password) < config.MinPasswordLength {
		errs.PasswordTooShort = true
	}
	if password != confirmPassword {
		errs.ConfirmDoesNotMatch = true
	}
	role, ok := GetRole(roleStr)
	if !ok {
		errs.RoleInvalid = true
	}
	if errs.HasErrors() {
		return nil, errs
	}
	passwordHash := passwords.Hash(password, passwords.DefaultParams)
	user := &models.User{
		Username:     username,
		DisplayName:  displayName,
		PasswordHash: passwordHash,
		Role:         role,
	}
	if err := s.db.CreateUser(ctx, user); err != nil {
		if errors.Is(err, apperrors.ErrUsernameTaken) {
			errs.UsernameTaken = true
		} else if errors.Is(err, apperrors.ErrDisplayNameTaken) {
			errs.DisplayNameTaken = true
		} else {
			return nil, fmt.Errorf("creating user: %w", err)
		}
	}
	if errs.HasErrors() {
		return nil, errs
	}
	return user, nil
}

func (s *UserService) GetUser(ctx context.Context, id int) (*models.User, error) {
	user, err := s.db.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperrors.ErrNotFound
		}
		return nil, fmt.Errorf("database error: %w", err)
	}
	return user, nil
}

func (s *UserService) GetAllUsers(ctx context.Context) ([]models.User, error) {
	return s.db.GetAllUsers(ctx)
}

func (s *UserService) UpdateUsername(ctx context.Context, id int, newUsername string) error {
	var errs models.CreateUserError
	newUsername = strings.TrimSpace(newUsername)
	if newUsername == "" {
		errs.UsernameMissing = true
	}
	if errs.HasErrors() {
		return errs
	}
	err := s.db.UpdateUsername(ctx, id, newUsername)
	if err != nil {
		if errors.Is(err, apperrors.ErrUsernameTaken) {
			errs.UsernameTaken = true
		} else {
			return fmt.Errorf("updating username: %w", err)
		}
	}
	if errs.HasErrors() {
		return errs
	}
	return nil
}

type DisplayNameValidationErr struct {
	DisplayNameNotBetween1And64Chars bool
}

func (vErr DisplayNameValidationErr) Error() string {
	return "display name validation failed"
}

func (s *UserService) UpdateDisplayName(
	ctx context.Context,
	user models.User,
	displayName string,
) error {
	return s.UpdateDisplayNameForUserWithID(ctx, user, user.ID, displayName)
}

func (s *UserService) UpdateDisplayNameForUserWithID(
	ctx context.Context,
	user models.User,
	userID int,
	displayName string,
) error {
	if user.ID != userID && user.Role != models.RoleAdmin {
		return apperrors.ErrForbidden
	}
	var errs models.DisplayNameUpdateErr
	displayName = strings.TrimSpace(displayName)
	if len(displayName) < 1 || len(displayName) > 64 {
		errs.DisplayNameNotBetween1And64Chars = true
	}
	if errs.HasErrors() {
		return errs
	}
	if err := s.db.UpdateDisplayName(ctx, userID, displayName); err != nil {
		if errors.Is(err, apperrors.ErrDisplayNameTaken) {
			errs.DisplayNameTaken = true
		} else {
			return err
		}
	}
	if errs.HasErrors() {
		return errs
	}
	return nil
}

// UpdatePassword returns a PasswordUpdateError on user failure.
func (s *UserService) UpdatePassword(
	ctx context.Context,
	user models.User,
	currentPassword,
	newPassword string,
	confirmNewPassword string,
) error {
	var errs models.PasswordUpdateError
	isCurrentPasswordCorrect, err := passwords.ComparePasswordAndHash(
		currentPassword,
		user.PasswordHash,
	)
	if err != nil {
		return fmt.Errorf("comparing password with hash: %w", err)
	}
	if !isCurrentPasswordCorrect {
		errs.IncorrectPassword = true
	}
	if len(newPassword) < config.MinPasswordLength {
		errs.PasswordTooShort = true
	}
	if newPassword != confirmNewPassword {
		errs.ConfirmDoesNotMatch = true
	}
	newHash := passwords.Hash(newPassword, passwords.DefaultParams)
	if err := s.db.UpdatePasswordHash(ctx, user.ID, newHash); err != nil {
		return err
	}
	if errs.HasErrors() {
		return errs
	}
	return nil
}

func (s *UserService) AdminUpdatePassword(
	ctx context.Context,
	id int,
	password,
	confirmPassword string,
) error {
	var errs models.CreateUserError
	if password != confirmPassword {
		errs.ConfirmDoesNotMatch = true
	}
	if len(password) < config.MinPasswordLength {
		errs.PasswordTooShort = true
	}
	if errs.HasErrors() {
		return errs
	}
	hash := passwords.Hash(password, passwords.DefaultParams)
	err := s.db.UpdatePasswordHash(ctx, id, hash)
	if err != nil {
		return fmt.Errorf("updating password hash: %w", err)
	}
	return nil
}

func (s *UserService) UpdateRole(
	ctx context.Context,
	id int,
	roleStr string,
) error {
	var errs models.CreateUserError
	role, ok := GetRole(roleStr)
	if !ok {
		errs.RoleInvalid = true
	}
	if errs.HasErrors() {
		return errs
	}
	err := s.db.UpdateRole(ctx, id, role)
	if err != nil {
		return fmt.Errorf("updating role: %w", err)
	}
	return nil
}
