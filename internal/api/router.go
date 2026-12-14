package api

import (
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/kaszta1274/macrorecipe/internal/api/handler"
	appmw "github.com/kaszta1274/macrorecipe/internal/api/middleware"
	"github.com/kaszta1274/macrorecipe/internal/database"
	"github.com/kaszta1274/macrorecipe/internal/storage"
)

type ApiConfig struct {
	DB             *database.Queries
	TokenSecret    string
	UploadDir      string
	StaticDir      string
	AllowedOrigins []string
	CookieSecure   bool
}

func (cfg *ApiConfig) Router() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.ClientIPFromRemoteAddr)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	if len(cfg.AllowedOrigins) > 0 {
		r.Use(cors.Handler(cors.Options{
			AllowedOrigins:   cfg.AllowedOrigins,
			AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
			AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
			AllowCredentials: true,
			MaxAge:           300,
		}))
	}

	store := storage.NewLocalStorage(cfg.UploadDir)

	userHandler := handler.NewUserHandler(cfg.DB, cfg.TokenSecret, store, cfg.CookieSecure)
	ingredientHandler := handler.NewIngredientHandler(cfg.DB, cfg.TokenSecret)
	recipeHandler := handler.NewRecipeHandler(cfg.DB, store)
	recipeIngredientHandler := handler.NewRecipeIngredientHandler(cfg.DB)
	likeHandler := handler.NewLikeHandler(cfg.DB)
	commentHandler := handler.NewCommentHandler(cfg.DB)
	followHandler := handler.NewFollowHandler(cfg.DB)

	authLimiter := appmw.RateLimitByIP(10, time.Minute)
	sensitiveLimiter := appmw.RateLimitByUser(5, time.Minute)
	uploadLimiter := appmw.RateLimitByUser(20, time.Minute)
	apiLimiter := appmw.RateLimitByUser(100, time.Minute)

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("OK"))
	})
	if cfg.StaticDir == "" {
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("OK"))
		})
	}
	r.Handle("/uploads/*", http.StripPrefix("/uploads/", store.FileServer()))

	r.Route("/api/auth", func(r chi.Router) {
		r.Use(authLimiter)
		r.Post("/register", userHandler.CreateUser)
		r.Post("/login", userHandler.LoginUser)
		r.Post("/refresh", userHandler.RefreshToken)
		r.Post("/logout", userHandler.LogoutUser)
	})

	r.Route("/api", func(r chi.Router) {
		r.Use(appmw.AuthMiddleware(cfg.TokenSecret))

		r.Group(func(r chi.Router) {
			r.Use(sensitiveLimiter)
			r.Patch("/users/password", userHandler.UpdatePassword)
			r.Delete("/users", userHandler.DeleteUser)
			r.Post("/ingredients/suggestions", ingredientHandler.CreateIngredientSuggestion)
		})

		r.Group(func(r chi.Router) {
			r.Use(uploadLimiter)
			r.Put("/users/avatar", userHandler.UpdateAvatar)
			r.Put("/recipes/{id}/image", recipeHandler.UpdateRecipeImage)
		})

		r.Group(func(r chi.Router) {
			r.Use(apiLimiter)

			r.Get("/users/me", userHandler.GetMe)
			r.Get("/users/{id}", userHandler.GetUserById)
			r.Get("/users/{id}/recipes", recipeHandler.ListRecipesByUserId)
			r.Get("/users/{id}/likes", likeHandler.ListLikesByUserId)
			r.Post("/users/{id}/follow", followHandler.CreateFollow)
			r.Delete("/users/{id}/follow", followHandler.DeleteFollow)
			r.Get("/users/{id}/followers", followHandler.ListFollowersByUserId)
			r.Get("/users/{id}/following", followHandler.ListFollowingsByUserId)
			r.Get("/users/recipes", recipeHandler.ListMyRecipes)
			r.Patch("/users/profile", userHandler.UpdateUsername)
			r.Delete("/users/avatar", userHandler.DeleteAvatar)

			r.Get("/ingredients/{id}", ingredientHandler.GetIngredientById)
			r.Get("/ingredients", ingredientHandler.ListIngredients)

			r.Post("/recipes", recipeHandler.CreateRecipe)
			r.Get("/recipes/feed", recipeHandler.ListFeedRecipes)
			r.Get("/recipes/{id}", recipeHandler.GetRecipeById)
			r.Get("/recipes", recipeHandler.ListRecipesByName)
			r.Put("/recipes/{id}", recipeHandler.UpdateRecipe)
			r.Delete("/recipes/{id}", recipeHandler.DeleteRecipe)
			r.Delete("/recipes/{id}/image", recipeHandler.DeleteRecipeImage)

			r.Post("/recipes/{recipe_id}/ingredients", recipeIngredientHandler.CreateRecipeIngredient)
			r.Get("/recipes/{recipe_id}/ingredients", recipeIngredientHandler.ListRecipeIngredientsByRecipeId)
			r.Put("/recipes/{recipe_id}/ingredients/{ingredient_id}", recipeIngredientHandler.UpdateRecipeIngredient)
			r.Delete("/recipes/{recipe_id}/ingredients/{ingredient_id}", recipeIngredientHandler.DeleteRecipeIngredient)

			r.Post("/recipes/{recipe_id}/likes", likeHandler.CreateLike)
			r.Delete("/recipes/{recipe_id}/likes", likeHandler.DeleteLike)

			r.Post("/recipes/{recipe_id}/comments", commentHandler.CreateComment)
			r.Get("/recipes/{recipe_id}/comments", commentHandler.ListCommentsByRecipeId)
			r.Put("/comments/{comment_id}", commentHandler.UpdateComment)
			r.Delete("/comments/{comment_id}", commentHandler.DeleteComment)
		})
	})

	r.Route("/api/admin", func(r chi.Router) {
		r.Use(appmw.AuthMiddleware(cfg.TokenSecret))
		r.Use(appmw.RequireAdmin)
		r.Use(apiLimiter)

		r.Post("/ingredients", ingredientHandler.CreateIngredient)
		r.Get("/ingredients/pending", ingredientHandler.ListPendingIngredients)
		r.Patch("/ingredients/{id}/approve", ingredientHandler.ApproveIngredient)
		r.Put("/ingredients/{id}", ingredientHandler.UpdateIngredient)
		r.Delete("/ingredients/{id}", ingredientHandler.DeleteIngredient)
	})

	if cfg.StaticDir != "" {
		spa := spaHandler(cfg.StaticDir)
		r.Get("/*", spa)
		r.Head("/*", spa)
	}

	return r
}

func spaHandler(staticDir string) http.HandlerFunc {
	fsys := os.DirFS(staticDir)
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") ||
			r.URL.Path == "/uploads" || strings.HasPrefix(r.URL.Path, "/uploads/") {
			http.NotFound(w, r)
			return
		}

		reqPath := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if reqPath != "" && reqPath != "index.html" {
			if info, err := fs.Stat(fsys, reqPath); err == nil && !info.IsDir() {
				if strings.HasPrefix(reqPath, "assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				}
				http.ServeFileFS(w, r, fsys, reqPath)
				return
			}
			if strings.HasPrefix(reqPath, "assets/") {
				http.NotFound(w, r)
				return
			}
		}

		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFileFS(w, r, fsys, "index.html")
	}
}
