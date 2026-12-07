# Countries

Look up any of the 89 registered IBAN countries to inspect electronic lengths, SWIFT BBAN patterns, identifier offsets, SEPA scope and EU membership.

## The registry

`laravel-go-iban` embeds the 89 prefixes from **SWIFT IBAN Registry Release 103** (September 2026). Parsing an unregistered two-letter prefix returns `iban.ErrUnknownCountry`. Territories that issue IBANs under a parent country use the parent's prefix:

- French overseas departments and territories use `FR`.
- The Åland Islands use `FI`.
- Guernsey, Jersey and the Isle of Man use `GB`.

English country names come from **Unicode CLDR 49.0.0**, SEPA scope follows **EPC409-09 v8.0**, and EU membership follows the European Union official member list. Every entry in the registry is immutable and has zero runtime allocation on lookup.

## Look up and iterate countries

`iban.LookupCountry` takes an exact two-letter ASCII code in either case and returns `(iban.Country, bool)`. Leading or trailing whitespace or longer codes return `false`. `iban.Countries()` returns an `iter.Seq[string]` that yields all 89 prefixes in ascending alphabetical order, and a parsed `iban.IBAN` returns its own entry via `value.Country()`.

```go
package main

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-iban"
)

func main() {
	belgium, ok := iban.LookupCountry("be")
	if !ok {
		return
	}

	fmt.Println(belgium.Code())                    // BE
	fmt.Println(belgium.Name())                    // Belgium
	fmt.Println(belgium.IBANLength())              // 16
	fmt.Println(belgium.BBANLength())              // 12
	fmt.Println(belgium.BBANFormatSWIFT())         // 3!n7!n2!n
	fmt.Println(belgium.IBANFormatSWIFT())         // BE2!n3!n7!n2!n
	fmt.Println(belgium.BankIDOffsets())           // {0 2 true}
	fmt.Println(belgium.NationalChecksumOffsets()) // {10 11 true}
	fmt.Println(belgium.SEPA())                    // true
	fmt.Println(belgium.IsEUMember())              // true

	_, found := iban.LookupCountry("ZZ")
	fmt.Println(found) // false
}
```

Iterate `iban.Countries()` with a standard Go `range` loop to build country pickers or filter by SEPA or EU status:

```go
sepaCount := 0
for code := range iban.Countries() {
	country, _ := iban.LookupCountry(code)
	if country.SEPA() {
		sepaCount++
	}
}
fmt.Println(sepaCount)
```

## `Country` methods

| Method | Returns |
| --- | --- |
| `Code()` | Two-letter upper-case prefix, such as `"BE"` |
| `Name()` | English CLDR country name, such as `"Belgium"` |
| `IBANLength()`, `BBANLength()` | Registered electronic lengths (`int`) |
| `IBANFormatSWIFT()`, `BBANFormatSWIFT()` | SWIFT structure notation, such as `"BE2!n3!n7!n2!n"` and `"3!n7!n2!n"` |
| `IBANFormatRegex()`, `BBANFormatRegex()` | Anchored Go-compatible regular expressions with one capture group per SWIFT element |
| `BankIDOffsets()` | `iban.OffsetRange` (`Start`, `Stop`, `Valid`) for the bank identifier inside the BBAN |
| `BranchIDOffsets()` | `iban.OffsetRange` for the branch identifier inside the BBAN |
| `NationalChecksumOffsets()` | `iban.OffsetRange` for the national check digits inside the BBAN |
| `SEPA()` | `true` when the country is in the SEPA geographical scope |
| `IsEUMember()` | `true` when the country is an EU member state |
| `SWIFTOfficial()` | `true` for every registered entry (`false` on a zero `Country{}`) |

## SWIFT notation, offsets and regex caveats

- **SWIFT notation:** `n` denotes ASCII digits (`0`–`9`), `a` denotes upper-case ASCII letters (`A`–`Z`), and `c` denotes alphanumeric characters (`A`–`Z`, `0`–`9`). Each segment has a fixed width such as `3!n`.
- **Inclusive zero-based offsets:** `OffsetRange{Start, Stop, Valid}` indexes into the BBAN (starting at index `0` right after the 4-character IBAN header) and includes both `Start` and `Stop`. Always check `offsets.Valid` before slicing a BBAN; countries without a branch or national check position return `OffsetRange{Valid: false}`.
- **Regex `c` class vs `ParseStrict`:** `BBANFormatRegex()` and `IBANFormatRegex()` render `c` elements as `[A-Za-z0-9]` to match `php-iban`, whereas `ParseStrict` requires upper-case letters only. Do not substitute these regexes for `iban.ParseStrict`.
- **SEPA vs EU:** SEPA and EU membership are independent flags—for example, the United Kingdom (`GB`), Switzerland (`CH`) and Norway (`NO`) have `SEPA() == true` and `IsEUMember() == false`. A `SEPA()` flag describes geographical scope and does not guarantee that a specific bank or account participates in a given SEPA payment scheme.

## Next steps

- Parse, format and extract parts from IBANs in [Working with IBANs](ibans.md).
- Restrict form fields by country, SEPA or EU status in [Laravel for Go](laravel.md).
- Copy country-picker examples from the [Cookbook](cookbook.md).
