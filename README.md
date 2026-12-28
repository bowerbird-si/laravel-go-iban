# laravel-go-iban

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-iban/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-iban/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-iban) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-iban/) [![PHP parity: core](https://img.shields.io/badge/parity-core%20%C2%B7%20565%20fixtures-green?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT AND Unicode-3.0](https://img.shields.io/badge/licence-MIT%20AND%20Unicode--3.0-blue?style=flat)](#status-and-licence) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Independent Go implementation of the behaviour of [`globalcitizen/php-iban`](https://github.com/globalcitizen/php-iban): IBAN validation, formatting, parsing, national checksums and country registry for Go and Laravel for Go.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-iban
```

```go
package iban_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-iban"
)

func Example() {
	value, err := iban.Parse("IBAN: be68 5390-0754 7034")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(value.Human())
	fmt.Println(value.Obfuscated())
	// Output:
	// BE68 5390 0754 7034
	// BE** **** **** 7034
}
```

`Parse` accepts blanks, hyphens, lower case and a leading `IBAN:` tag. Use `ParseStrict` when the caller
must supply uppercase electronic form. Both check the registered country, length, BBAN layout and
international check digits. Account existence and ownership require independent verification. National
check digits are an optional, separate check.

## PHP parity

<!-- kit:parity -->
Follows [globalcitizen/php-iban](https://github.com/globalcitizen/php-iban) v5.03b (commit `9f4538ec9077`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| core | 59 | 10 | 38 | 11 | 565 | 2026-12-04 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-iban/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- Validation uses SWIFT's registered prefixes and current layouts. Territorial aliases and unregistered
  prefixes return an unknown-country result. SEPA follows EPC409-09 v8.0 and adds AL, MD, ME, MK and RS.
  Country names follow CLDR 49.
- Strict validation requires uppercase ASCII. International check digits must fall in the canonical
  `02`–`98` range. The MOD 97 helpers require decimal digits.
- Paper formatting normalizes first. Obfuscation requires at least six electronic characters. Checksum
  repair requires at least five.
- National checksum rules follow their documented algorithms, including canonical Belgian and MOD 97
  check pairs, the Norwegian remainder rule, and both Slovak weighted checks. Dutch accounts follow
  the legacy eleven-test by account shape. Accounts issued since July 2020 may fail that test.
- National checksum operations distinguish unsupported rules from malformed input. Go has one MOD 97
  implementation and immutable IBAN and country values.
- Bounded helpers reject raw strings over 1024 bytes. Suggestions use an independently authored
  confusion table and return `nil` for invalid lengths.

Example getters, registry effective dates, ccTLD and ISO-code mappings, parent registrars, currencies,
central-bank details and broader membership classifications are not implemented.

The [specification](design/SPEC.md#7-deliberate-differences-from-php) records the full list and authorities.
[Named fixture overrides](testdata/go-overrides.json) pin the expected Go results for affected cases.

## Provenance

This package is an independent implementation of the behaviour of
[globalcitizen/php-iban](https://github.com/globalcitizen/php-iban), which is licensed under LGPL-3.0-only. It was written from
a prose specification, public standards and black-box parity fixtures. The Go implementer did not read
the PHP source, tests or data. This package contains no code from it. The parity fixtures record the
public PHP API's output.

## Installation and configuration

See the [guide](docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-iban` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
39 tests · 565 PHP fixtures · 4 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-iban`](https://github.com/bowerbird-si/laravel-rust-iban) ([docs](https://oss.bowerbird.si/iban/)): the Rust version of this package.
- [`laravel-go-ogm`](https://github.com/bowerbird-si/laravel-go-ogm) ([docs](https://oss.bowerbird.si/go-ogm/)): structured Belgian OGM/VCS payment references paired with IBANs.
- [`laravel-go-rijksregisternummer`](https://github.com/bowerbird-si/laravel-go-rijksregisternummer): validate Belgian national register numbers in billing and HR flows.
- [`laravel-go-countries`](https://github.com/bowerbird-si/laravel-go-countries): ISO country and currency data matching IBAN country prefixes.
- [`laravel-go-credit-card`](https://github.com/bowerbird-si/laravel-go-credit-card) ([docs](https://oss.bowerbird.si/go-credit-card/)): payment card validation alongside bank-transfer IBAN checks.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Follows the behaviour of [globalcitizen/php-iban](https://github.com/globalcitizen/php-iban); see [Provenance](#provenance).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: `MIT AND Unicode-3.0`. The [MIT licence](LICENSE) covers the code. See [NOTICE](NOTICE) and [LICENSES/](LICENSES/) for bundled data.
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
