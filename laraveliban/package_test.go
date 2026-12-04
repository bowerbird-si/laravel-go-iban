package laraveliban

import (
	"testing"
	"testing/fstest"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func TestRegisteredViewFunctions(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{New()},
		Views: fstest.MapFS{
			"account.html": {Data: []byte(`{{ibanHuman .}} | {{ibanObfuscated .}} | {{ibanMachine .}}`)},
		},
		Routes: laravel.Routes{Web: func(router *routing.Router, _ *config.Config) {
			router.Get("/account", func(*web.Request) *web.Response {
				return web.View("account", "IBAN: be68 5390-0754 7034")
			})
		}},
	})
	client.Get("/account").AssertOK().
		AssertSee("BE68 5390 0754 7034 | BE** **** **** 7034 | BE68539007547034")
}
