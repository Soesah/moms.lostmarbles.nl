package main

import (
	"context"
	"log"
	"net/http"
	"time"

	gcs "cloud.google.com/go/storage"
	"github.com/Soesah/moms.lostmarbles.nl/api/storage"
	"github.com/Soesah/moms.lostmarbles.nl/server/config"
	"github.com/Soesah/moms.lostmarbles.nl/server/handlers"
	"github.com/Soesah/moms.lostmarbles.nl/server/middlewares"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"google.golang.org/api/option"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	config.Init()
	conf := config.Get()

	var store storage.Store
	if conf.IsDev() {
		store = storage.NewFileStore("./data")
	} else {
		client, err := gcs.NewClient(context.Background(), option.WithScopes(gcs.ScopeReadWrite))
		if err != nil {
			return err
		}
		defer func() {
			if err := client.Close(); err != nil {
				log.Printf("Close GCS client: %v", err)
			}
		}()
		store = storage.NewGCSStore(client, conf.BucketName)
	}

	r := newRouter(store)
	http.Handle("/", r)

	if conf.IsDev() {
		log.Printf("Dev server listening on port %d", 8182)
		return http.ListenAndServe(":8182", r)
	}
	return http.ListenAndServe(":8080", r)
}

func newRouter(store storage.Store) http.Handler {
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(storage.WithStore(r.Context(), store)))
		})
	})

	r.Route("/api", func(r chi.Router) {
		r.Use(middleware.Compress(5))
		r.Use(middleware.RequestID)
		r.Use(middleware.Logger)
		r.Use(middleware.Recoverer)
		r.Use(middleware.Timeout(60 * time.Second))
		r.Use(middleware.RedirectSlashes)

		r.Get("/recipe-config.json", handlers.GetRecipeConfig)

		r.Route("/recipe", func(r chi.Router) {
			r.Get("/new", handlers.GetNewRecipes)
			r.With(middlewares.NoCache, middlewares.AdminContext).Get("/convert", handlers.ConvertRecipes)
			r.Group(func(r chi.Router) {
				r.Use(middlewares.CookContext)
				r.Get("/", handlers.GetRecipeList)
				r.Get("/{id}", handlers.GetRecipe)
				r.Get("/{id}/xml", handlers.GetRecipeXML)
				r.Group(func(r chi.Router) {
					r.Use(middlewares.NoCache)
					r.Use(middlewares.ChefContext)
					r.Post("/", handlers.AddRecipe)
					r.Put("/{id}/note", handlers.AddNoteToRecipe)
					r.Put("/{id}", handlers.UpdateRecipe)
				})
				r.Group(func(r chi.Router) {
					r.Use(middlewares.NoCache)
					r.Use(middlewares.AdminContext)
					r.Delete("/{id}", handlers.DeleteRecipe)
				})
			})
		})

		r.Route("/changes", func(r chi.Router) {
			r.Get("/latest", handlers.GetLatestChange)
			r.Group(func(r chi.Router) {
				r.Use(middlewares.CookContext)
				r.Get("/{id}", handlers.GetRecipeChanges)
			})
		})

		r.Route("/category", func(r chi.Router) {
			r.Get("/", handlers.GetCategoryList)

			r.Group(func(r chi.Router) {
				r.Use(middlewares.NoCache)
				r.Use(middlewares.ChefContext)
				r.Post("/", handlers.CreateCategory)
				r.Get("/{id}", handlers.GetCategory)
				r.Put("/{id}", handlers.UpdateCategory)
				r.Delete("/{id}", handlers.DeleteCategory)
			})
		})

		r.Route("/menu", func(r chi.Router) {
			r.Get("/id/{id}", handlers.GetMenu)
			r.Get("/{year}/{week}", handlers.GetMenu)
			r.Get("/ingredient", handlers.GetIngredients)
			r.Get("/ingredient/{id}", handlers.GetIngredient)
			r.Get("/meal", handlers.GetMeals)
			r.Get("/meal/{id}/statistics", handlers.GetMealStatistics)
			r.Group(func(r chi.Router) {
				r.Use(middlewares.NoCache, middlewares.ChefContext)
				r.Get("/analyze", handlers.GetFirstNotAnalyzed)
				r.Put("/analyze/{id}", handlers.UpdateAnalyzed)
				r.Post("/", handlers.CreateMenu)
				r.Put("/", handlers.UpdateMenu)
				r.Delete("/{id}", handlers.RemoveMenu)
				r.Post("/ingredient", handlers.CreateIngredient)
				r.Put("/ingredient", handlers.UpdateIngredient)
				r.Delete("/ingredient/{id}", handlers.RemoveIngredient)
				r.Post("/meal", handlers.CreateMeal)
				r.Put("/meal", handlers.UpdateMeal)
				r.Delete("/meal/{id}", handlers.RemoveMeal)
			})
			r.With(middlewares.NoCache, middlewares.AdminContext).Get("/update", handlers.UpdateMenus)
		})

		r.Route("/user", func(r chi.Router) {
			r.Use(middlewares.CookContext)
			r.Get("/", handlers.GetUserList)

			r.Group(func(r chi.Router) {
				r.Use(middlewares.NoCache)
				r.Use(middlewares.AdminContext)
				r.Post("/", handlers.CreateUser)
				r.Get("/{id}", handlers.GetUser)
				r.Put("/{id}", handlers.UpdateUser)
				r.Delete("/{id}", handlers.DeleteUser)
			})
		})

		r.Route("/editor", func(r chi.Router) {
			r.Use(middlewares.NoCache)
			r.Use(middlewares.AdminContext)
			r.Get("/xml/recipe.xml", handlers.XML)
		})

		r.Route("/auth", func(r chi.Router) {
			r.Get("/", handlers.GetAuth)
			r.Post("/login/{type}", handlers.Login)
			r.Get("/logout", handlers.Logout)
			r.With(middlewares.NoCache, middlewares.AdminContext).Get("/clear-stale-sessions", handlers.ClearStaleSessions)
		})
	})

	// static
	r.Group(func(r chi.Router) {
		r.Use(middlewares.Cache(24 * time.Hour))
		handlers.ServeDir(r, "/assets/*", http.Dir("./dist/assets"))
		handlers.ServeDir(r, "/js/*", http.Dir("./dist/js"))
		handlers.ServeDir(r, "/css/*", http.Dir("./dist/css"))
		handlers.ServeDir(r, "/fonts/*", http.Dir("./dist/fonts"))
		handlers.ServeDir(r, "/img/*", http.Dir("./public/img"))
		handlers.ServeFile(r, "/favicon.ico*", "./dist/favicon.ico")
		handlers.ServeFile(r, "/*", "./dist/index.html")
	})

	r.Group(func(r chi.Router) {
		r.Get("/*", handlers.RootHandler)
	})

	return r
}
