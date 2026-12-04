package laraveliban

import (
	"context"
	"fmt"
	"html/template"
	"reflect"

	"github.com/bowerbird-si/laravel-go-iban"
	"go.laravel.com"
)

// Option is reserved for future package configuration. Use New() with no options.
type Option interface{ option() }

// Package registers IBAN view helpers with Laravel.
type Package struct{}

// New constructs the package for application registration.
func New(_ ...Option) Package { return Package{} }

var _ laravel.Package = Package{}

// Register adds the ibanHuman, ibanObfuscated and ibanMachine template functions.
func (Package) Register(app *laravel.Registrar) error {
	app.ViewFuncs(func(context.Context) template.FuncMap {
		return template.FuncMap{
			"ibanHuman":      formatView(iban.IBAN.Human),
			"ibanObfuscated": formatView(iban.IBAN.Obfuscated),
			"ibanMachine":    formatView(iban.IBAN.Machine),
		}
	})
	return nil
}

func formatView(format func(iban.IBAN) string) func(any) (string, error) {
	return func(value any) (string, error) {
		v := reflect.ValueOf(value)
		if value == nil || v.Kind() == reflect.Pointer && v.IsNil() {
			return "", nil
		}
		switch typed := value.(type) {
		case iban.IBAN:
			return format(typed), nil
		case *iban.IBAN:
			return format(*typed), nil
		case string:
			return formatText(typed, format)
		case fmt.Stringer:
			return formatText(typed.String(), format)
		default:
			return "", iban.ErrInvalidFormat
		}
	}
}

func formatText(text string, format func(iban.IBAN) string) (string, error) {
	if text == "" {
		return "", nil
	}
	value, err := iban.Parse(text)
	if err != nil {
		return "", err
	}
	return format(value), nil
}
