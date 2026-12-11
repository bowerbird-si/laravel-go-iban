# Getting started

Install `laravel-go-iban`, parse pasted account numbers into a comparable `iban.IBAN` value, format output and verify national check digits.

## Install

Requires Go 1.27 or later:

```sh
go get github.com/bowerbird-si/laravel-go-iban
```

The root package `iban` uses only the Go standard library. The [Laravel for Go adapter](laravel.md) lives in `github.com/bowerbird-si/laravel-go-iban/laraveliban` and requires `go.laravel.com` v0.3.0.

## Parse and display

`iban.Parse` accepts spaces, hyphens, mixed case and a leading `IBAN:` tag, then validates the country, length, registered BBAN layout and MOD 97-10 international check digits:

```go
package main

import (
	"fmt"
	"log"

	"github.com/bowerbird-si/laravel-go-iban"
)

func main() {
	account, err := iban.Parse("IBAN: be68 5390-0754 7034")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(account.Machine())    // BE68539007547034
	fmt.Println(account.Human())      // BE68 5390 0754 7034
	fmt.Println(account.Obfuscated()) // BE** **** **** 7034
}
```

Use `iban.ParseStrict` when input must already be canonical upper-case electronic form. `iban.Verify` and `iban.VerifyStrict` run the same checks and return a `bool`. Parsing verifies structure and check digits only—account issuance, ownership and status require verification with the bank or payment provider.

## Distinguish failures safely

Match sentinel errors with `errors.Is`. Error messages never repeat the submitted account number, so they are safe to log:

```go
_, err := iban.Parse("BE68 5390 0754 7035")
if errors.Is(err, iban.ErrInvalidChecksum) {
	fmt.Println("check digits do not match")
}
```

The five parse errors are `ErrInvalidLength`, `ErrInvalidFormat`, `ErrUnknownCountry`, `ErrInvalidStructure` and `ErrInvalidChecksum`. Use `Obfuscated()` when logs or screens need a reference, and treat even masked accounts as personal data.

## Inspect parts and country metadata

A parsed `iban.IBAN` exposes its country entry and BBAN components without reparsing:

```go
account, _ := iban.Parse("BE68539007547034")
country := account.Country()

fmt.Println(country.Name(), country.SEPA(), country.IsEUMember()) // Belgium true true
fmt.Println(account.Bank(), account.Account())                    // 539 007547034
```

`Account()` runs to the end of the BBAN and may include trailing national check digits. Use `iban.LookupCountry("be")` and `iban.Countries()` to inspect all 89 registered countries directly.

## Check national digits and typo suggestions

`iban.Parse` checks only international check digits. Run `VerifyNationalChecksum` explicitly when you need domestic bank checks, and use `MistranscriptionSuggestions` to surface plausible visual typo candidates for user confirmation:

```go
account, _ := iban.Parse("BE68539007547034")
fmt.Println(account.VerifyNationalChecksum() == iban.NationalChecksumValid) // true

suggestions := iban.MistranscriptionSuggestions("BE68 539O 0754 7O34")
fmt.Println(len(suggestions), suggestions[0].Machine()) // 1 BE68539007547034
```

Dutch accounts use the legacy eleven-test, which some accounts issued since July 2020 fail. Validation, extraction and suggestion helpers cap raw input at `iban.MaxInputBytes` (1024 bytes).

## Store the electronic form

`iban.IBAN` compares with `==` and implements `encoding.TextMarshaler`, `encoding.TextUnmarshaler`, `json.Marshaler`, `json.Unmarshaler`, `sql.Scanner` and `driver.Valuer`. It encodes as upper-case electronic text, while the zero value encodes as an empty JSON string and SQL `NULL`:

```go
type Payee struct {
	Account iban.IBAN `json:"account"`
}

account, _ := iban.Parse("be68 5390 0754 7034")
raw, _ := json.Marshal(Payee{Account: account})
fmt.Println(string(raw)) // {"account":"BE68539007547034"}
```

Failed decoders leave the target `iban.IBAN` unchanged.

## Next steps

- Learn every parsing, formatting, MOD 97-10 and suggestion helper in [Working with IBANs](ibans.md).
- Explore the 89-country registry in [Countries](countries.md).
- Review every domestic check algorithm in [National check digits](national-check-digits.md).
- Add form validation rules and template helpers in [Laravel for Go](laravel.md).
- Copy tested storage and intake patterns from the [Cookbook](cookbook.md).
