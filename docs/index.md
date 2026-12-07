# laravel-go-iban

IBAN validation, formatting, national check digits, and country lookup for Go and Laravel for Go.

Go port of [`globalcitizen/php-iban`](https://github.com/globalcitizen/php-iban). The root package `iban` uses the Go standard library and gives you a comparable `iban.IBAN` value. The `laraveliban` package adds a validation rule and template functions for Laravel for Go.

## Start

| If you want to… | Read |
| --- | --- |
| Install the package and use it for the first time | [Getting started](getting-started.md) |

## Guides

| If you want to… | Read |
| --- | --- |
| Parse lenient or strict IBANs, format output, extract parts, run MOD 97-10 and suggest typo fixes | [Working with IBANs](ibans.md) |
| Look up the 89 registered countries, SWIFT patterns, offsets, SEPA scope and EU membership | [Countries](countries.md) |
| Verify, compute or repair domestic check digits embedded in the BBAN | [National check digits](national-check-digits.md) |
| Validate form fields and format IBANs in Laravel for Go templates | [Laravel for Go](laravel.md) |

## Cookbook

| If you want to… | Read |
| --- | --- |
| Copy tested recipes for storing IBANs, form validation, national check digits, country pickers and masked output | [Cookbook](cookbook.md) |

## Reference

| If you want to… | Read |
| --- | --- |
| Look up every sentinel error, the order of checks and common validation problems | [Troubleshooting](troubleshooting.md) |

## Migrating

| If you want to… | Read |
| --- | --- |
| Find the Go equivalent of a PHP call | [Migrating from PHP](migrating-from-php.md) |

Community package, not affiliated with Laravel.
