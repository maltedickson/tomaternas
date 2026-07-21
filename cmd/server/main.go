package main

import (
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"slices"

	"github.com/maltedickson/tomaternas/internal/database"
	"github.com/maltedickson/tomaternas/internal/handlers"
	"github.com/maltedickson/tomaternas/internal/middleware"
	"github.com/maltedickson/tomaternas/internal/services"
	"github.com/maltedickson/tomaternas/web"
)

// https://www.alexedwards.net/blog/organize-your-go-middleware-without-dependencies
type Router struct {
	globalChain []func(http.Handler) http.Handler
	routeChain  []func(http.Handler) http.Handler
	isSubRouter bool
	*http.ServeMux
}

func NewRouter() *Router {
	return &Router{ServeMux: http.NewServeMux()}
}

func (r *Router) Use(mw ...func(http.Handler) http.Handler) {
	if r.isSubRouter {
		r.routeChain = append(r.routeChain, mw...)
	} else {
		r.globalChain = append(r.globalChain, mw...)
	}
}

func (r *Router) Group(fn func(r *Router)) {
	subRouter := &Router{routeChain: slices.Clone(r.routeChain), isSubRouter: true, ServeMux: r.ServeMux}
	fn(subRouter)
}

func (r *Router) HandleFunc(pattern string, h http.HandlerFunc) {
	r.Handle(pattern, h)
}

func (r *Router) Handle(pattern string, h http.Handler) {
	for _, mw := range slices.Backward(r.routeChain) {
		h = mw(h)
	}
	r.ServeMux.Handle(pattern, h)
}

func (r *Router) ServeHTTP(w http.ResponseWriter, rq *http.Request) {
	var h http.Handler = r.ServeMux

	for _, mw := range slices.Backward(r.globalChain) {
		h = mw(h)
	}
	h.ServeHTTP(w, rq)
}

func main() {
	db, err := database.New()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	err = db.RunMigrations()
	if err != nil {
		log.Fatal(err)
	}

	authService := services.NewAuthService(db)
	userService := services.NewUserService(db)
	recipeService := services.NewRecipeService(db)
	reviewService := services.NewReviewService(db)
	commentService := services.NewCommentService(db)

	handler := handlers.NewHandler(authService, userService, recipeService, reviewService, commentService)

	r := NewRouter()
	r.Use(middleware.AuthMiddleware(authService))
	r.Use(middleware.PathMiddleware)
	r.Use(middleware.CounterMiddleware)

	staticSub, err := fs.Sub(web.StaticFiles, "static")
	if err != nil {
		log.Fatal(err)
	}
	staticFS := http.FileServer(http.FS(staticSub))
	r.Handle("GET /static/", http.StripPrefix("/static", staticFS))

	uploadsFileServer := http.FileServer(http.Dir("./data/uploads/"))
	r.Handle("GET /uploads/", http.StripPrefix("/uploads", uploadsFileServer))

	os.MkdirAll("data/uploads/recipes", 0755)
	os.MkdirAll("data/uploads/recipes/drafts", 0755)

	r.HandleFunc("/", handler.ViewNotFound)
	r.HandleFunc("GET /{$}", handler.ViewHome)

	r.HandleFunc("GET /recipes", handler.ViewRecipes)

	r.HandleFunc("GET /recipes/{id}", handler.ViewRecipe)

	r.HandleFunc("GET /login", handler.ViewLogin)
	r.HandleFunc("POST /login", handler.Login)
	r.HandleFunc("POST /logout", handler.Logout)

	r.Group(func(r *Router) {
		r.Use(middleware.RequireAuth)

		r.HandleFunc("GET /recipes/new", handler.ViewCreateRecipe)
		r.HandleFunc("POST /recipes", handler.CreateRecipe)

		r.HandleFunc("GET /recipes/{id}/edit", handler.ViewEditRecipe)
		r.HandleFunc("POST /recipes/{id}/delete", handler.DeleteRecipe)
		r.HandleFunc("POST /recipes/{id}", handler.UpdateRecipe)

		r.HandleFunc("POST /recipes/{id}/reviews", handler.CreateReview)
		r.HandleFunc("POST /recipes/{id}/reviews/edit", handler.UpdateReview)
		r.HandleFunc("POST /recipes/{id}/reviews/delete", handler.DeleteReview)

		r.HandleFunc("POST /recipes/{id}/comments", handler.CreateComment)
		r.HandleFunc("POST /recipes/{recipeID}/comments/{commentID}/edit", handler.UpdateRecipeComment)
		r.HandleFunc("POST /recipes/{recipeID}/comments/{commentID}/delete", handler.DeleteRecipeComment)

		r.HandleFunc("GET /settings", handler.ViewSettings)
		r.HandleFunc("POST /settings/display-name", handler.SettingsUpdateDisplayName)
		r.HandleFunc("POST /settings/password", handler.SettingsUpdatePassword)
	})

	r.Group(func(r *Router) {
		r.Use(middleware.RequireAdmin)

		r.HandleFunc("GET /admin/dashboard", handler.ViewAdminDashboard)

		r.HandleFunc("GET /admin/users", handler.ViewUsers)
		r.HandleFunc("GET /admin/users/new", handler.ViewCreateUser)
		r.HandleFunc("POST /admin/users", handler.CreateUser)
		r.HandleFunc("GET /admin/users/{id}/edit", handler.ViewUpdateUser)
		r.HandleFunc("POST /admin/users/{id}/username", handler.UpdateUsername)
		r.HandleFunc("POST /admin/users/{id}/display-name", handler.UpdateDisplayName)
		r.HandleFunc("POST /admin/users/{id}/password", handler.UpdatePassword)
		r.HandleFunc("POST /admin/users/{id}/role", handler.UpdateRole)

		r.HandleFunc("GET /admin/recipes", handler.ViewAdminManageRecipes)
		r.HandleFunc("POST /admin/recipes/{id}/owner", handler.UpdateRecipeOwner)
	})

	fmt.Println("Server starting on :8080...")
	err = http.ListenAndServe(":8080", r)
	if err != nil {
		log.Fatal(err)
	}
}

/*

===============================================================================
Routes:
===============================================================================

PUBLIC (Anonymous access)
  GET  /                     -> Home: List all recipes (paged/searchable)
  GET  /r/{id}               -> View: Show single recipe details
  GET  /search               -> Search: List recipes matching query params
  GET  /static/*             -> Assets: Serve CSS, icons, and client JS
  GET  /uploads/*            -> Media: Serve uploaded recipe photos

AUTHENTICATION
  GET  /login                -> Show login form
  POST /login                -> Process credentials & create session
  POST /logout               -> Terminate session (POST for security)

MANAGEMENT (Requires 'Editor' or 'Admin' role)
  GET  /manage/new           -> Form to create a new recipe
  POST /manage/new           -> Save new recipe -> Redirect to /r/{id}
  GET  /manage/edit/{id}     -> Form to edit existing recipe
  POST /manage/edit/{id}     -> Update recipe data -> Redirect to /r/{id}
  GET  /manage/delete/{id}   -> "Are you sure?" confirmation page
  POST /manage/delete/{id}   -> Permanent delete action -> Redirect to /

ADMINISTRATION (Requires 'Admin' role)
  GET  /admin/users          -> List of people with access
  POST /admin/users          -> Create a new user account (supervised)

===============================================================================
Design Decisions
===============================================================================

1.
Keep recipes under /r/{id} so that I won't have to worry about a recipe id
colliding with another route.

2.
Use id instead of slug for recipes because:
  1. It's easier to implement. For example no need to create a slug, and
     easy to retrieve the right recipe from the database.
  2. If recipe title changes, the recipe's url can stay the same without the
     url containing an outdated slug.

3.
Have a /manage/ route for managing recipes and /admin/ for managing users so
that it is easy to implement access control.

*/
