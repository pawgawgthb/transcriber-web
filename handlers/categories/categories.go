package categories

import (
	"app/models"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type StoreCategory struct {
	Name string `json:"name"`
}

func (f *StoreCategory) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if user == nil {
		return web.Redirect("/login")
	}

	categories, err := model.Query[models.Category]().
		WhereEq("user_id", user.ID).
		OrderBy("name").
		Get(r)

	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Categories/Index", inertia.Props{
		"categories": categories,
	})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if user == nil {
		return web.Redirect("/login")
	}

	form, err := r.Validate[StoreCategory]()
	if err != nil {
		return web.Fail(err)
	}

	_, created, err := model.FirstOrCreate[models.Category](r,
		db.Values{
			"user_id": user.ID,
			"name":    form.Name,
		},
		nil,
	)

	if err != nil {
		return web.Fail(err)
	}

	if !created {
		return web.Invalid("name", "This category already exists.")
	}

	return web.Redirect("/categories")
}
