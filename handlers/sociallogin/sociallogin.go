package sociallogin

import (
	"cmp"
	"database/sql"
	"errors"

	"app/models"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Redirect(r *web.Request) *web.Response {
	return social.Redirect(r, social.Provider("google"))
}

func Callback(r *web.Request) *web.Response {
	profile, err := social.User(r, social.Provider("google"))
	if err != nil {
		return web.Fail(err)
	}

	email := profile.VerifiedEmail()

	if email == "" || profile.ID == "" {
		return web.Redirect("/login")
	}

	user, err := model.Query[models.User]().
		Where("provider", "=", profile.Provider).
		Where("provider_id", "=", profile.ID).
		First(r)

	if errors.Is(err, sql.ErrNoRows) {
		now := date.Now(r)

		user = models.User{
			Name:            cmp.Or(profile.Name, email),
			Email:           email,
			EmailVerifiedAt: &now,
			Provider:        &profile.Provider,
			ProviderID:      &profile.ID,
		}

		if err := model.Create(r, &user); err != nil {
			return web.Fail(err)
		}
	} else if err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/dashboard")
}

func Logout(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/login")
}
