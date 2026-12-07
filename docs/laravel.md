# Laravel for Go

Validate IBAN form fields with `laraveliban.NewRule` and render formatted or masked IBANs in Laravel for Go templates.

## Validate form fields

Bind the incoming field as a `string` so malformed input surfaces as a validation failure instead of failing request decoding. Add `rule.Required` when the field is mandatory, then call `iban.Parse` after validation passes to obtain a typed `iban.IBAN`:

```go
package main

import (
	"context"
	"fmt"

	"github.com/bowerbird-si/laravel-go-iban"
	"github.com/bowerbird-si/laravel-go-iban/laraveliban"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type PayoutForm struct {
	Account string `json:"account"`
}

func validatePayout(ctx context.Context, form *PayoutForm) (iban.IBAN, error) {
	check, err := laraveliban.NewRule(laraveliban.SEPAOnly())
	if err != nil {
		return iban.IBAN{}, err
	}
	failures, err := validation.Validate(ctx, form,
		rule.Field(&form.Account, rule.Required, check),
	)
	if err != nil {
		return iban.IBAN{}, err
	}
	if len(failures) > 0 {
		return iban.IBAN{}, fmt.Errorf("%s", failures.Messages("account")[0])
	}
	return iban.Parse(form.Account)
}
```

The rule accepts `string`, named string types (`type AccountInput string`) and nonzero `iban.IBAN` values. A zero `iban.IBAN`, number, boolean or `[]byte` fails validation. Because a typed `iban.IBAN` is already normalised, `MachineFormatOnly()` cannot detect spaces or lowercase in the original request unless you bind a `string`.

Laravel skips ordinary rules for omitted and blank inputs (including blank strings longer than 1024 bytes). When validation runs with bound defaults enabled, a nonblank default is checked when the submitted value is blank. The default failure message is `The :attribute must be a valid IBAN.`

## Rule options

| Option | Effect |
| --- | --- |
| `MachineFormatOnly()` | Requires canonical upper-case electronic form (`iban.ParseStrict`) |
| `Countries("BE", "NL")` | Allows only the listed registered country prefixes (case-insensitive) |
| `SEPAOnly()` | Requires a country in the SEPA geographical scope |
| `EUMemberOnly()` | Requires an EU member state |
| `VerifyNationalChecksum()` | Rejects `NationalChecksumInvalid`; allows `NationalChecksumValid` and `NationalChecksumUnsupported` |
| `RequireNationalChecksum()` | Requires `NationalChecksumValid`; rejects both `Invalid` and `Unsupported` |
| `Message(template)` | Replaces the default failure message (`:attribute` is filled from the field label) |

All options combine with logical AND. Passing multiple `Countries(...)` options intersects their allowed sets rather than unioning them.

`NewRule` validates its options up front and returns an error if any option is `nil`, if `Countries` receives no codes or an unregistered prefix (`iban.ErrUnknownCountry`), or if `Message` receives an empty string.

Combine `Countries` with `RequireNationalChecksum()` when a workflow only accepts countries that have a national rule, such as Belgian direct debits:

```go
belgianRule, err := laraveliban.NewRule(
	laraveliban.Countries("BE"),
	laraveliban.RequireNationalChecksum(),
	laraveliban.Message("Enter a Belgian bank account for :attribute."),
)
if err != nil {
	return err
}
_ = belgianRule
```

Both `VerifyNationalChecksum()` and `RequireNationalChecksum()` apply the Dutch legacy eleven-test, which some accounts issued since July 2020 fail. See [National check digits](national-check-digits.md) for the full list of supported domestic rules.

## Register template functions

Add `laraveliban.New()` to `laravel.Options.Packages` to register the three IBAN view helpers with Laravel's HTML template engine:

```go
app, err := laravel.New(laravel.Options{
	Packages: []laravel.Package{laraveliban.New()},
})
if err != nil {
	return err
}
_ = app
```

| Template function | Input `be68 5390 0754 7034` | Empty or `nil` input | Invalid input |
| --- | --- | --- | --- |
| `ibanHuman` | `BE68 5390 0754 7034` | `""` | Render error |
| `ibanObfuscated` | `BE** **** **** 7034` | `""` | Render error |
| `ibanMachine` | `BE68539007547034` | `""` | Render error |

Call them in Go HTML templates with a `string`, `iban.IBAN`, `*iban.IBAN` or `fmt.Stringer` value:

```html
<p>Account: {{ibanObfuscated .Account}}</p>
<p data-iban="{{ibanMachine .Account}}">Paper copy: {{ibanHuman .Account}}</p>
```

Empty strings and `nil` pointers render as empty text. An invalid IBAN string or an unsupported value type returns an error (`iban.ErrInvalidFormat` for unsupported types) and aborts template rendering, so validate account numbers before passing them to a view.

## Next steps

- Review all parsing, formatting and MOD 97-10 helpers in [Working with IBANs](ibans.md).
- Inspect domestic check rules in [National check digits](national-check-digits.md).
- Copy tested validation and template recipes from the [Cookbook](cookbook.md).
- Look up common rule and template errors in [Troubleshooting](troubleshooting.md).
