package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/categories"
	"app/handlers/pages"
	"app/handlers/sociallogin"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Middleware(auth.RedirectIfAuthenticated{}).
		Group(func(route *routing.Router) {
			route.Get("/login", pages.Login).Name("login")

			route.Get("/auth/google/redirect", sociallogin.Redirect)
			route.Get("/auth/google/callback", sociallogin.Callback)

			route.Get("/categories", categories.Index).Name("categories.index")
			route.Post("/categories", categories.Store).Name("categories.store")
		})

	route.Middleware(auth.Authenticate{}).
		Group(func(route *routing.Router) {
			route.Get("/dashboard", pages.Dashboard).Name("dashboard")
			route.Post("/logout", sociallogin.Logout)
		})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
