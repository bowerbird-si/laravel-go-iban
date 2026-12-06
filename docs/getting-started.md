# Getting started

Install the module with Go 1.27 or later.

```sh
go get github.com/bowerbird-si/laravel-go-iban
```

The root package is `iban` and uses the Go standard library. The [Laravel for Go adapter](laravel.md)
lives in `laraveliban`.

## Parse and display

```go
value, err := iban.Parse("IBAN: be68 5390-0754 7034")
if err != nil {
    return err
}
fmt.Println(value.Human())      // BE68 5390 0754 7034
fmt.Println(value.Obfuscated()) // BE** **** **** 7034
```

Use `ParseStrict` for uppercase electronic form. `Verify` and `VerifyStrict` report the same checks as a
boolean. Parsing checks the country, length, registered BBAN layout and MOD 97-10 check digits. Account
issuance, ownership and status require verification with the bank or a payment service.

Use `errors.Is` with `ErrInvalidLength`, `ErrInvalidFormat`, `ErrUnknownCountry`, `ErrInvalidStructure` or
`ErrInvalidChecksum` to distinguish failures. The errors omit the submitted account number. Use
`Obfuscated` for display or logs that need an account reference, and treat even the masked value as
personal data.

The value exposes its country, bank, branch and account components. The account runs to the end of the
BBAN and may include the national check digits. `LookupCountry("be")` returns the registered layout and
metadata, and `Countries()` iterates registered prefixes in ascending order.

## National digits and typing mistakes

Call `VerifyNationalChecksum` explicitly when you need the domestic check. It distinguishes valid,
invalid and unsupported rules. Dutch banks may issue accounts that fail the legacy eleven-test.
`SetNationalChecksum` repairs both sets of check digits where the domestic rule supports calculation.
Use `SetChecksum` to regenerate the international check digits only.

`MistranscriptionSuggestions` returns validated candidates for plausible visual substitutions, such
as `O` for `0`. Confirm a suggested number with the account holder before using it.

Validation, component extraction and suggestions bound raw input at `MaxInputBytes` (1024 bytes).
`ToMachineFormat`, `ToHumanFormat` and `ChecksumStringReplace` process arbitrary byte strings in linear
time.

## Store the electronic form

`IBAN` supports text, JSON and SQL. It encodes as the uppercase electronic form. A zero value encodes as
an empty JSON string and SQL NULL. Decoders leave an existing value intact on error.

## Next steps

- Validate form fields and format IBANs in templates in [Laravel for Go](laravel.md).
- Copy tested storage, country-picker, and masking recipes from the [Cookbook](cookbook.md).
- Look up every sentinel error in [Troubleshooting](troubleshooting.md).
