# Laravel for Go

Validate IBAN form fields with `laraveliban.NewRule` and render formatted or masked IBANs in Laravel for Go templates.

Use a string form field so invalid IBANs surface as validation errors. Parse the field after validation
to obtain an `iban.IBAN`. Use `rule.Required` when the field must be present.

```go
check, err := laraveliban.NewRule(laraveliban.SEPAOnly())
if err != nil {
    return err
}
failures, err := validation.Validate(ctx, &form,
    rule.Field(&form.Account, rule.Required, check),
)
```

The rule accepts strings, named string types and validated `iban.IBAN` values. Laravel skips ordinary
rules for omitted and blank inputs. In validation with bound defaults enabled, a nonblank default is
checked when the submitted value is blank. The default failure message is
`The :attribute must be a valid IBAN.`

| Option | Effect |
| --- | --- |
| `MachineFormatOnly()` | Requires uppercase electronic form |
| `Countries("BE", "NL")` | Allows only the listed registered prefixes |
| `SEPAOnly()` | Requires a country in the SEPA geographical scope |
| `EUMemberOnly()` | Requires an EU member state |
| `VerifyNationalChecksum()` | Checks national digits when a rule applies |
| `RequireNationalChecksum()` | Requires an applicable national rule to pass |
| `Message(template)` | Replaces the default failure message |

The filters combine with AND. Both national-check options apply the Dutch legacy eleven-test, which
some accounts issued since July 2020 can fail.

Add `laraveliban.New()` to `laravel.Options.Packages` to register template functions.

| Function | Example output |
| --- | --- |
| `ibanHuman` | `BE68 5390 0754 7034` |
| `ibanObfuscated` | `BE** **** **** 7034` |
| `ibanMachine` | `BE68539007547034` |

The functions accept strings, IBAN values, IBAN pointers and `fmt.Stringer` values. Empty and nil inputs
render as empty strings. Invalid input stops template rendering with an error.
