package pages

import (
	"app/models"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Login(r *web.Request) *web.Response {
	return inertia.Render("Login", inertia.Props{})
}

func Dashboard(r *web.Request) *web.Response {
	return inertia.Render("Dashboard", inertia.Props{
		"user": models.CurrentUser(r),
	})
}
