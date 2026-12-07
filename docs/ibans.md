# Working with IBANs

Parse lenient or strict IBAN input, format values for storage or display, extract BBAN parts, compute MOD 97-10 check digits and suggest typo fixes.

## Lenient and strict parsing

`iban.Parse` (and `iban.Verify`) normalise the input before checking the country, length, BBAN layout and international check digits, matching `iban.ToMachineFormat`:

1. Raw inputs over `iban.MaxInputBytes` (1024 bytes) fail immediately with `ErrInvalidLength`.
2. Leading spaces, tabs, line breaks, vertical tabs and NUL bytes are trimmed.
3. One leading `IBAN` or `IIBAN` tag (in either case) is removed.
4. Remaining ASCII letters are upper-cased and every byte other than `A`–`Z` or `0`–`9` is dropped, including spaces, hyphens, dots and non-breaking spaces.

`iban.ParseStrict` (and `iban.VerifyStrict`) skip normalisation and accept only upper-case `A`–`Z` and `0`–`9` with no separators or tag. Use strict parsing for values that must already be canonical, such as stored electronic IBANs read back from a database or message queue.

```go
package main

import (
	"errors"
	"fmt"

	"github.com/bowerbird-si/laravel-go-iban"
)

func main() {
	fmt.Println(iban.ToMachineFormat("  iban: be68-5390-0754-7034\n")) // BE68539007547034

	parsed, err := iban.Parse("be68 5390 0754 7034")
	fmt.Println(parsed.Machine(), err) // BE68539007547034 <nil>

	_, err = iban.ParseStrict("be68 5390 0754 7034")
	fmt.Println(errors.Is(err, iban.ErrInvalidFormat)) // true
	fmt.Println(iban.VerifyStrict("BE68539007547034")) // true
}
```

`ToMachineFormat` normalises arbitrary strings without validating them or enforcing `MaxInputBytes`. Always call `Parse` or `ParseStrict` before treating text as a valid IBAN.

## Output formats

| Format | `iban.IBAN` method | Raw-string helper | Example |
| --- | --- | --- | --- |
| Electronic (storage) | `Machine()`, `String()` | `ToMachineFormat(s)` | `BE68539007547034` |
| Paper (groups of four) | `Human()` | `ToHumanFormat(s)` | `BE68 5390 0754 7034` |
| Masked (display) | `Obfuscated()` | `ToObfuscatedFormat(s)` | `BE** **** **** 7034` |

The masked form keeps the two-letter country prefix and the final four characters, replacing the middle with `*` and grouping by four. Treat even masked IBANs as personal data when logging or exporting.

Prefer the methods on a parsed `iban.IBAN`: they never return an error and always operate on canonical text. The raw-string helpers exist for text that has not been parsed yet or code migrated from PHP:

- `ToHumanFormat` normalises its input via `ToMachineFormat` first and then groups characters in fours.
- `ToObfuscatedFormat` enforces `MaxInputBytes`, normalises the input and returns `ErrInvalidLength` when fewer than six electronic characters remain.

```go
human := iban.ToHumanFormat("no93-8601-1117-947")
fmt.Println(human) // NO93 8601 1117 947

masked, err := iban.ToObfuscatedFormat("be68 5390 0754 7034")
fmt.Println(masked, err) // BE** **** **** 7034 <nil>
```

## Extracting parts

A validated `iban.IBAN` exposes each structural part using the country's registered offsets. Parts that a country does not define (such as a Belgian branch identifier) return an empty string `""`.

```go
value, err := iban.Parse("BE68539007547034")
if err != nil {
	return err
}

fmt.Println(value.CountryCode())      // BE
fmt.Println(value.Checksum())         // 68
fmt.Println(value.BBAN())             // 539007547034
fmt.Println(value.Bank())             // 539
fmt.Println(value.Branch())           // ""
fmt.Println(value.Account())          // 007547034
fmt.Println(value.NationalChecksum()) // 34
```

`Account()` starts immediately after the branch identifier (or after the bank identifier when the country has no branch identifier) and runs to the end of the BBAN, so it includes any trailing national check digits.

`value.Parts()` returns all seven fields in one `iban.Parts` struct (`Country`, `Checksum`, `BBAN`, `Bank`, `Branch`, `Account`, `NationalChecksum`).

When you need components from unvalidated or partial input (for example while inspecting a draft number whose check digits are still `00`), use `iban.ExtractParts` or the individual helpers (`CountryPart`, `ChecksumPart`, `BBANPart`, `BankPart`, `BranchPart`, `AccountPart`, `NationalChecksumPart`):

```go
parts := iban.ExtractParts("be00 5390 0754 7034")
fmt.Println(parts.Country, parts.Checksum, parts.Bank) // BE 00 539
```

`ExtractParts` returns an empty `Parts{}` when the raw input exceeds `MaxInputBytes`, and leaves country-specific fields empty for unregistered prefixes or inputs shorter than a field's offset range.

## International check digits

These helpers implement ISO 13616 international check digits using ISO/IEC 7064 MOD 97-10. They verify the header (5–34 characters starting with two letters) and check-digit arithmetic without validating the country registry or BBAN layout—use `Parse` or `Verify` for full validation.

| Function or method | Returns |
| --- | --- |
| `VerifyChecksum(s)` | `true` when check digits are `02`–`98` and MOD 97-10 remainder is `1` |
| `FindChecksum(s)` | Two-digit check string (`02`–`98`), ignoring the input's existing check digits |
| `SetChecksum(s)` | Electronic IBAN string with recalculated international check digits |
| `value.WithChecksum()` | New `iban.IBAN` with recalculated international check digits |
| `ChecksumStringReplace(s)` | Input with upper-case `A`–`Z` replaced by `10`–`35` |
| `Mod97(digits)` | Remainder modulo 97 (`0`–`96`) for 1–1024 ASCII decimal digits |
| `IsMod97One(digits)` | `true` when `Mod97(digits)` succeeds with remainder `1` |

```go
fmt.Println(iban.VerifyChecksum("BE68539007547034")) // true

digits, err := iban.FindChecksum("BE00539007547034")
fmt.Println(digits, err) // 68 <nil>

fixed, err := iban.SetChecksum("be99 5390 0754 7034")
fmt.Println(fixed, err) // BE68539007547034 <nil>

rem, err := iban.Mod97("539007547034111400")
fmt.Println(rem, err) // 30 <nil>
```

Generated check digits are always in `02`–`98`. Values `00`, `01` and `99` cannot be produced by `98 - (n mod 97)` (ISO 13616-1:2020 §6.3.3), so `VerifyChecksum`, `Parse` and `ParseStrict` reject them even if the remainder happens to be `1`.

`Mod97` computes the remainder one digit at a time without arbitrary-precision integers. It returns `ErrInvalidLength` above 1024 bytes and `ErrInvalidFormat` for an empty string or any non-digit byte.

## Typo suggestions

`iban.MistranscriptionSuggestions` helps when an account number copied from paper or OCR fails validation. It tests plausible visual look-alike substitutions (such as `0`/`O`/`D`/`Q`, `1`/`7`/`I`/`L`, `2`/`Z`, `3`/`8`/`B`, `5`/`S`, `6`/`B`/`G`, `9`/`G`/`Q`, `C`/`G`/`O`, `E`/`F`, `M`/`N`/`W`, `U`/`J`/`V`/`W`/`Y`) and returns every candidate that passes `ParseStrict`, without duplicates:

```go
single := iban.MistranscriptionSuggestions("BE68539O07547034")
fmt.Println(len(single), single[0].Machine()) // 1 BE68539007547034

repeated := iban.MistranscriptionSuggestions("BE68 539O O754 7O34")
fmt.Println(len(repeated), repeated[0].Machine()) // 1 BE68539007547034
```

The search first tries single-character replacements across each position, then replaces all occurrences of any character appearing at least twice. It returns `nil` when the input exceeds `MaxInputBytes`, normalises to fewer than 5 or more than 34 characters, or is already valid. Always present suggestions for human confirmation rather than replacing a customer's IBAN automatically.

## Next steps

- Inspect the 89-country registry, SWIFT layouts and BBAN offsets in [Countries](countries.md).
- Verify or calculate domestic bank check digits in [National check digits](national-check-digits.md).
- Wire form validation and template helpers in [Laravel for Go](laravel.md).
