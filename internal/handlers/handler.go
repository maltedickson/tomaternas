package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"mime/multipart"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/maltedickson/tomaternas/internal/apperrors"
	"github.com/maltedickson/tomaternas/internal/middleware"
	"github.com/maltedickson/tomaternas/internal/models"
	"github.com/maltedickson/tomaternas/internal/services"
	"github.com/maltedickson/tomaternas/internal/views"
	"github.com/maltedickson/tomaternas/internal/views/components"
	"github.com/maltedickson/tomaternas/internal/views/pages"
)

var errBadRequest = errors.New("bad request")

type Handler struct {
	userService    *services.UserService
	authService    *services.AuthService
	recipeService  *services.RecipeService
	reviewService  *services.ReviewService
	commentService *services.CommentService
}

func NewHandler(
	authService *services.AuthService,
	userService *services.UserService,
	recipeService *services.RecipeService,
	reviewService *services.ReviewService,
	commentService *services.CommentService,
) *Handler {
	return &Handler{
		userService:    userService,
		authService:    authService,
		recipeService:  recipeService,
		reviewService:  reviewService,
		commentService: commentService,
	}
}

func (h *Handler) ViewNotFound(w http.ResponseWriter, r *http.Request) {
	renderErrPage(w, r, http.StatusNotFound, "Sidan kunde inte hittas.")
}

func (h *Handler) ViewHome(w http.ResponseWriter, r *http.Request) {
	recipeOverviews, err := h.recipeService.GetAllRecipeOverviews(r.Context())
	if err != nil {
		renderErrInternal(w, r, fmt.Errorf("getting recipe overviews: %w", err))
		return
	}

	render(w, r, pages.Home(recipeOverviews))
}

func (h *Handler) ViewRecipes(w http.ResponseWriter, r *http.Request) {
	redirect(w, r, "/")
}

func (h *Handler) ViewCreateRecipe(w http.ResponseWriter, r *http.Request) {
	render(w, r, pages.NewRecipe(components.RecipeFormModel{
		RecipeData: models.RecipeData{
			Servings:           "4 port",
			IngredientSections: []models.IngredientSection{{}},
		},
	}))
}

type RecipeFormData struct {
	models.RecipeData
	Image            multipart.File
	DraftImgFilename string
}

func (h *Handler) CreateRecipe(w http.ResponseWriter, r *http.Request) {
	user := middleware.MustGetUser(r.Context())
	parsed, err := h.parseRecipeForm(r)
	if parsed != nil && parsed.Image != nil {
		defer parsed.Image.Close()
	}
	if err != nil {
		h.handleParseErr(w, r, err)
		return
	}
	newRecipeID, err := h.recipeService.CreateRecipe(
		r.Context(), user,
		services.RecipeInput{
			RecipeData: parsed.RecipeData,
			Image:      parsed.Image,
		},
	)
	if err != nil {
		var validationErr models.RecipeValidationError
		if errors.As(err, &validationErr) {
			render(w, r, pages.NewRecipe(components.RecipeFormModel{
				RecipeData: parsed.RecipeData,
				Errors:     validationErr,
			}))
			return
		}
		renderErrInternal(w, r, fmt.Errorf("creating recipe: %w", err))
		return
	}
	redirect(w, r, fmt.Sprintf("/recipes/%d", newRecipeID))
}

func (h *Handler) ViewRecipe(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		renderErrPageNotFound(w, r)
		return
	}
	recipe, err := h.recipeService.GetRecipeByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			renderErrPageNotFound(w, r)
			return
		}
		renderErrInternal(w, r, fmt.Errorf("getting recipe with ID %d: %w", id, err))
		return
	}

	recipeOwner, err := h.userService.GetUser(r.Context(), recipe.OwnerID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			renderErrPageNotFound(w, r)
			return
		}
		renderErrInternal(w, r, fmt.Errorf("getting user with id %d: %w", recipe.OwnerID, err))
		return
	}

	user := middleware.GetUser(r.Context())
	canManage := user != nil && services.CanManageRecipe(*user, *recipe)

	tags := make([]string, 0)
	for _, tag := range recipe.MealTypes {
		tags = append(tags, tag)
	}
	for _, tag := range recipe.DietaryTags {
		if slices.Contains(recipe.DietaryTags, models.TagVegan) && (tag == models.TagVegetarian || tag == models.TagMilkFree) {
			continue
		}
		tags = append(tags, tag)
	}
	for _, tag := range recipe.OtherTags {
		tags = append(tags, tag)
	}

	reviewItems, err := h.reviewService.GetRecipeReviewItems(r.Context(), id)
	if err != nil {
		renderErrInternal(w, r, err)
		return
	}
	avgRating := 0.0
	for i := range reviewItems {
		avgRating += float64(reviewItems[i].Rating)
	}
	if len(reviewItems) > 0 {
		avgRating /= float64(len(reviewItems))
	}

	comments, err := h.commentService.GetRecipeCommentItems(r.Context(), id)
	if err != nil {
		renderErrInternal(w, r, fmt.Errorf("getting comments: %w", err))
		return
	}

	render(w, r, pages.RecipePage(
		*recipe,
		*recipeOwner,
		reviewItems,
		comments,
		canManage,
	))
}

func (h *Handler) ViewEditRecipe(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	recipeID, err := strconv.Atoi(idStr)
	if err != nil {
		renderErrPageNotFound(w, r)
		return
	}

	recipe, err := h.recipeService.GetRecipeByID(r.Context(), recipeID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			renderErrPageNotFound(w, r)
			return
		}
		renderErrInternal(w, r, fmt.Errorf(
			"getting recipe with ID %d: %w",
			recipeID,
			err,
		))
		return
	}

	render(w, r, pages.EditRecipe(recipeID, components.RecipeFormModel{
		RecipeData: recipe.RecipeData,
		ImgSrc: views.RecipeImgSrc(
			recipeID,
			recipe.UpdatedAt,
			"lg",
			2,
		),
	}))
}

func (h *Handler) DeleteRecipe(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		renderErrPageNotFound(w, r)
		return
	}

	fromURL, err := url.QueryUnescape(r.FormValue("from"))
	if err != nil || !isInternalURL(fromURL) {
		renderErrBadRequest(w, r)
		return
	}

	user := middleware.MustGetUser(r.Context())
	if err := h.recipeService.DeleteRecipeByID(r.Context(), id, user); err != nil {
		if errors.Is(err, apperrors.ErrForbidden) {
			renderErrForbidden(w, r)
			return
		}
		if errors.Is(err, apperrors.ErrNotFound) {
			renderErrPageNotFound(w, r)
			return
		}
		renderErrInternal(w, r, err)
	}

	redirect(w, r, fromURL)
}

func (h *Handler) UpdateRecipe(w http.ResponseWriter, r *http.Request) {
	user := middleware.MustGetUser(r.Context())
	recipeID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		renderErrBadRequest(w, r)
		return
	}
	parsed, err := h.parseRecipeForm(r)
	if parsed != nil && parsed.Image != nil {
		defer parsed.Image.Close()
	}
	if err != nil {
		h.handleParseErr(w, r, err)
		return
	}
	if err := h.recipeService.UpdateRecipe(
		r.Context(), user, recipeID,
		services.RecipeInput{
			RecipeData: parsed.RecipeData,
			Image:      parsed.Image,
		},
	); err != nil {
		imgSrc := views.RecipeImgSrc(
			recipeID,
			time.Now(),
			"lg",
			2,
		)
		if errors.Is(err, apperrors.ErrForbidden) {
			renderErrForbidden(w, r)
			return
		}
		if errors.Is(err, apperrors.ErrNotFound) {
			renderErrPageNotFound(w, r)
			return
		}
		var validationErr models.RecipeValidationError
		if errors.As(err, &validationErr) {
			render(w, r, pages.EditRecipe(recipeID, components.RecipeFormModel{
				RecipeData: parsed.RecipeData,
				ImgSrc:     imgSrc,
				Errors:     validationErr,
			}))
			return
		}
		renderErrInternal(w, r, fmt.Errorf("updating recipe with id %d: %w", recipeID, err))
		return
	}
	redirect(w, r, fmt.Sprintf("/recipes/%d", recipeID))
}

func (h *Handler) CreateReview(w http.ResponseWriter, r *http.Request) {
	user := middleware.MustGetUser(r.Context())
	recipeID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		renderErrPageNotFound(w, r)
		return
	}
	rating, err := strconv.Atoi(r.FormValue("rating"))
	if err != nil {
		renderErrBadRequest(w, r)
		return
	}
	comment := r.FormValue("comment")

	if _, err := h.reviewService.CreateReview(
		r.Context(),
		rating,
		comment,
		recipeID,
		user.ID,
	); err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			renderErrPageNotFound(w, r)
			return
		}
		if errors.Is(err, apperrors.ErrConflict) {
			renderErrConflict(w, r, "Du har redan betygsatt detta recept.")
			return
		}
		var vErr services.ReviewValidationError
		if errors.As(err, &vErr) {
			renderErrBadRequest(w, r)
			return
		}
		renderErrInternal(w, r, err)
		return
	}
	redirect(w, r, fmt.Sprintf("/recipes/%d#reviews", recipeID))
}

func (h *Handler) UpdateReview(w http.ResponseWriter, r *http.Request) {
	user := middleware.MustGetUser(r.Context())

	recipeID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		renderErrBadRequest(w, r)
		return
	}
	rating, err := strconv.Atoi(r.FormValue("rating"))
	if err != nil {
		renderErrBadRequest(w, r)
		return
	}
	comment := r.FormValue("comment")

	if err := h.reviewService.UpdateReview(
		r.Context(),
		recipeID,
		user.ID,
		rating,
		comment,
	); err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			renderErrPageNotFound(w, r)
			return
		}
		var vErr services.ReviewValidationError
		if errors.As(err, &vErr) {
			renderErrBadRequest(w, r)
			return
		}
		renderErrInternal(w, r, err)
		return
	}

	redirect(w, r, fmt.Sprintf("/recipes/%d#reviews", recipeID))
}

func (h *Handler) DeleteReview(w http.ResponseWriter, r *http.Request) {
	user := middleware.MustGetUser(r.Context())

	recipeID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		renderErrBadRequest(w, r)
		return
	}

	if err := h.reviewService.DeleteReview(
		r.Context(),
		recipeID,
		user.ID,
	); err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			renderErrPageNotFound(w, r)
			return
		}
		renderErrInternal(w, r, err)
		return
	}

	redirect(w, r, fmt.Sprintf("/recipes/%d#reviews", recipeID))
}

func (h *Handler) CreateComment(w http.ResponseWriter, r *http.Request) {
	user := middleware.MustGetUser(r.Context())
	recipeID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		renderErrPageNotFound(w, r)
		return
	}
	comment := r.FormValue("comment")

	commentID, err := h.commentService.CreateComment(
		r.Context(),
		comment,
		recipeID,
		user.ID,
	)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			renderErrPageNotFound(w, r)
			return
		}
		var vErr services.CommentValidationError
		if errors.As(err, &vErr) {
			renderErrBadRequest(w, r)
			return
		}
		renderErrInternal(w, r, err)
		return
	}
	redirect(w, r, fmt.Sprintf("/recipes/%d#comment-%d", recipeID, commentID))
}

func (h *Handler) UpdateRecipeComment(w http.ResponseWriter, r *http.Request) {
	user := middleware.MustGetUser(r.Context())

	recipeID, err := strconv.Atoi(r.PathValue("recipeID"))
	if err != nil {
		renderErrBadRequest(w, r)
		return
	}
	commentID, err := strconv.Atoi(r.PathValue("commentID"))
	if err != nil {
		renderErrBadRequest(w, r)
		return
	}

	comment := r.FormValue("comment")

	if err := h.commentService.UpdateComment(
		r.Context(),
		user,
		commentID,
		comment,
	); err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			renderErrPageNotFound(w, r)
			return
		}
		if errors.Is(err, apperrors.ErrForbidden) {
			renderErrForbidden(w, r)
			return
		}
		var vErr services.CommentValidationError
		if errors.As(err, &vErr) {
			renderErrBadRequest(w, r)
			return
		}
		renderErrInternal(w, r, err)
		return
	}

	redirect(w, r, fmt.Sprintf("/recipes/%d#comment-%d", recipeID, commentID))
}

func (h *Handler) DeleteRecipeComment(w http.ResponseWriter, r *http.Request) {
	user := middleware.MustGetUser(r.Context())
	recipeID, err := strconv.Atoi(r.PathValue("recipeID"))
	if err != nil {
		renderErrBadRequest(w, r)
		return
	}
	commentID, err := strconv.Atoi(r.PathValue("commentID"))
	if err != nil {
		renderErrBadRequest(w, r)
		return
	}
	if err := h.commentService.DeleteComment(
		r.Context(),
		user,
		commentID,
	); err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			renderErrPageNotFound(w, r)
			return
		}
		if errors.Is(err, apperrors.ErrForbidden) {
			renderErrForbidden(w, r)
			return
		}
		renderErrInternal(w, r, err)
		return
	}
	redirect(w, r, fmt.Sprintf("/recipes/%d#comments", recipeID))
}

func (h *Handler) ViewLogin(w http.ResponseWriter, r *http.Request) {
	next, err := url.QueryUnescape(r.URL.Query().Get("next"))
	if err != nil {
		next = ""
	}
	if middleware.IsLoggedIn(r.Context()) {
		redirect(w, r, next)
		return
	}
	render(w, r, pages.Login(pages.LoginFormModel{
		Next: next,
	}))
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	username := r.FormValue("username")
	password := r.FormValue("password")
	next := r.FormValue("next")
	session, err := h.authService.Login(r.Context(), username, password)
	if err != nil {
		if errors.Is(err, apperrors.ErrInvalidCredentials) {
			render(w, r, pages.Login(pages.LoginFormModel{
				Username:              username,
				Next:                  next,
				ErrInvalidCredentials: true,
			}))
			return
		}
		renderErrInternal(w, r, fmt.Errorf("logging in: %w", err))
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    session.Token,
		Expires:  session.ExpiresAt,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
	})
	redirect(w, r, next)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	next := r.FormValue("next")
	if !isInternalURL(next) {
		next = ""
	}
	cookie, err := r.Cookie(middleware.SessionCookieName)
	if err == nil {
		h.authService.Logout(r.Context(), cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    "",
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		MaxAge:   -1,
		Path:     "/",
	})
	redirect(w, r, next)
}

func (h *Handler) ViewSettings(w http.ResponseWriter, r *http.Request) {
	render(w, r, pages.Settings(pages.SettingsModel{}))
}

func (h *Handler) SettingsUpdateDisplayName(w http.ResponseWriter, r *http.Request) {
	user := middleware.MustGetUser(r.Context())
	newDisplayName := r.FormValue("display-name")
	if err := h.userService.UpdateDisplayName(
		r.Context(),
		user,
		newDisplayName,
	); err != nil {
		var errs models.DisplayNameUpdateErr
		if errors.As(err, &errs) {
			render(w, r, pages.Settings(pages.SettingsModel{
				DisplayNameUpdateErrs: errs,
			}))
			return
		}
		renderErrInternal(w, r, err)
		return
	}
	redirect(w, r, "/settings")
}

func (h *Handler) SettingsUpdatePassword(
	w http.ResponseWriter,
	r *http.Request,
) {
	user := middleware.MustGetUser(r.Context())
	currentPassword := r.FormValue("current-password")
	newPassword := r.FormValue("new-password")
	confirmNewPassword := r.FormValue("confirm-new-password")
	if err := h.userService.UpdatePassword(
		r.Context(),
		user,
		currentPassword,
		newPassword,
		confirmNewPassword,
	); err != nil {
		var errs models.PasswordUpdateError
		if errors.As(err, &errs) {
			render(w, r, pages.Settings(pages.SettingsModel{
				PasswordUpdateErrs: errs,
			}))
			return
		} else {
			renderErrInternal(w, r, err)
			return
		}
	}
	redirect(w, r, "/settings#password")
}

func (h *Handler) ViewAdminDashboard(w http.ResponseWriter, r *http.Request) {
	render(w, r, pages.AdminDashboard())
}

func (h *Handler) ViewUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.userService.GetAllUsers(r.Context())
	if err != nil {
		renderErrInternal(w, r, fmt.Errorf("getting all users: %w", err))
		return
	}
	render(w, r, pages.AdminUsers(users))
}

func (h *Handler) ViewCreateUser(w http.ResponseWriter, r *http.Request) {
	render(w, r, pages.AdminCreateUser(pages.AdminCreateUserModel{}))
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	username := r.FormValue("username")
	displayName := r.FormValue("display-name")
	password := r.FormValue("password")
	confirmPassword := r.FormValue("confirm-password")
	role := r.FormValue("role")
	_, err := h.userService.CreateUser(
		r.Context(),
		username,
		displayName,
		password,
		confirmPassword,
		role,
	)
	if err != nil {
		var errs models.CreateUserError
		if errors.As(err, &errs) {
			render(w, r, pages.AdminCreateUser(pages.AdminCreateUserModel{
				Errors: errs,
			}))
			return
		}
		renderErrInternal(w, r, fmt.Errorf("creating user: %w", err))
		return
	}
	redirect(w, r, "/admin/users")
}

func (h *Handler) ViewUpdateUser(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		renderErrPageNotFound(w, r)
		return
	}
	managedUser, err := h.userService.GetUser(r.Context(), id)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			renderErrPageNotFound(w, r)
			return
		} else {
			renderErrInternal(w, r, fmt.Errorf("getting user with ID %d: %w", id, err))
			return
		}
	}
	render(w, r, pages.AdminManageUser(pages.AdminManageUserModel{
		ManagedUser: *managedUser,
	}))
}

func (h *Handler) UpdateUsername(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	managedUserID, err := strconv.Atoi(idStr)
	if err != nil {
		renderErrPageNotFound(w, r)
		return
	}
	managedUser, err := h.userService.GetUser(r.Context(), managedUserID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			renderErrPageNotFound(w, r)
			return
		}
		renderErrInternal(w, r, fmt.Errorf("getting user %d: %w", managedUserID, err))
		return
	}
	newUsername := r.FormValue("username")
	err = h.userService.UpdateUsername(r.Context(), managedUserID, newUsername)
	if err != nil {
		var errs models.CreateUserError
		if errors.As(err, &errs) {
			render(w, r, pages.AdminManageUser(pages.AdminManageUserModel{
				ManagedUser: *managedUser,
				Errors:      errs,
			}))
			return
		}
		renderErrInternal(w, r, err)
		return
	}
	redirect(w, r, fmt.Sprintf("/admin/users/%d/edit", managedUserID))
}

func (h *Handler) UpdateDisplayName(w http.ResponseWriter, r *http.Request) {
	user := middleware.MustGetUser(r.Context())
	idStr := r.PathValue("id")
	managedUserID, err := strconv.Atoi(idStr)
	if err != nil {
		renderErrPageNotFound(w, r)
		return
	}
	managedUser, err := h.userService.GetUser(r.Context(), managedUserID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			renderErrPageNotFound(w, r)
			return
		}
		renderErrInternal(w, r, fmt.Errorf(
			"getting user %d: %w",
			managedUserID,
			err,
		))
		return
	}
	displayName := r.FormValue("display-name")
	err = h.userService.UpdateDisplayNameForUserWithID(
		r.Context(),
		user,
		managedUserID,
		displayName,
	)
	if err != nil {
		var errs models.DisplayNameUpdateErr
		if errors.As(err, &errs) {
			render(w, r, pages.AdminManageUser(pages.AdminManageUserModel{
				ManagedUser: *managedUser,
				Errors: models.CreateUserError{
					DisplayNameNotBetween1And64Chars: errs.DisplayNameNotBetween1And64Chars,
					DisplayNameTaken:                 errs.DisplayNameTaken,
				},
			}))
			return
		}
		renderErrInternal(w, r, fmt.Errorf(
			"updating display name for user %d: %w",
			managedUserID,
			err,
		))
		return
	}
	redirect(w, r, fmt.Sprintf("/admin/users/%d/edit", managedUserID))
}

func (h *Handler) UpdatePassword(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	managedUserID, err := strconv.Atoi(idStr)
	if err != nil {
		renderErrPageNotFound(w, r)
		return
	}
	managedUser, err := h.userService.GetUser(r.Context(), managedUserID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			renderErrPageNotFound(w, r)
			return
		}
		renderErrInternal(w, r, fmt.Errorf(
			"getting user %d: %w",
			managedUserID,
			err,
		))
		return
	}
	password := r.FormValue("password")
	confirmPassword := r.FormValue("confirm-password")
	err = h.userService.AdminUpdatePassword(r.Context(), managedUserID, password, confirmPassword)
	if err != nil {
		var errs models.CreateUserError
		if errors.As(err, &errs) {
			render(w, r, pages.AdminManageUser(pages.AdminManageUserModel{
				ManagedUser: *managedUser,
				Errors:      errs,
			}))
			return
		}
		renderErrInternal(w, r, fmt.Errorf("updating password: %w", err))
		return
	}
	redirect(w, r, fmt.Sprintf("/admin/users/%d/edit", managedUserID))
}

func (h *Handler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	managedUserID, err := strconv.Atoi(idStr)
	if err != nil {
		renderErrPageNotFound(w, r)
		return
	}
	managedUser, err := h.userService.GetUser(r.Context(), managedUserID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			renderErrPageNotFound(w, r)
			return
		}
		renderErrInternal(w, r, fmt.Errorf(
			"getting user %d: %w",
			managedUserID,
			err,
		))
		return
	}
	role := r.FormValue("role")
	err = h.userService.UpdateRole(r.Context(), managedUserID, role)
	if err != nil {
		var errs models.CreateUserError
		if errors.As(err, &errs) {
			render(w, r, pages.AdminManageUser(pages.AdminManageUserModel{
				ManagedUser: *managedUser,
				Errors:      errs,
			}))
			return
		}
		renderErrInternal(w, r, fmt.Errorf("updating role: %w", err))
		return
	}
	redirect(w, r, fmt.Sprintf("/admin/users/%d/edit", managedUserID))
}

func (h *Handler) ViewAdminManageRecipes(w http.ResponseWriter, r *http.Request) {
	recipes, err := h.recipeService.GetAllRecipeOverviews(r.Context())
	if err != nil {
		renderErrInternal(w, r, err)
	}
	users, err := h.userService.GetAllUsers(r.Context())
	if err != nil {
		renderErrInternal(w, r, err)
	}
	render(w, r, pages.AdminRecipes(pages.AdminRecipesModel{
		Recipes: recipes,
		Users:   users,
	}))
}

func (h *Handler) UpdateRecipeOwner(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		renderErrPageNotFound(w, r)
		return
	}
	user := middleware.MustGetUser(r.Context())
	newOwnerID, err := strconv.Atoi(r.FormValue("owner"))
	if err != nil {
		renderErrBadRequest(w, r)
	}
	if err = h.recipeService.UpdateOwner(
		r.Context(),
		user,
		id,
		newOwnerID,
	); err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			renderErrPageNotFound(w, r)
			return
		}
		if errors.Is(err, apperrors.ErrForbidden) {
			renderErrForbidden(w, r)
			return
		}
		if errors.Is(err, apperrors.ErrUserDoesNotExist) {
			renderErrBadRequest(w, r)
			return
		}
		renderErrInternal(w, r, fmt.Errorf("updating recipe owner: %w", err))
		return
	}
	redirect(w, r, "/admin/recipes")
}

func renderErrPageNotFound(w http.ResponseWriter, r *http.Request) {
	renderErrPage(w, r, http.StatusNotFound, "Sidan kunde inte hittas.")
}

func renderErrBadRequest(w http.ResponseWriter, r *http.Request) {
	renderErrPage(w, r, http.StatusBadRequest, "Dålig förfrågan.")
}

func renderErrForbidden(w http.ResponseWriter, r *http.Request) {
	renderErrPage(w, r, http.StatusForbidden, "Du saknar behörighet.")
}

func renderErrConflict(w http.ResponseWriter, r *http.Request, message string) {
	renderErrPage(w, r, http.StatusConflict, message)
}

func renderErrInternal(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("internal error: %s %s: %v", r.Method, r.URL.RequestURI(), err)
	renderErrPage(w, r, http.StatusInternalServerError, "Något gick fel.")
}

func isInternalURL(urlStr string) bool {
	return urlStr == "" ||
		(strings.HasPrefix(urlStr, "/") && !strings.HasPrefix(urlStr, "//"))
}

// parseRecipeForm parses the multipart form used to create or update a recipe.
//
// The caller is responsible for closing .Image in the returned
// CreateRecipeInput.
// Even if an error is returned, the caller should check if an image was
// returned and in case it was, close it.
func (h *Handler) parseRecipeForm(r *http.Request) (*RecipeFormData, error) {
	if err := r.ParseMultipartForm(15 << 20); err != nil {
		return nil, fmt.Errorf("%w: parse multipart form", errBadRequest)
	}
	var result RecipeFormData
	imageFile, _, err := r.FormFile("image")
	if err == nil {
		result.Image = imageFile
	}
	result.DraftImgFilename = r.FormValue("draft-img-filename")
	result.Title = r.FormValue("title")
	servings := r.FormValue("servings")
	if servings == "custom" {
		result.Servings = r.FormValue("custom-servings")
	} else {
		result.Servings = servings
	}
	result.Instructions = r.FormValue("instructions")
	result.Description = r.FormValue("description")
	result.MealTypes = r.Form["meal-types[]"]
	result.DietaryTags = r.Form["diets[]"]
	result.OtherTags = r.Form["tags[]"]
	cookTimeMinutes, err := strconv.Atoi(r.FormValue("cook-time"))
	if err != nil {
		return &result, fmt.Errorf("%w: cook time", errBadRequest)
	}
	result.CookTimeSeconds = cookTimeMinutes * 60
	prepTimeHours, err := strconv.Atoi(r.FormValue("prep-time"))
	if err != nil {
		return &result, fmt.Errorf("%w: prep time", errBadRequest)
	}
	result.PrepTimeSeconds = prepTimeHours * 3600
	result.PrepInstructions = r.FormValue("prep-instructions")
	if err := json.Unmarshal([]byte(r.FormValue("ingredients")), &result.IngredientSections); err != nil {
		log.Println(r.FormValue("ingredients"))
		return &result, fmt.Errorf("%w: ingredients", errBadRequest)
	}
	return &result, nil
}

// handleParseErr routes errors from parseRecipeForm to the right response.
// Bad-request errors (tampered form fields) get a 400; anything else is a 500.
func (h *Handler) handleParseErr(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, errBadRequest) {
		log.Printf("recipe form bad request: %v", err)
		renderErrBadRequest(w, r)
	} else {
		renderErrInternal(w, r, err)
	}
}

func render(w http.ResponseWriter, r *http.Request, component templ.Component) {
	if err := component.Render(r.Context(), w); err != nil {
		log.Printf("%s: rendering template: %v", r.URL.Path, err)
	}
}

func renderErrPage(w http.ResponseWriter, r *http.Request, statusCode int, message string) {
	w.WriteHeader(statusCode)
	render(w, r, pages.Error(statusCode, message))

}

// redirect uses http.Redirect to redirect to the given URL (or "/" if the given
// URL is an empty string or not internal) with the code http.StatusSeeOther.
func redirect(w http.ResponseWriter, r *http.Request, url string) {
	if url == "" || !isInternalURL(url) {
		url = "/"
	}
	http.Redirect(w, r, url, http.StatusSeeOther)
}
