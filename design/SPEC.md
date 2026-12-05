# Behaviour Specification: `laravel-go-iban`

## 1. Purpose, Scope, and Two-Session Process

`github.com/bowerbird-si/laravel-go-iban` is an independent, MIT-licensed Go implementation of the
observable behaviour of `globalcitizen/php-iban` (release `v5.03b`, commit
`9f4538ec90777770b12844ba2d12b99ff649263d`) for Go and Laravel for Go (`go.laravel.com` `v0.2.x`,
Go 1.27+).

### Scope

The module accounts for all **59 public abilities** of `globalcitizen/php-iban` `v5.03b` listed in
Section 3. The matrix tracks implementation as covered, diverged or planned. The v0.1.0 registry
scope below identifies the country getters planned for this release. Section 7 explains deliberate
differences from PHP.

- IBAN validation (relaxed normalization and strict electronic format);
- normalization and presentation formatting (electronic/machine, 4-character paper grouping, obfuscated);
- ISO/IEC 7064 MOD 97-10 check-digit verification, calculation, replacement, and letter substitution;
- structural component extraction (country, check digits, BBAN, bank, branch, account, national check
  digits);
- national check-digit verification, calculation, and setting for the countries that publish a rule;
- mistranscription suggestions for mistyped IBANs;
- country registry queries covering structure, offsets, examples, and public metadata;
- immutable Go value types replacing PHP's object-oriented wrapper classes, plus a Laravel for Go adapter
  (validation rule and template helpers).

**Explicit non-goal — BIC / SWIFT codes:** `globalcitizen/php-iban` `v5.03b` contains no BIC (ISO 9362)
validation, lookup, or formatting. BIC support is out of scope.

### Independent Implementation Boundary

`globalcitizen/php-iban` is licensed `LGPL-3.0-only`; `laravel-go-iban` ships under MIT. The port follows
the two-session process for independent implementations in `.agents/skills/port-package/SKILL.md`:

1. **Spec writer (this document):** describes observable behaviour, inputs, outputs, edge cases, errors,
   defaults, and public specifications in plain prose and tables. It contains no code from
   `globalcitizen/php-iban`, no pseudocode that follows its structure, no private names from it, and no
   tables or data copied from it.
2. **Implementer (a separate session):** never reads `globalcitizen/php-iban`'s source files, test
   scripts, or data files. It works from this document, the public standards cited in Section 2, the
   PHP package's published documentation, and the black-box PHP parity fixtures synced into
   `testdata/conformance/` (Section 6).
3. **Notices that stay:** the MIT `LICENSE`; the `NOTICE` stating that this is an independent
   implementation containing no code from `globalcitizen/php-iban`; and the README `## Provenance`
   section saying the same.
4. **Questions during implementation:** when an edge case is unclear, the implementer does not inspect
   the PHP source. It asks a spec writer, who answers in prose here or adds a black-box case to the
   shared fixture set.
5. If the implementer reads the PHP source by accident, it stops and records it in the log in Section 8.
   The spec writer then reviews everything written since and removes whatever may be derived from the
   source; a new implementer, who has not read it, continues.

---

## 2. Public Standards and Data Sources

### 2.1 Normative Standards

| Standard | Authority | What it governs here |
| --- | --- | --- |
| ISO 13616-1:2020 (`https://www.iso.org/standard/81090.html`; public preview of clauses 1–7: `https://cdn.standards.iteh.ai/samples/81090/ab77d634b898429f99ee4b13ab8ffe8a/ISO-13616-1-2020.pdf`) | ISO | Structure `2!a2!n30c`: 2 uppercase country letters, 2 numeric check digits, then a fixed-length BBAN per country (at most 30 characters). §4 defines `n` = digits, `a` = uppercase letters, `c` = upper- and lower-case alphanumeric. §5 lets the BBAN contain upper- and lower-case letters and digits, with no separators. §6.2 checks with MOD 97-10 (`A`=10 … `Z`=35, remainder 1 is valid). §6.3 generates the check digits; its Note states they can only be in the range `02`–`98`. |
| ISO 13616-2:2020 (`https://www.iso.org/standard/81091.html`) | ISO | The Registration Authority (SWIFT) and the ISO 13616 IBAN Registry. |
| ISO/IEC 7064:2003, MOD 97-10 | ISO / IEC | The check-character system used by §6 of ISO 13616-1 and by several national account-number rules. |
| ECBS EBS 204 / SIG203 V3.2 (public copy: `https://www.fisg.it/funzioni/php-iban/docs/ECBS%20standard%20implementation%20guidelines%20SIG203V3.2.pdf`) | European Committee for Banking Standards | European practice layered on ISO 13616. §5.1: only uppercase letters in the BBAN. §5.2: one fixed BBAN length per country. §5.4.1: paper format in groups of four characters separated by one blank. §5.4.2: a printed `IBAN:` tag is not part of the IBAN. |
| ECBS TR201 V3.23 (`https://www.cnb.cz/export/sites/cnb/cs/platebni-styk/.galleries/iban/download/TR201.pdf`) | European Committee for Banking Standards | Register of European Account Numbers: national layouts and national check-digit rules (printed page numbers cited per rule in Section 4.5). |

### 2.2 SWIFT IBAN Registry and structural data

The [country table](countries.md) and its [machine-readable facts](countries.json) specify all 89
prefixes in the [SWIFT IBAN Registry Release 103 PDF](https://www.swift.com/sites/default/files/files/iban-registry_4.pdf)
(September 2026). Each row cites its page. The files record the IBAN length, BBAN structure, bank and
branch offsets, and the derived account slice used by the port. The BBAN length is the IBAN length
minus four. The notation uses fixed lengths (`!`) and character classes (`n` for digits, `a` for uppercase
letters, `c` for alphanumeric characters, and `e` for a blank). Preserve the published field boundaries
even when adjacent fields have the same class. The electronic validator uses ASCII.

Use `countries.json` as the structural input for deterministic registry generation. Validate the prefix
count, unique prefixes, lengths, and BBAN ranges before emitting the sorted registry. Include the
Release 103 PDF and the supplemental metadata sources in the generator's provenance.

The Release 103 TXT SHA-256 is **to be pinned by a maintainer after a browser download**. Record the
release, download date, and digest of the exact downloaded bytes. Use the TXT to cross-check the
structural facts once it is pinned. The structural table and its use by implementers are independent of
that download. Keep both raw SWIFT files outside Git.

The ports follow Release 103 when it differs from PHP. The strict fixtures record that PHP rejects a
letter in the Brazilian bank identifier, a digit in Brazilian BBAN position 24, and a letter at the start
of the Qatari account slice. Release 103 allows each. PHP accepts a digit in the Salvadoran bank
identifier, where Release 103 requires letters.

The [offset audit](differences.json) records the 11 differences found by comparing the
registered bank and branch positions and the derived account slices with PHP parts across all 89
prefixes. The ports follow the registered positions in every row. France has a blank branch field
in Release 103 and therefore exposes no branch and an account slice beginning at BBAN position 6.
The French RIB check uses the five branch digits at positions 6–10 as defined in ECBS TR201.

The Go generator emits sorted entries and derives `BBANLength`, `BBANFormatSWIFT` and
`IBANFormatSWIFT` from the checked-in structural facts. The IBAN notation prepends the country
prefix and `2!n` to the BBAN notation. Convert the published one-based ranges to the zero-based
inclusive `OffsetRange` representation. Use Section 2.3 for supplemental metadata. When the TXT
cross-check is available, compare the structural fields by prefix and stop on mismatches in lengths,
element boundaries, or ranges. Future releases can source effective dates separately and preserve
the source precision. The v0.1.0 fields below are sufficient to generate the registry.

### 2.3 Registry scope and metadata sources (locked)

**Supported country set:** the prefixes in the Release 103 country table — **89 prefixes** — each with `SWIFTOfficial() == true`. The set changes only through a decision
record and a regenerated table: a newer registry release, or a format added with a recorded public
primary source (its central bank or banking association). No format outside SWIFT's registry is
supported at this revision. The first two characters select a country. Any bank identifier is a
field in that country's BBAN layout and does not change the country or length rules.

What Release 103 leaves out, and why:

- **Territorial aliases, by the EPC list.** EPC409-09 v8.0 §5 gives the IBAN country code used for Åland
  Islands as `FI`; for French Guiana, Guadeloupe, Martinique, Mayotte, Réunion, Saint Barthélemy, Saint
  Martin (French part) and Saint Pierre and Miquelon as `FR`; and for Guernsey, Jersey and the Isle of
  Man as `GB`. `AX`, `BL`, `GF`, `GP`, `MF`, `MQ`, `PM`, `RE`, `YT`, `GG`, `JE` and `IM` are therefore
  not prefixes: such input fails with `ErrUnknownCountry`. The same accounts are written with `FI`,
  `FR` or `GB`.
- **Other territories not registered.** `NC`, `PF`, `TF` and `WF` have no registered format.
- **Formats not registered with SWIFT.** `AA` (an abandoned Internet-Draft experiment), `AO`, `BJ`, `BF`,
  `CI`, `CM`, `CF`, `TD`, `KM`, `CG`, `GQ`, `GA`, `GW`, `DZ`, `IR`, `MG`, `ML`, `MA`, `MZ`, `NE`, `SN`, `TG`.
- `FO` and `GL` are registered in their own right and are supported.

**Metadata that the registry does not provide** lives in `scripts/registry-meta.json`, authored in the
repository from these authorities only:

| Attribute | Authority | Rule |
| --- | --- | --- |
| `SEPA()` | EPC409-09 v8.0 (*EPC List of SEPA Scheme Countries*, 24 Dec 2025, `https://www.europeanpaymentscouncil.eu/sites/default/files/kb/file/2025-12/EPC409-09%20EPC%20List%20of%20SEPA%20Scheme%20Countries%20v8.0.pdf`), §5 | `true` exactly for these 42 IBAN country codes: `AD`, `AL`, `AT`, `BE`, `BG`, `CH`, `CY`, `CZ`, `DE`, `DK`, `EE`, `ES`, `FI`, `FR`, `GB`, `GI`, `GR`, `HR`, `HU`, `IE`, `IS`, `IT`, `LI`, `LT`, `LU`, `LV`, `MC`, `MD`, `ME`, `MK`, `MT`, `NL`, `NO`, `PL`, `PT`, `RO`, `RS`, `SE`, `SI`, `SK`, `SM`, `VA`. The EPC list wins over any `SEPA country` value in the registry. |
| `Membership()` | EPC409-09 v8.0 §2 (27 EU member states; EEA; non-EEA SEPA countries) and the EFTA member list (`CH`, `IS`, `LI`, `NO`) | `MembershipEU` for the 27 EU member states (`AT`, `BE`, `BG`, `CY`, `CZ`, `DE`, `DK`, `EE`, `ES`, `FI`, `FR`, `GR`, `HR`, `HU`, `IE`, `IT`, `LT`, `LU`, `LV`, `MT`, `NL`, `PL`, `PT`, `RO`, `SE`, `SI`, `SK`); `MembershipEFTA` for `CH`, `IS`, `LI`, `NO`; `MembershipOther` for the non-EU, non-EFTA SEPA countries `AD`, `AL`, `GB`, `GI`, `MC`, `MD`, `ME`, `MK`, `RS`, `SM`, `VA`; `MembershipNone` otherwise. |
| `ISO3166()` | ISO 3166-1 alpha-2 | The prefix itself, except `""` for `XK` (user-assigned, not allocated). |
| `IANA()` | IANA Root Zone Database (`https://www.iana.org/domains/root/db`) | Lower-case ccTLD without a dot: `uk` for `GB` (the ccTLD in use there), the code itself for most countries, or `""` when IANA lists none for the code (`XK`). |
| `ParentRegistrar()` | ECBS TR201 V3.23 Table 4, note 3 (printed p. 14), and p. 45 | `"DK"` for `FO` and `GL`: both are registered under their own prefix and use the Danish IBAN structure. `""` for every other entry. |
| `CurrencyISO4217()` | EPC409-09 v8.0 §5; ISO 4217 code list; the monetary authority's own publications | One upper-case code, chosen by the first rule that applies: (1) for a prefix in EPC409-09 v8.0 §5, the code that pinned list prints; (2) where the country issues no unit of its own, the unit in use, as its central bank states it (`USD` for `TL`, `EUR` for `XK`); (3) the unit issued by the monetary authority that serves the country — its central bank, or the shared central bank it belongs to (`XCD` for `LC`, issued by the Eastern Caribbean Central Bank). Whenever rule (2) or rule (3) leaves several candidates, the chosen code is recorded in `registry-meta.json` with the authority page that states it and a decision record; the choice is the unit the authority designates for accounts and, where it designates none, the unit it reports as its currency to the Bank for International Settlements. If that still yields no single code, the generator stops until a maintainer records a choice; it never picks one itself. One code per country. |
| `CentralBankName()`, `CentralBankURL()` | The central bank's own site, reached through the BIS hub (`https://www.bis.org/cbanks.htm`) | Official institution name; URL in absolute `https://` form, with a trailing `/` only when the path is empty (`https://www.nbb.be/`, `https://www.bank.lv/lat/main/all`). `""` when the territory has no central bank of its own. |
| `NationalChecksumOffsets()` | The national layouts in ECBS TR201 V3.23 cited in Section 4.5 | Defined only for a country whose rule Section 4.5 specifies: `BE` `10-11`, `ES` `8-9`, `FR` `21-22`, `MC` `21-22`, `DJ` `21-22`, `IT` `0-0`, `SM` `0-0`, `PT` `19-20`, `ME` `16-17`, `MK` `13-14`, `RS` `16-17`, `SI` `13-14`, `TL` `17-18`, `NO` `10-10` (0-based inclusive BBAN positions). `OffsetRange{Valid: false}` for every other country. |
| `DomesticExample()`, `BBANExample()` | The registry rows of the same names | Verbatim from the registry, without internal blanks; `""` when the registry has none. |

`registry-meta.json` carries, for each value, the authority it came from; the generator copies those
citations into the header of the generated file.

### v0.1.0 registry fields

The first release uses the checked-in [country facts](countries.json) for all 89 prefixes. Their BBAN
structures, lengths and bank and branch ranges come from Release 103. Use the documented national
checksum ranges and derive the account slice, BBAN length, IBAN notation, pattern getters and SWIFT
registration flag from the structural data.

- `name` uses the default English territory label in [Unicode CLDR 49.0.0](https://github.com/unicode-org/cldr-json/blob/a4b67247b446fd51b475991017a2481911210c60/cldr-json/cldr-localenames-full/main/en/territories.json).
- `is_sepa` follows the IBAN column of [EPC409-09 v8.0, §5](https://www.europeanpaymentscouncil.eu/sites/default/files/kb/file/2025-12/EPC409-09%20EPC%20List%20of%20SEPA%20Scheme%20Countries%20v8.0.pdf), issued 24 December 2025.
- `is_eu_member` follows the [European Union's official list of member states](https://european-union.europa.eu/principles-countries-history/eu-countries_en).

The generator consumes these three fields directly from the checked-in facts. Its source header
records their provenance. The [difference audit](differences.json) records the result of comparing each
membership flag with PHP for all 89 prefixes.

| Decision | Country getter abilities (prefix `iban.country.`) |
| --- | --- |
| Implement and test in v0.1.0 | `list`, `name`, `bban_format_swift`, `bban_format_regex`, `bban_length`, `iban_format_swift`, `iban_format_regex`, `iban_length`, `bank_id_offsets`, `branch_id_offsets`, `national_checksum_offsets`, `swift_official`, `is_sepa`, `is_eu_member` |
| Defer beyond v0.1.0 | `domestic_example`, `bban_example`, `iban_example`, `registry_edition`, `iana`, `iso3166`, `parent_registrar`, `currency_iso4217`, `central_bank_url`, `central_bank_name`, `membership` |

The deferred rows stay `planned` in `parity.toml`, with a reason recording the release scope. The
in-scope rows also stay `planned` until the implementation has tests for them. The generator and
public getters for v0.1.0 require no official example values from SWIFT or PHP. Tests use synthetic
BBANs and IBANs, including the 89-prefix validation fixtures. Supplemental sources for the deferred
abilities are retained for future releases.

---

## 3. Shared Coverage Matrix (59 Abilities)

The ability ids are owned by the fixture owner and used unchanged here. Every row starts `planned` in
`parity.toml` and becomes `covered` (naming tests) or `diverged` (with a reason and tests).

| Ability ID | `globalcitizen/php-iban` entry point | Core | Summary |
| --- | --- | --- | --- |
| `iban.verify` | `verify_iban($iban)` | yes | Full IBAN validation with relaxed normalization |
| `iban.verify.machine_format_only` | `verify_iban($iban, true)` | yes | Strict electronic-format validation |
| `iban.format.machine` | `iban_to_machine_format($iban)` | yes | Normalize input to electronic format |
| `iban.format.human` | `iban_to_human_format($iban)` | yes | Group in blocks of four |
| `iban.format.obfuscated` | `iban_to_obfuscated_format($iban)` | yes | Mask all but country and last four |
| `iban.checksum.verify` | `iban_verify_checksum($iban)` | yes | Verify the MOD 97-10 check digits |
| `iban.checksum.find` | `iban_find_checksum($iban)` | yes | Compute the check digits |
| `iban.checksum.set` | `iban_set_checksum($iban)` | yes | Return the IBAN with correct check digits |
| `iban.checksum.string_replace` | `iban_checksum_string_replace($s)` | no | Replace `A`–`Z` by `10`–`35` |
| `iban.checksum.mod97_10` | `iban_mod97_10($numeric)` | no | Whether a digit string is 1 modulo 97 |
| `iban.checksum.mod97_10_checksum` | `iban_mod97_10_checksum($numeric)` | no | Remainder of a digit string modulo 97 |
| `iban.config.disable_gmp` | GMP backend toggle | no | PHP runtime setting (not applicable in Go) |
| `iban.parts.all` | `iban_get_parts($iban)` | yes | All seven components at once |
| `iban.parts.country` | `iban_get_country_part($iban)` | yes | Country prefix |
| `iban.parts.checksum` | `iban_get_checksum_part($iban)` | yes | IBAN check digits |
| `iban.parts.bban` | `iban_get_bban_part($iban)` | yes | BBAN |
| `iban.parts.bank` | `iban_get_bank_part($iban)` | yes | Bank identifier |
| `iban.parts.branch` | `iban_get_branch_part($iban)` | yes | Branch identifier |
| `iban.parts.account` | `iban_get_account_part($iban)` | yes | Account part |
| `iban.parts.national_checksum` | `iban_get_nationalchecksum_part($iban)` | yes | National check digits |
| `iban.national_checksum.verify` | `iban_verify_nationalchecksum($iban)` | yes | Check the national check digits |
| `iban.national_checksum.find` | `iban_find_nationalchecksum($iban)` | no | Compute the national check digits |
| `iban.national_checksum.set` | `iban_set_nationalchecksum($iban)` | no | Return the IBAN with correct national and IBAN check digits |
| `iban.national_checksum.be` | Belgian rule | yes | Modulo 97 over the first ten BBAN digits |
| `iban.national_checksum.es` | Spanish rule | no | Two weighted modulo-11 digits |
| `iban.national_checksum.fr_rib` | French, Monegasque, Djiboutian rule | no | RIB key |
| `iban.national_checksum.it_cin` | Italian, Sammarinese rule | no | CIN control letter |
| `iban.national_checksum.mod97_10` | `PT`, `ME`, `MK`, `RS`, `SI`, `TL` rule | no | Trailing MOD 97-10 pair |
| `iban.national_checksum.nl` | Dutch rule | no | Eleven-test |
| `iban.national_checksum.no` | Norwegian rule | no | Modulo-11 digit |
| `iban.national_checksum.sk` | Slovak rule | no | Two weighted modulo-11 checks |
| `iban.mistranscription.suggestions` | `iban_mistranscription_suggestions($iban)` | no | Valid IBANs near a mistyped one |
| `iban.country.list` | `iban_countries()` | yes | All registered prefixes |
| `iban.country.name` | `iban_country_get_country_name($code)` | yes | Country name |
| `iban.country.domestic_example` | `iban_country_get_domestic_example($code)` | no | Domestic account number example |
| `iban.country.bban_example` | `iban_country_get_bban_example($code)` | no | BBAN example |
| `iban.country.bban_format_swift` | `iban_country_get_bban_format_swift($code)` | no | BBAN structure, SWIFT notation |
| `iban.country.bban_format_regex` | `iban_country_get_bban_format_regex($code)` | no | BBAN structure as a regular expression |
| `iban.country.bban_length` | `iban_country_get_bban_length($code)` | yes | BBAN length |
| `iban.country.iban_example` | `iban_country_get_iban_example($code)` | no | Example IBAN, electronic format |
| `iban.country.iban_format_swift` | `iban_country_get_iban_format_swift($code)` | no | IBAN structure, SWIFT notation |
| `iban.country.iban_format_regex` | `iban_country_get_iban_format_regex($code)` | no | IBAN structure as a regular expression |
| `iban.country.iban_length` | `iban_country_get_iban_length($code)` | yes | IBAN length |
| `iban.country.bank_id_offsets` | `iban_country_get_bankid_start_offset`, `…_stop_offset` | no | Bank identifier positions |
| `iban.country.branch_id_offsets` | `iban_country_get_branchid_start_offset`, `…_stop_offset` | no | Branch identifier positions |
| `iban.country.national_checksum_offsets` | `iban_country_get_nationalchecksum_start_offset`, `…_stop_offset` | no | National check-digit positions |
| `iban.country.registry_edition` | `iban_country_get_registry_edition($code)` | no | Date of the registered structure |
| `iban.country.swift_official` | `iban_country_get_country_swift_official($code)` | no | Registered by SWIFT |
| `iban.country.is_sepa` | `iban_country_is_sepa($code)` | yes | In the SEPA geographical scope |
| `iban.country.iana` | `iban_country_get_iana($code)` | no | ccTLD |
| `iban.country.iso3166` | `iban_country_get_iso3166($code)` | no | ISO 3166-1 alpha-2 code |
| `iban.country.parent_registrar` | `iban_country_get_parent_registrar($code)` | no | Registrar territory, if any |
| `iban.country.currency_iso4217` | `iban_country_get_currency_iso4217($code)` | no | Currency code |
| `iban.country.central_bank_url` | `iban_country_get_central_bank_url($code)` | no | Central bank URL |
| `iban.country.central_bank_name` | `iban_country_get_central_bank_name($code)` | no | Central bank name |
| `iban.country.membership` | `iban_country_get_membership($code)` | no | EU, EFTA, other SEPA, none |
| `iban.country.is_eu_member` | `iban_country_get_is_eu_member($code)` | no | EU member state |
| `iban.oo.iban_wrapper` | `PHP_IBAN\IBAN` | no | Object wrapper, replaced by the `IBAN` value type |
| `iban.oo.country_wrapper` | `PHP_IBAN\IBANCountry` | no | Object wrapper, replaced by the `Country` value type |

---

## 4. Detailed Behaviour

### 4.1 Input limit, normalization, and formatting

**Input limit.** Every function in Section 4 that accepts a raw string rejects input longer than
`MaxInputBytes` (1024 bytes) before doing any other work, without scanning it. The result is the
function's error value, or `false` for the boolean functions, or `""` for the string helpers of
Section 4.4. Three functions are exempt because their work is linear in the input and they return a
string: `ToMachineFormat`, `ToHumanFormat` and `ChecksumStringReplace`. A real IBAN never exceeds 34
characters, so the limit rejects nothing valid.

Byte strings may hold anything, including invalid UTF-8 and NUL bytes; no function panics.

#### `iban.format.machine` — `ToMachineFormat(s string) string`

Transforms the input in this order:

1. Remove leading bytes that are ASCII whitespace or NUL: space, tab, newline, carriage return, vertical
   tab, NUL. A leading form feed or a leading non-ASCII space (such as NBSP) is **not** removed here.
2. Change ASCII `a`–`z` to `A`–`Z`.
3. Remove one leading `IIBAN` or `IBAN` (the longer first). This happens only at the very start.
4. Drop every byte that is not `A`–`Z` or `0`–`9`: blanks, hyphens, dots, colons, punctuation, newlines,
   every non-ASCII byte.

Outcomes:

| Input | Result | Why |
| --- | --- | --- |
| `""`, `"   "`, `"IBAN"`, `"IIBAN"`, `"IBAN:"` | `""` | nothing alphanumeric is left |
| `"BE68 5390 0754 7034"`, `"be68-5390-0754-7034"`, `"IBAN BE68 5390 0754 7034"` | `"BE68539007547034"` | ECBS TR201 p. 24 example |
| `"IBAN: BE68 5390 0754 7034"` | `"BE68539007547034"` | the SIG203 §5.4.2 tag: prefix removed, colon dropped |
| `"IBANIBANBE68…"` | `"IBANBE68…"` | one prefix only; validation then fails on country `IB` |
| `"\fIBAN BE68 5390 0754 7034"`, `"\u00A0IBAN BE68 5390 0754 7034"` | `"IBANBE68539007547034"` | the tag does not start the string, so it survives step 3 |
| `"\u00A0BE68 5390 0754 7034"` | `"BE68539007547034"` | the non-ASCII space is dropped in step 4 |
| `"BÉ68539007547034"` | `"B68539007547034"` | the two bytes of `É` are dropped, not transliterated |

#### `iban.format.human` — `ToHumanFormat(s string) string`, `IBAN.Human() string`

ECBS SIG203 V3.2 §5.4.1: from the left, groups of four characters separated by one space; the last
group has one to four characters. The `IBAN:` tag of §5.4.2 is never added.

- `IBAN.Human()` groups the value's electronic form: `BE68539007547034` -> `BE68 5390 0754 7034`
  (TR201 p. 24); `GB29NWBK60161331926819` -> `GB29 NWBK 6016 1331 9268 19` (TR201 p. 157).
- `ToHumanFormat(s)` first applies `ToMachineFormat`, then groups. It has no input limit. It returns
  `""` when nothing is left.
- **Difference from PHP (diverged):** PHP removes only ASCII spaces before grouping. Hyphens, tabs,
  newlines, lower-case letters and an `IBAN` prefix stay in its output (`"be68 5390-0754 7034"` becomes
  `"be68 5390 -075 4703 4"`). On electronic or space-separated input both agree.

#### `iban.format.obfuscated` — `ToObfuscatedFormat(s string) (string, error)`, `IBAN.Obfuscated() string`

Keeps the first two characters (the country) and the last four; every character in between becomes `*`;
the result is grouped as in `Human()`. The check digits are masked because, in countries with few banks,
they can help reconstruct the masked part.

- `IBAN.Obfuscated()`: `BE68539007547034` -> `BE** **** **** 7034`;
  `GB29NWBK60161331926819` -> `GB** **** **** **** **68 19`. The zero `IBAN` gives `""`.
- `ToObfuscatedFormat(s)`: rejects input over the limit with `ErrInvalidLength`, normalizes with
  `ToMachineFormat`, then:
  - fewer than 6 characters: `"", ErrInvalidLength`;
  - otherwise the same rule as the method: `"BE6853"` -> `"BE68 53"` (nothing between the first two and
    the last four); `"BE68539"` -> `"BE*8 539"`.
- **Difference from PHP (diverged):** for one to five characters PHP repeats characters (`"BE"` ->
  `"BEBE"`, `"BE68"` -> `"BEBE 68"`, `"BE685"` -> `"BEBE 685"`); for six characters it changes nothing
  (same as here).

---

### 4.2 Check-digit arithmetic

#### `iban.checksum.string_replace` — `ChecksumStringReplace(s string) string`

Replaces each upper-case `A`–`Z` by its decimal value `10`–`35`. Every other byte is left as it is,
including lower-case letters and punctuation. `"AB12"` -> `"101112"`; `"BE68"` -> `"111468"`;
`"ab-12"` -> `"ab-12"`. Same as PHP.

#### `iban.checksum.mod97_10_checksum` — `Mod97(digits string) (int, error)`

ISO/IEC 7064 MOD 97-10 arithmetic: the remainder of the decimal number in `0..96`, computed exactly for
any length. The input must be 1 to `MaxInputBytes` ASCII digits. An empty string or any other byte gives
`ErrInvalidFormat`; a longer string gives `ErrInvalidLength`. `"98"` -> `1`; `"100"` -> `3`.

#### `iban.checksum.mod97_10` — `IsMod97One(digits string) bool`

`true` exactly when `Mod97` succeeds and the remainder is `1`.

**Difference from PHP (diverged):** PHP treats a non-digit character as `0` in the remainder helper and
answers `false` for an empty string; on non-digit input its predicate depends on whether the GMP
extension is loaded. Go rejects such input.

#### `iban.checksum.verify` — `VerifyChecksum(s string) bool`

ISO 13616-1:2020 §6.2. After the limit check: normalize; require 5 to 34 characters; require letters at
`0..1` and digits at `2..3` with a value in `02`–`98` (§6.3.3 Note); move the first four characters to
the end; apply `ChecksumStringReplace`; the number must be `1` modulo `97`. No country lookup is made.
`""`, `"B"`, `"BE68"` give `false`.

**Difference from PHP (diverged):** PHP has no canonical-range condition, so it accepts the pairs `00`,
`01` and `99` where they are 1 modulo 97 (`BE00000000000002`, `BE01000000000081`, `BE99000000000063`;
their generated pairs are `97`, `98`, `02`). Go rejects them.

#### `iban.checksum.find` — `FindChecksum(s string) (string, error)`

ISO 13616-1:2020 §6.3. After the limit check: normalize; require 5 to 34 characters (`ErrInvalidLength`)
and letters at `0..1` (`ErrInvalidFormat`). Characters `2..3` are not inspected beyond that: after
normalization they are always alphanumeric, and they are replaced by `00` for the computation, so any
pair of digits or letters serves as placeholder. The result is `98 - r` as two digits (`02`–`98`),
where `r` is the remainder of `ChecksumStringReplace(bban + country + "00")` modulo 97. The country
need not be registered. `FindChecksum("BE00539007547034")` -> `"68", nil`.

#### `iban.checksum.set` — `SetChecksum(s string) (string, error)`

`country + FindChecksum(s) + bban` with the same checks and errors. Returns a string, not an `IBAN`:
the country need not be registered.

**Difference from PHP for both (diverged):** PHP answers for strings shorter than five characters
(`FindChecksum("")` -> `"98"`, `SetChecksum("BE68")` -> `"BE54"`). Go returns `ErrInvalidLength`.

#### `iban.config.disable_gmp`

A PHP setting that selects between two arithmetic back-ends, with identical results on digit strings.
Go has one exact implementation and no setting or mutable package state. `diverged`.

---

### 4.3 Full validation

#### `iban.verify` — `Verify(s string) bool`, `Parse(s string) (IBAN, error)`
#### `iban.verify.machine_format_only` — `VerifyStrict(s string) bool`, `ParseStrict(s string) (IBAN, error)`

`Parse` returns the validated value; `Verify` is `Parse` with the error reduced to `false`. The checks run
in this order, and the first failure is the result:

1. **Limit.** More than `MaxInputBytes` -> `ErrInvalidLength`.
2. **Form.**
   - Relaxed (`Parse`): apply `ToMachineFormat`.
   - Strict (`ParseStrict`): no normalization. Every byte must be `A`–`Z` or `0`–`9`. Any other byte
     (blank, hyphen, colon, line break, lower-case letter, non-ASCII) -> `ErrInvalidFormat`.
3. **Length.** Fewer than 5 or more than 34 characters -> `ErrInvalidLength`.
4. **Country.** `0..1` must be letters (`ErrInvalidFormat`) and a registered prefix
   (`ErrUnknownCountry`).
5. **Registered length.** Not equal to the country's `IBANLength()` -> `ErrInvalidLength`.
6. **Structure.** `2..3` are digits and the BBAN follows the country's SWIFT layout (`n` digit, `a`
   letter, `c` either; after normalization every letter is upper-case) -> else `ErrInvalidStructure`.
7. **Check digits.** `2..3` lie in `02`–`98` and the rearranged number is `1` modulo 97 ->
   else `ErrInvalidChecksum`.

**A tag in strict mode.** A bare tag is ordinary text there: `ParseStrict("IBANBE68539007547034")`
passes the form and length checks and fails with `ErrUnknownCountry` (country `IB`). A tag followed by
a blank or a colon fails earlier, in step 2, with `ErrInvalidFormat`. Tests pin both.

The returned `IBAN` always holds the upper-case electronic form. Synthetic PHP cases whose IDs end
in `with-valid-mod97` exercise registration, country-specific length and structure independently of
checksum failure.

**Strict mode and lower-case letters (diverged).** ISO 13616-1:2020 §5 admits lower-case letters in the
BBAN; ECBS EBS 204 / SIG203 §5.1 admits upper-case letters only. PHP's strict mode follows ISO for `c`
positions: lower-case letters there pass (`FR1420041010050500013m02606` is accepted in strict mode).
Go's strict mode follows ECBS and rejects every lower-case letter. Relaxed mode accepts such input and
upper-cases it, so nothing ISO-valid becomes unacceptable.

**Canonical check digits (diverged).** Step 7 rejects `00`, `01` and `99` (ISO 13616-1:2020 §6.3.3
Note), which PHP accepts when the remainder happens to be 1.

**National check digits are never part of these functions.** A structurally and MOD-97-valid IBAN passes
even where its national check digits fail. That check is separate (Section 4.5).

**Belgian coverage required in tests.** `BE` is 16 characters, `BE2!n3!n7!n2!n`, SEPA, EU, `EUR`. Tests
cover electronic, grouped, hyphenated, lower-case and `IBAN:`-tagged forms of `BE68539007547034`; the
non-canonical pairs `BE00000000000002`, `BE01000000000081`, `BE99000000000063`; one wrong digit; a
transposed pair; 15 and 17 characters; a letter in the BBAN; and strict-mode rejection of blanks and
lower-case letters.

---

### 4.4 Components

Positions below are 0-based inclusive positions **inside the BBAN** (the electronic IBAN without its
first four characters). The raw-string helpers apply `ToMachineFormat` first and answer `""` for any part
they cannot produce; they never panic. Input over the limit gives `""` throughout. The first three
helpers are plain slices of the normalized input and need no registry match; the others need one.

| Ability | Method on `IBAN` | Helper | Rule |
| --- | --- | --- | --- |
| `iban.parts.country` | `CountryCode() string` | `CountryPart(s)` | characters `0..1` |
| `iban.parts.checksum` | `Checksum() string` | `ChecksumPart(s)` | characters `2..3` |
| `iban.parts.bban` | `BBAN() string` | `BBANPart(s)` | characters `4..` |
| `iban.parts.bank` | `Bank() string` | `BankPart(s)` | BBAN positions `BankIDOffsets()` when defined and inside the BBAN |
| `iban.parts.branch` | `Branch() string` | `BranchPart(s)` | BBAN positions `BranchIDOffsets()` when defined and inside the BBAN |
| `iban.parts.account` | `Account() string` | `AccountPart(s)` | the BBAN from one position after the branch range, else after the bank range, to the end |
| `iban.parts.national_checksum` | `NationalChecksum() string` | `NationalChecksumPart(s)` | BBAN positions `NationalChecksumOffsets()` when defined and inside the BBAN |
| `iban.parts.all` | `Parts() Parts` | `ExtractParts(s) Parts` | the seven strings together, each by its rule above |

`Parts` is a struct of seven string fields: `Country`, `Checksum`, `BBAN`, `Bank`, `Branch`, `Account`,
`NationalChecksum`.

- A registry-dependent part is `""` when the country is unknown or its range is not defined. In
  particular `Branch` is `""` for every country whose registry row defines no branch identifier, and
  `Account` then starts after the bank.
- When neither range is defined for a country: `Account` is `""`.
- **`Account` runs to the end of the BBAN.** National check digits that sit there are part of it:
  `BE68539007547034` -> bank `539`, branch `""`, account `007547034`, national check digits `34`;
  `ES9121000418450200051332` -> bank `2100`, branch `0418`, account `450200051332`, national check
  digits `45`. The Go doc comment for `Account` says so.
- Helpers on short input: `CountryPart("B")` -> `"B"`; `ChecksumPart("BE6")` -> `"6"`;
  `BBANPart("BE68")` -> `""`.

---

### 4.5 National check digits

#### Results and signatures

`NationalChecksumStatus` has three values: `NationalChecksumValid`, `NationalChecksumInvalid`,
`NationalChecksumUnsupported`.

All three functions first apply the limit check and `ToMachineFormat`, then require a registered country,
its registered length and its structure — but **not** valid IBAN check digits and **not** valid national
check digits, so a wrong IBAN can be repaired. A failing precondition gives the error `Parse` gives for
it (`ErrInvalidLength`, `ErrUnknownCountry`, `ErrInvalidFormat`, `ErrInvalidStructure`);
`VerifyNationalChecksum` returns that error together with `NationalChecksumUnsupported`.

| Ability, function | Valid digits | Wrong digits | No rule, or rule not applicable | Rule verifies only | Input has no possible digit |
| --- | --- | --- | --- | --- | --- |
| `iban.national_checksum.verify` — `VerifyNationalChecksum(s string) (NationalChecksumStatus, error)`; `IBAN.VerifyNationalChecksum() NationalChecksumStatus` | `Valid` | `Invalid` | `Unsupported` | `Valid` when the digits pass the rule, else `Invalid` | `Invalid` |
| `iban.national_checksum.find` — `FindNationalChecksum(s string) (string, error)` | the digits | the digits | `ErrNationalChecksumUnsupported` | `ErrNationalChecksumUnsupported` | `ErrInvalidNationalChecksum` |
| `iban.national_checksum.set` — `SetNationalChecksum(s string) (string, error)` | the repaired IBAN | the repaired IBAN | `ErrNationalChecksumUnsupported` | `ErrNationalChecksumUnsupported` | `ErrInvalidNationalChecksum` |

The raw national operations use the country and BBAN. A wrong international MOD-97 pair leaves
the national check result unchanged. With `BE69539007547034`, PHP's full IBAN verification returns
`false`, its national verification returns `true`, and its national finder returns the key `34` (an
integer in PHP). Its national setter returns `BE68539007547034`, which repairs the international
pair even though the national key was already correct. With `BE69539007547035`, national verification
returns `false` and the setter repairs both pairs to the same result. See the
`natcheck-be-bad-international-checksum-*` and `natcheck-be-bad-both-checksums-*` fixtures.

Successful calls add `nil`; the table gives the other result. `SetNationalChecksum` writes the computed
digits into the BBAN and then recomputes the IBAN check digits, so its result passes `ParseStrict`. The
zero `IBAN` answers `NationalChecksumUnsupported`.

The registered formats with both an alphanumeric account field and a PHP national check are
`FR`, `MC`, `IT`, `SM` and `MK`. PHP maps each French or Monegasque account letter to one digit
under the RIB mapping (fixtures `natcheck-fr-rib-letter*`, `natcheck-mc-rib-letter*` and their
digit counterparts). Italy and San Marino use the odd and even CIN weights. North Macedonia uses
a numeric national check as described below.

Sixteen registered countries have a rule: `BE`, `ES`, `FR`, `MC`, `DJ`, `IT`, `SM`, `PT`, `ME`, `MK`,
`RS`, `SI`, `TL`, `NL`, `NO`, `SK`.

#### 1. Belgium (`BE`) — `iban.national_checksum.be`

ECBS TR201 V3.23 pp. 22–24. BBAN `3!n7!n2!n`; the last two digits (BBAN `10..11`) are national check
digits. Let `r` be the first ten BBAN digits read as a decimal number, modulo 97. The digits are `"97"`
when `r` is `0`, otherwise `r` written with two digits (`"01"`–`"96"`).
`BE68539007547034`: `5390075470 mod 97 = 34`.

**Difference from PHP (diverged).** PHP answers `0` where the rule says `97`, and writes `1`–`9` with one
digit, so its setter returns a 15-character string for those accounts (`BE96000000000505` becomes
`BE2400000000055`). Go follows TR201.

#### 2. Spain (`ES`) — `iban.national_checksum.es`

ECBS TR201 V3.23 pp. 137–139. BBAN `4!n4!n2!n10!n`; the digits at BBAN `8..9` are national check
digits. For a ten-digit string `d`: `c = 11 - (Σ d[i]·w[i] mod 11)` with weights
`1, 2, 4, 8, 5, 10, 9, 7, 3, 6`; `c = 11` gives `0`, `c = 10` gives `1`. The first digit is computed
over `"00" + BBAN[0..7]`, the second over `BBAN[10..19]`.
`ES9121000418450200051332`: sums `95` and `105`; remainders `7` and `6`; digits `4` and `5`.

#### 3. France and Monaco (`FR`, `MC`), and Djibouti (`DJ`) — `iban.national_checksum.fr_rib`

ECBS TR201 V3.23 pp. 55–58, the RIB key of the French banking industry. TR201 p. 58 states that Monaco
uses this structure with country code `MC`. Layout `5!n5!n11!c2!n`, key at BBAN `21..22`. TR201 p. 56
changes letters to digits by `A`=1 … `I`=9, `J`=1 … `R`=9, `S`=2 … `Z`=9. The key is the generated pair
`97 - r`, two digits (`01`–`97`), where `r` is the digit form of the first 21 BBAN characters followed
by `00`, modulo 97. Verification compares the stored pair with the generated pair, so a stored `00`
fails where the generated pair is `97`.

| Reference | `r` | Key |
| --- | --- | --- |
| `FR1420041010050500013M02606` (TR201 p. 57) | 91 | `06` |
| `MC5811222000010123456789030` | 67 | `30` |
| `DJ2100010000000154000100186` | 11 | `86` |

- **`DJ`:** its registered layout has the same `5!n5!n11!n2!n` shape with a trailing pair, and the PHP
  package applies the RIB key to it. No public Djiboutian document stating the rule has been located.
  The rule for `DJ` is therefore the observed behaviour of the PHP package, consistent with its
  registered layout; the Go doc comment says so and the [decision record](decisions/0001-djibouti-rib.md) notes that no national
  authority was found. A maintainer who finds one replaces this note with the citation.
- **Difference from PHP (scope).** PHP also runs this rule for formats that are not registered with SWIFT
  (Section 2.3); Go answers `ErrUnknownCountry` for them.

#### 4. Italy and San Marino (`IT`, `SM`) — `iban.national_checksum.it_cin`

ECBS TR201 V3.23 pp. 81–85. BBAN `1!a5!n5!n12!c`; the first BBAN character is the CIN. The check is
computed over the remaining 22 characters. Each character has an index: `0`–`9` are 0–9, `A`–`Z` are
0–25. Positions 1, 3, 5, … (counting the first of the 22 as position 1) take their value from the odd
table below; even positions take the index itself.

| Index | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | 11 | 12 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Odd value | 1 | 0 | 5 | 7 | 9 | 13 | 15 | 17 | 19 | 21 | 2 | 4 | 18 |

| Index | 13 | 14 | 15 | 16 | 17 | 18 | 19 | 20 | 21 | 22 | 23 | 24 | 25 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Odd value | 20 | 11 | 3 | 6 | 8 | 12 | 14 | 16 | 10 | 22 | 25 | 24 | 23 |

The sum modulo 26 selects `A`–`Z`.
The synthetic `natcheck-it-cin-*` cases distinguish the two position mappings. With otherwise zero
coordinates, `ZA` at the start of the account gives CIN `H`, and `AZ` gives `K`. Replacing a single
`0` with `A` at either parity leaves the all-zero CIN `L` unchanged.

Reference IBANs from TR201 pp. 84–85, all with their CIN:

| Reference | Sum | CIN |
| --- | --- | --- |
| `IT60X0542811101000000123456` | 75 | `X` |
| `IT21Q054280160000ABCD12ZE34` | — | `Q` |
| `IT30C0800001000123VALE456NA` | — | `C` |
| `IT11V0600003200000011556BFE` | — | `V` |
| `IT21J0100516052120050012345` | — | `J` |

TR201 p. 85 states that San Marino uses this structure with country code `SM`:
`SM86U0322509800000000270100` has sum `72` and CIN `U`.

#### 5. `PT`, `ME`, `MK`, `RS`, `SI`, `TL` — `iban.national_checksum.mod97_10`

ECBS TR201 V3.23: MK pp. 99–101, ME pp. 106–107, PT pp. 120–122 ("Modulus 97/10-check"), RS pp. 127–128,
SI pp. 133–135. For TL, the Central Bank of Timor-Leste's IBAN page
(`https://www.bancocentral.tl/stats/iban/`) gives the layout and the example and refers to its Circular
Letter 7/2014 for the calculation. ISO/IEC 7064 MOD 97-10. In each layout the last two BBAN digits are
national check digits. The rule in generating form: the digits are `98 - r` (`02`–`98`), where `r` is
the number formed by the BBAN before them, followed by `00`, modulo 97. Verification compares the two
stored digits with that generated pair. (The often-quoted test "the whole BBAN is `1` modulo 97" admits
the non-canonical pairs `00`, `01` and `99` in the corresponding cases; it is not what Go runs.)

| Reference | `r` | Digits |
| --- | --- | --- |
| `PT50000201231234567890154` | 44 | `54` |
| `ME25505000012345678951` | 47 | `51` |
| `MK07250120000058984` | 14 | `84` |
| `RS35260005601001611379` | 19 | `79` |
| `SI56191000000123438` | 60 | `38` |
| `TL380080012345678910157` | 41 | `57` |

- **`MK`:** TR201 pp. 99–101 describe the numeric domestic account and the alphanumeric IBAN
  layout. With a letter in the North Macedonian account positions, PHP's national finder returns the
  empty string and its national verifier returns `false`. Its setter removes the two national digits
  and recalculates the international pair on the resulting short string. This happens even with the
  national pair that letter expansion (`A=10` through `Z=35`) would have produced. Both ports treat
  the national check as unsupported for that valid BBAN structure, and the setter reports unsupported.
  Full IBAN verification still uses the registered alphanumeric format and international MOD-97.
  The `natcheck-mk-letter-*` and `verify-mk-registered-letter-*` fixtures show these results. Go uses `ErrNationalChecksumUnsupported` for the finder and setter.
- **Canonical digits (diverged).** Verification compares the two digits with the generated pair, so a
  non-canonical `00` or `01` fails. Where the canonical pair is `97` or `98` PHP generates `00` or `01`
  (for `PT50000000000000000009798` its rule yields `01`; for `PT50000000000000000006597`, `00`).
- **Serbia and Slovenia (diverged).** The synthetic Slovenian case `SI56010001234567874` has the registered length and passes both checksum calculations. PHP skips its national check because the registered bank identifier starts with `01`.
  TR201 p. 128 and p. 134 state that the MOD 97-10 check applies to
  the whole account number for every institution. Three accounts published by the authorities agree,
  each `1` modulo 97: the TR201 p. 128 example `CS73 9080 0000 0002 0501 70`, which the page
  says becomes `RS35908000000002050170` for issued IBANs; `908-10501-97`, an account in the National
  Bank of Serbia's list of RTGS participant accounts
  (`https://www.nbs.rs/export/sites/NBS_site/documents-eng/platni-sistem/banks_account_numbers.pdf`),
  left-padded into the 18-digit layout as `908000000001050197`; and the worked example `SI56 0100 0000
  0100 090` on Banka Slovenije's account-structure page
  (`https://www.bsi.si/sl/placilni-sistemi/placilni-in-transakcijski-racun`).
  Go applies the rule to every numeric `RS` and `SI` BBAN. PHP answers "not implemented" for `RS` bank
  `908` and `SI` bank `01`.

#### 6. Netherlands (`NL`) — `iban.national_checksum.nl`

ECBS TR201 V3.23 pp. 109–111. BBAN `4!a10!n`; there is no separate check digit. Verification only:
the ten account digits pass when `Σ digit[i]·(10 - i) mod 11 = 0` for `i = 0..9`.
`NL91ABNA0417164300`: weighted sum `154`, passes.

- **Postbank accounts, by account shape.** TR201 p. 110: if the first three account digits are zeros
  (an account number of seven or fewer digits), it is a Postbank account for which no validation is
  possible. Go follows that shape rule and the bank code plays no part: when BBAN positions `4..6` are
  `000`, the result is `Unsupported`, whatever the bank code.
- **Reference accounts from TR201 p. 111.** `NL69INGB0123456789` has more than seven significant
  digits and is tested (sum `165`, passes). `NL77PSTB0000054321` starts with `000`: `Unsupported`.
- **Since 1 July 2020** Dutch banks may issue account numbers that fail this test
  (`https://www.betaalvereniging.nl/actueel/regels-voor-aanmaken-en-toekennen-van-nederlandse-ibans-wijzigen-vanaf-1-juli-2020/`).
  It is therefore never applied by `Parse`, `Verify` or the default Laravel rule, and the Go doc
  comment says so.

**Differences from PHP (diverged).** PHP exempts by bank code: every `INGB` account is "not
implemented" and every other account is tested. So an `INGB` account with more than seven significant
digits is tested in Go, and an account of another bank that starts with `000` is `Unsupported` in Go.
`SetNationalChecksum` and `FindNationalChecksum` answer `ErrNationalChecksumUnsupported`; PHP's setter
returns the input unchanged when the test passes.

#### 7. Norway (`NO`) — `iban.national_checksum.no`

ECBS TR201 V3.23 pp. 113–115. BBAN `4!n6!n1!n`; the last digit (BBAN `10`) is the check digit. With
weights `5, 4, 3, 2, 7, 6, 5, 4, 3, 2` on the first ten digits, let `r` be the weighted sum modulo 11.
The check digit is `0` when `r = 0` and `11 - r` when `2 <= r <= 10`. `r = 1` has no digit (it would be
10): such numbers are not issued, so verification answers `Invalid` and the other two functions answer
`ErrInvalidNationalChecksum`. Verification may also be read as: weighted sum plus check digit is `0`
modulo 11. `NO9386011117947` (TR201 p. 115): weighted sum `147`, `147 mod 11 = 4`, digit `7`.

- **The `00` series (diverged).** TR201 p. 114 adds that, when the fifth and sixth digits are both `0`,
  the check digit is calculated over digits 7 to 10 only. TR201 does not state the weights for that
  calculation, and the two readings disagree (`BBAN 12340017949`: general rule gives digit `1`, the
  four-digit reading gives `9`). Go does not judge such numbers: when BBAN positions `4..5` are `00`,
  verification answers `Unsupported` and the other two functions `ErrNationalChecksumUnsupported`.
  PHP applies the general rule to them.
- **Difference from PHP (diverged).** PHP's computation of the digit for a wrong input does not follow the
  rule: asked to repair `NO9386011117940` it returns `NO7786011117944`, which fails its own
  verification. Go returns `NO9386011117947`, which verifies.

#### 8. Slovakia (`SK`) — `iban.national_checksum.sk`

Národná banka Slovenska Decree No. 8/2009, Annex
(`https://nbs.sk/_img/documents/_legislativa/_vestnik/opat8-09.pdf`); ECBS TR201 V3.23 pp. 129–131.
BBAN `4!n6!n10!n`: bank code, six-digit prefix, ten-digit basic number. There is no separate check
digit. Verification only, in two parts, each `0` modulo 11:

- prefix (BBAN `4..9`), weights `10, 5, 8, 4, 2, 1`;
- basic number (BBAN `10..19`), weights `6, 3, 7, 9, 10, 5, 8, 4, 2, 1`.

`SK3112000000198742637541`: prefix sum `11`, basic sum `275`; passes.

**Difference from PHP (diverged):** PHP checks the basic number only. Go checks both parts, as the
decree does.

---

### 4.6 Mistranscription suggestions — `iban.mistranscription.suggestions`

`MistranscriptionSuggestions(s string) []IBAN` returns the valid IBANs that are one plausible
misreading away from the input: one substitution at one position, or the same substitution at every
occurrence of one character (below). Input over the limit, a normalized length outside 5–34, a
normalized input that is itself valid, and an input with no candidate all give `nil`. The function
never returns an empty non-nil slice.

**Confusion table.** Two characters are confusable when, in common typefaces or handwriting, one is
read as the other. The table is this package's own: an ordered list of confusable pairs, written from
that principle and backed by unit tests. Nothing in it is taken from `globalcitizen/php-iban`. Each
pair is listed once; the order inside a pair carries no meaning. The list is sorted by first character
in the order `0`–`9` then `A`–`Z`, then by second character in the same order:

`0`-`D`, `0`-`O`, `0`-`Q`, `1`-`7`, `1`-`I`, `1`-`L`, `2`-`Z`, `3`-`8`, `3`-`B`, `5`-`S`, `6`-`B`,
`6`-`G`, `7`-`T`, `8`-`B`, `9`-`G`, `9`-`Q`, `B`-`P`, `B`-`R`, `C`-`G`, `C`-`O`, `E`-`F`, `F`-`P`,
`F`-`T`, `G`-`S`, `I`-`J`, `I`-`L`, `J`-`U`, `K`-`R`, `K`-`X`, `M`-`N`, `M`-`W`, `N`-`H`, `O`-`Q`,
`P`-`R`, `U`-`V`, `V`-`W`, `V`-`Y`.

Each character's candidates are the other characters of its pairs, in the order the pairs are listed.
Build the lists from the list above as published: do not reorient a pair or sort it again, because
that would change the candidate order of its characters.
This table is derived from the list and is the one to test against:

| Character | Candidates, in order |
| --- | --- |
| `0` | `D`, `O`, `Q` |
| `1` | `7`, `I`, `L` |
| `2` | `Z` |
| `3` | `8`, `B` |
| `5` | `S` |
| `6` | `B`, `G` |
| `7` | `1`, `T` |
| `8` | `3`, `B` |
| `9` | `G`, `Q` |
| `B` | `3`, `6`, `8`, `P`, `R` |
| `C` | `G`, `O` |
| `D` | `0` |
| `E` | `F` |
| `F` | `E`, `P`, `T` |
| `G` | `6`, `9`, `C`, `S` |
| `H` | `N` |
| `I` | `1`, `J`, `L` |
| `J` | `I`, `U` |
| `K` | `R`, `X` |
| `L` | `1`, `I` |
| `M` | `N`, `W` |
| `N` | `M`, `H` |
| `O` | `0`, `C`, `Q` |
| `P` | `B`, `F`, `R` |
| `Q` | `0`, `9`, `O` |
| `R` | `B`, `K`, `P` |
| `S` | `5`, `G` |
| `T` | `7`, `F` |
| `U` | `J`, `V` |
| `V` | `U`, `W`, `Y` |
| `W` | `M`, `V` |
| `X` | `K` |
| `Y` | `V` |
| `Z` | `2` |

`4` and `A` have no candidates. The table is fixed: a change to it is a behaviour change with its own
pull request and tests.

**Candidates.**

1. *One position.* Position `i` is replaced by each candidate of its character, in table order.
   Positions `0..1` (country) accept letters only; positions `2..3` (check digits) accept digits only;
   positions `4..` accept letters and digits.
2. *Every occurrence.* For each character that occurs at least twice, in order of first occurrence, all
   its occurrences are replaced by each of its candidates, in table order.

A candidate counts when `ParseStrict` accepts it.

**Order.** All one-position candidates first, by ascending position, then by table order; then the
repeated-character candidates, by first occurrence of the replaced character, then by table order.
A candidate that would appear twice appears at its first place.

**Reference cases.** The originals are public registry or TR201 examples; the altered input is marked.

| Input | Result |
| --- | --- |
| `VG96VPVG00000L2345678901` (registry example for `VG` with a `1` read as `L`) | `VG96VPVG0000012345678901` |
| `BE68539O07547O34` (TR201 p. 24 example with two `0`s read as `O`) | `BE68539007547034` (found in step 2) |
| `BE68000000012789` (a synthetic invalid IBAN) | `BE68000000072789`, then `BE63000000012739`: first the `1` at position 11 read as `7`, then both `8`s read as `3` |
| `BE68539007547034` | `nil` (valid input) |
| `BE68`, a 35-character string | `nil` |

**Difference from PHP (diverged).** The table is this package's own; PHP's list of prose sentinels for
out-of-range input (`"(supplied iban length insane)"`) becomes `nil`; an input that is already valid
gives an empty result in both. Because the tables differ, the suggestions for a given input may differ;
fixtures show PHP's answers and the Go tests state the expected Go answer per case (Section 6).

---

### 4.7 Country registry

- `iban.country.list` — `Countries() iter.Seq[string]` yields the registered prefixes in ascending byte
  order. Callers who need a slice use `slices.Collect`. The registry is immutable and shared; nothing
  returns a modifiable reference to it.
- `LookupCountry(code string) (Country, bool)` accepts exactly two ASCII letters, either case; nothing is
  trimmed. Any other input gives `(Country{}, false)`.
- `Country` is a comparable value with no exported fields. Its accessors:

| Ability | Accessor | Type and meaning |
| --- | --- | --- |
| — | `Code() string` | Registered prefix, upper-case |
| `iban.country.name` | `Name() string` | English display name from the checked-in CLDR data |
| `iban.country.domestic_example` | `DomesticExample() string` | From the registry; `""` when absent |
| `iban.country.bban_example` | `BBANExample() string` | From the registry; `""` when absent |
| `iban.country.bban_format_swift` | `BBANFormatSWIFT() string` | e.g. `3!n7!n2!n` |
| `iban.country.bban_format_regex` | `BBANFormatRegex() string` | see below |
| `iban.country.bban_length` | `BBANLength() int` | `IBANLength() - 4` for a registered country |
| `iban.country.iban_example` | `IBANExample() string` | Electronic example; passes `ParseStrict` |
| `iban.country.iban_format_swift` | `IBANFormatSWIFT() string` | prefix + `2!n` + BBAN structure, e.g. `BE2!n3!n7!n2!n` |
| `iban.country.iban_format_regex` | `IBANFormatRegex() string` | see below |
| `iban.country.iban_length` | `IBANLength() int` | 15–34 for a registered country |
| `iban.country.bank_id_offsets` | `BankIDOffsets() OffsetRange` | Bank identifier positions, or not valid |
| `iban.country.branch_id_offsets` | `BranchIDOffsets() OffsetRange` | Branch identifier positions, or not valid |
| `iban.country.national_checksum_offsets` | `NationalChecksumOffsets() OffsetRange` | Section 2.3 |
| `iban.country.registry_edition` | `RegistryEdition() string` | `IBAN structure effective date` in ISO form at the registry's precision (`YYYY-MM-DD`, `YYYY-MM` or `YYYY`); `""` when the registry has none |
| `iban.country.swift_official` | `SWIFTOfficial() bool` | `true` for all registered entries |
| `iban.country.is_sepa` | `SEPA() bool` | Section 2.3 |
| `iban.country.iana` | `IANA() string` | Section 2.3 |
| `iban.country.iso3166` | `ISO3166() string` | Section 2.3 |
| `iban.country.parent_registrar` | `ParentRegistrar() string` | Section 2.3: `"DK"` for `FO` and `GL`, else `""` |
| `iban.country.currency_iso4217` | `CurrencyISO4217() string` | Section 2.3 |
| `iban.country.central_bank_url` | `CentralBankURL() string` | Section 2.3 |
| `iban.country.central_bank_name` | `CentralBankName() string` | Section 2.3 |
| `iban.country.membership` | `Membership() Membership` | Section 2.3 |
| `iban.country.is_eu_member` | `IsEUMember() bool` | `Membership() == MembershipEU` |

- **Zero `Country`.** Every accessor answers its empty value: `""` for strings, `0` for `BBANLength()`
  and `IBANLength()` (so the zero value does not satisfy the length formula), `false` for booleans,
  `OffsetRange{Valid: false}`, and `MembershipNone` for `Membership()` and therefore `IsEUMember()`.
- `OffsetRange` is `struct{ Start, Stop int; Valid bool }`, 0-based inclusive positions in the BBAN. Its
  zero value is `Valid: false`. A valid range satisfies `0 <= Start <= Stop < BBANLength()`.
- `Membership` is an integer-typed enumeration (`type Membership uint8`). Its zero value is
  `MembershipNone`. The constants, with the strings `String()` returns:
  `MembershipNone` (`"non_member"`), `MembershipEU` (`"eu_member"`), `MembershipEFTA`
  (`"efta_member"`), `MembershipOther` (`"other_member"`).
- **Regular-expression strings.** Each SWIFT element becomes one capture group: `k!n` -> `(\d{k})`,
  `k!a` -> `([A-Z]{k})`, `k!c` -> `([A-Za-z0-9]{k})`. `BBANFormatRegex` is `^` + the BBAN groups + `$`.
  `IBANFormatRegex` is `^` + the prefix + `(\d{2})` + the BBAN groups + `$`. Example:
  `^BE(\d{2})(\d{3})(\d{7})(\d{2})$`. The braces appear even for `k = 1` (`([A-Z]{1})`). Validation does
  not run these expressions; they are published for callers. `c` admits lower-case letters because
  ISO 13616-1:2020 §4 defines `c` that way.
- Registry tests run over every entry: the invariants of Section 2.2, the SEPA and membership sets of
  Section 2.3, and that no name or URL in the generated file holds an e-mail address.

---

### 4.8 The object wrappers — `iban.oo.iban_wrapper`, `iban.oo.country_wrapper`

PHP ships two classes: a mutable IBAN holder whose `SetChecksum()` and `SetNationalChecksum()` change the
held value and return nothing, and a country holder with one accessor per registry fact. The IBAN
holder's `Country()`, `Checksum()` and `NationalChecksum()` accept an optional argument that they do not
use: they always report on the held value.

Go has no holders. `IBAN` (Section 5.2) is an immutable value whose methods take no argument; checksum
changes return a new value (`WithChecksum() (IBAN, error)` and `WithNationalChecksum() (IBAN, error)`,
with the contracts of `SetChecksum` and `SetNationalChecksum`). `Country` is Section 4.7. Both rows are
`diverged`, for immutable values in place of mutable objects and for dropping the unused arguments.

---

## 5. Go Values and the Laravel for Go Adapter

### 5.1 Layout

- Module `github.com/bowerbird-si/laravel-go-iban`, `go 1.27`.
- Package `iban` (module root): Go standard library only. No mutable package state; safe for concurrent
  use.
- Package `laraveliban`: imports `go.laravel.com` `v0.2.x` and `iban`. Because both are in one module,
  `go.mod` requires the framework, yet a program that imports only `iban` compiles no framework package.

### 5.2 The `IBAN` value type

`IBAN` is a comparable struct with one unexported field: the electronic form. It can be a map key.

| Member | Behaviour | Zero value |
| --- | --- | --- |
| `IsZero() bool` | whether the value is the zero value | `true` |
| `String() string`, `Machine() string` | electronic form (`fmt.Stringer`) | `""` |
| `Human()`, `Obfuscated()` | Section 4.1 | `""` |
| `CountryCode()`, `Checksum()`, `BBAN()`, `Bank()`, `Branch()`, `Account()`, `NationalChecksum() string` | Section 4.4 | `""` |
| `Country() Country` | the registered country | zero `Country` |
| `Parts() Parts` | Section 4.4 | zero `Parts` |
| `VerifyNationalChecksum() NationalChecksumStatus` | Section 4.5 | `NationalChecksumUnsupported` |
| `WithChecksum() (IBAN, error)`, `WithNationalChecksum() (IBAN, error)` | Section 4.8 | `ErrInvalidLength` (the electronic form is empty) |

Encoding and storage:

| Interface | Encoding | Decoding |
| --- | --- | --- |
| `encoding.TextMarshaler`, `encoding.TextUnmarshaler` | the electronic form | empty input gives the zero value; otherwise relaxed `Parse`. The receiver is left unchanged on error. |
| `json.Marshaler`, `json.Unmarshaler` | a JSON string | JSON `null` or `""` gives the zero value; a JSON string is decoded with relaxed `Parse`; any other JSON value is an error. The receiver is left unchanged on error. |
| `driver.Valuer`, `sql.Scanner` | SQL `NULL` for the zero value, else the electronic form as text | SQL `NULL`, `""` or empty bytes give the zero value; `string` and `[]byte` sources are decoded with relaxed `Parse`; any other source type is an error. The receiver is left unchanged on error. |

**Form fields.** A struct field of type `IBAN` makes the JSON binder reject an invalid IBAN as a binding
error. A form should therefore declare the field as `string`, apply the rule of Section 5.4, and call
`iban.Parse` after validation succeeds. The implementer covers this in an integration test.

### 5.3 Errors

Sentinel errors, matched with `errors.Is`:

| Error | Returned when | Message |
| --- | --- | --- |
| `ErrInvalidFormat` | a byte is outside the operation's permitted alphabet | `invalid IBAN input format` |
| `ErrInvalidLength` | input over `MaxInputBytes`, normalized length outside 5–34, a length other than the registered one, or fewer than six characters for obfuscation | `invalid IBAN input length` |
| `ErrUnknownCountry` | the prefix is not registered | `unsupported IBAN country` |
| `ErrInvalidStructure` | the check digit field contains a non-digit or the BBAN fails the registered layout | `invalid IBAN structure` |
| `ErrInvalidChecksum` | the check digits are outside `02`–`98` or fail MOD 97-10 | `invalid IBAN check digits` |
| `ErrInvalidNationalChecksum` | `FindNationalChecksum` or `SetNationalChecksum` cannot compute national check digits for an input governed by an applicable rule | `invalid IBAN national check digits` |
| `ErrNationalChecksumUnsupported` | Section 4.5: no rule, rule not applicable, or verification only | `IBAN national check digits are unsupported` |

Error messages omit the submitted IBAN and BBAN.

### 5.4 Laravel for Go

**Rule.** `laraveliban.NewRule(options ...RuleOption) (Rule, error)` returns a value that implements
`validation.Rule` (`Validate(ctx context.Context, field validation.Field) error`). Options are checked
when the rule is built: `Countries()` with no code or with a code that is not two letters or not
registered, and an empty `Message()`, are errors then, not at request time. A built rule is immutable and
safe to share between requests.

| Option | Effect |
| --- | --- |
| none | relaxed validation (`iban.Parse`) |
| `MachineFormatOnly()` | strict validation (`iban.ParseStrict`) |
| `Countries(codes ...string)` | the IBAN's country must be one of the codes (case-insensitive; duplicates removed) |
| `SEPAOnly()` | `Country().SEPA()` must be true |
| `EUMemberOnly()` | `Country().IsEUMember()` must be true |
| `VerifyNationalChecksum()` | `Invalid` fails; `Valid` and `Unsupported` pass |
| `RequireNationalChecksum()` | only `Valid` passes |
| `Message(template string)` | replaces the failure message |

Options combine with AND.

When Laravel for Go calls the rule (v0.2.0, `go.laravel.com/validation`, `validation/validation.go`:
`checkOne` and `isBlank`):

- Blankness is tested on the submitted value. An omitted or null field, or text that is blank after
  trimming, skips this ordinary rule in `ValidateInto`, even when the target has a default.
  With `DefaultsFromTarget` enabled, as in Laravel's `QueryInto` path, a blank input can instead
  cause the rule to run with the target's nonblank default marked present.
- Otherwise the rule is called with the field's value: the JSON value, or the bound Go value when the
  target struct field bound successfully.

The implementer pins this in integration tests, including: blank input with a non-blank default (the
rule sees the default); a non-blank submitted value where the target holds a different non-blank
default (the submitted value is validated and the default ignored); a non-zero `iban.IBAN` that a
filter rejects (`Countries("BE")` on a Dutch value); an omitted field; a blank string; and a JSON
number. The rule's contract for `field.Value`:

| `field.Value` | Result |
| --- | --- |
| `string`, or a named type whose underlying type is `string` | validated in the configured mode; blank text fails (it cannot be an IBAN) |
| `iban.IBAN` (also what a `*iban.IBAN` field arrives as, unwrapped) | a zero value fails; a non-zero value is already in strict electronic form, so it passes the format check of either mode and is then evaluated against every enabled filter |
| anything else: `nil`, number, boolean, slice, map, struct | fails; numbers are never changed into text |

A failure is a `*validation.Failure` with `Rule: "iban"` and the message `The :attribute must be a valid
IBAN.` (or the option's message); the attribute placeholder is filled by Laravel. The rule returns no
other error. It does not implement `Implicit()`, so `rule.Required` decides presence.

**Dutch accounts and the national-check options.** With `VerifyNationalChecksum()` or
`RequireNationalChecksum()` enabled, a Dutch IBAN whose account number fails the legacy eleven-test is
rejected, although Dutch banks may issue such numbers since 1 July 2020 (Section 4.5, rule 6). The option
doc comments say so.

**Package.** `laraveliban.New(opts ...Option)` returns a `Package` that implements `laravel.Package`.
`Register(app *laravel.Registrar) error` registers three view functions through `app.ViewFuncs` and
returns `nil`; calling it more than once registers the same functions. The options of the package are
none in this release (the variadic parameter keeps additions compatible).

| Function | Signature | Argument | Result |
| --- | --- | --- | --- |
| `ibanHuman` | `func(v any) (string, error)` | `string`, `iban.IBAN`, `*iban.IBAN` or `fmt.Stringer` | `Human()` of the IBAN, or an error |
| `ibanObfuscated` | `func(v any) (string, error)` | same | `Obfuscated()`, or an error |
| `ibanMachine` | `func(v any) (string, error)` | same | `Machine()`, or an error |

Text is parsed with relaxed `iban.Parse`. An empty string, any nil pointer (a typed nil
`fmt.Stringer` included), and the zero `IBAN` give `"", nil`. An IBAN that does not parse, or a value of
another type, gives `"", err`, so rendering stops instead of printing an unformatted number. The
functions return plain `string`; the template engine escapes it, and the result holds only `A`–`Z`,
digits, blanks and `*`.

Application-wide rule defaults are not part of this release: a rule carries all its options.

### 5.5 Fuzzing and invariants

Native fuzz targets `FuzzParse`, `FuzzVerify` and `FuzzMistranscriptionSuggestions` establish on
arbitrary byte input:

- no panic, including for invalid UTF-8, NUL bytes and input over the limit;
- `ParseStrict(i.Machine())` equals `i`, and `Parse(i.Human())` equals `i`;
- every suggestion passes `ParseStrict`.

---

## 6. Parity Fixtures

The fixtures have one owner: `bowerbird-si/laravel-rust-iban` pins `globalcitizen/php-iban` `v5.03b` in
`conformance/php/`, generates the fixtures by calling its public API only, and commits them under
`conformance/fixtures/`.

This repository follows:

- `parity.toml` has no `[environment]` and no `[regenerate]` table.
- `[fixtures] source` is `github.com/bowerbird-si/laravel-rust-iban@<commit>:conformance/fixtures`;
  `path` is `testdata/conformance`.
- `scripts/kit parity sync` copies the fixtures and writes `testdata/conformance/SOURCE`. Synced files
  are never edited.

Layout under `testdata/conformance/`:

- `manifest.json`: `{ "format_version": 1, "generated_by": { ... }, "files": { "<file>.json": <count> },
  "total_cases": <n> }`; `files` maps each group file to its number of cases.
- One file per group — `verify.json`, `format.json`, `checksum.json`, `parts.json`,
  `national_checksum.json`, `mistranscriptions.json`, `country.json`, `oo.json` — shaped as
  `{ "generated_by": { "format_version": 1, "generator": "...", "php": "...", "packages": { ... } },
  "group": "...", "cases": [ { "id", "ability", "op", "input", "expected", "notes"? } ] }`. `op`
  names the PHP entry point that was called, `expected` is its return value as JSON, and `notes` may
  record a PHP defect the case shows.
- The `verify-release-103-*` cases include a synthetic structural and MOD-97 positive, a short
  input, and a character-class violation for each of the 89 prefixes. Their BBANs were constructed
  from the Release 103 facts. The length negatives and the alphanumeric class mutations have a
  freshly computed international pair, so the structural failure can be checked independently.
  For Moldova, where every BBAN position is alphanumeric, the class case uses punctuation.
  The fixtures record PHP's results, including the Release 103 differences in Section 2.2.
- `country.json` holds a representative set of queries: registered countries, the territorial aliases
  and unregistered formats of Section 2.3, and unknown codes. Its `country-list-summary` case holds
  `{ "count": <n>, "present": { "<code>": true or false, ... } }`.

The national checksum cases use the registered IBAN lengths, with the deliberate short-input case
`natcheck-find-wrong-length-be`. Cases outside Release 103 use the lengths recognized by PHP.

**Comparison representation.** `expected` is the PHP return value as JSON, so the runner renders the
Go result in that shape before it compares. PHP returns several facts as strings of digits; the table
gives every rendering.

| Go result | Rendered as |
| --- | --- |
| `bool` | JSON `true` or `false` |
| `string` — electronic form, components, human and obfuscated text, SWIFT notation, names, URLs, currency codes, ccTLDs, `Membership` text | the same JSON string |
| Pattern and example queries in `country.json` | a boolean for whether the pattern matches the synthetic input, a boolean for domestic example presence, the BBAN example's byte length as a JSON number, or a boolean for strict validity of the electronic example |
| `BBANLength()`, `IBANLength()` | a JSON string of the decimal number (`"12"`) |
| `OffsetRange` | a valid range: `{"start": "<Start>", "stop": "<Stop>"}` as strings of digits; `Valid: false`: `{"start": "", "stop": ""}` |
| `SWIFTOfficial()`, `SEPA()` | `"1"` for `true`, `"0"` for `false` |
| `Mod97` | a JSON number |
| `NationalChecksumStatus` | `true` for `Valid`, `false` for `Invalid`, `""` for `Unsupported` |
| the value of a `(value, error)` function, on success | by the rows above. One conversion is allowed: where `expected` is a JSON number and the Go value is a string of digits without a leading zero (the Belgian rule returns an integer in PHP), the Go value is rendered as a number, so `"34"` matches `34`. A string with a leading zero stays a string: `"05"` and `"00"` differ from `5` and `0`, and such a case needs an override |
| an error | never compared with `expected`: the case is in the override table, as `{"error": "<sentinel name>"}` |
| `LookupCountry` without a match | JSON `false` |
| `MistranscriptionSuggestions` | a JSON array of electronic strings; `nil` is `[]` |
| `Countries()` | `country-list-summary`: `count` is the number of registered prefixes, `present[code]` whether the code is registered |
| `Parts` | the object with the keys `checksum`, `bban`, `bank`, `country`, `branch`, `account`, `nationalchecksum` |
| an `oo_iban_snapshot` or `oo_country_snapshot` case | field by field, each by the rows above; the snapshot of an unknown code renders as `{"found": false}` |

`conformance_test.go`:

1. fails when `format_version` is not `1`, when a case id occurs twice, when `total_cases` or a per-file
   count in `files` disagrees with the files, or when an ability id is not in `parity.toml`;
2. runs each case as a subtest named by its id, so a failure names the case;
3. decides each case's expected result by one rule: the PHP expectation in the fixture, unless the case
   is listed in the Go override table. The override table maps a case id to the Go result, rendered as
   above, and names the row of Section 7 that explains it; every row of Section 7 is a valid reason,
   the input-limit row included. A case in the table that is missing from the fixtures fails the
   test. No case is skipped.

---

## 7. Deliberate Differences from PHP

| Ability IDs | PHP `v5.03b` | Go | Authority |
| --- | --- | --- | --- |
| `iban.national_checksum.be`, `iban.national_checksum.find`, `iban.national_checksum.set` | `0` where the rule says `97`; one digit written for `1`–`9`, which shortens the IBAN | `97`, always two digits | ECBS TR201 p. 23 |
| `iban.national_checksum.no`, `iban.national_checksum.verify`, `iban.national_checksum.find`, `iban.national_checksum.set` | the digit computed for a wrong input does not verify; the general rule is applied to the `00` series | `11 - r`; error when `r = 1`; `Unsupported` for the `00` series | ECBS TR201 p. 114 |
| `iban.national_checksum.mod97_10`, `iban.national_checksum.verify`, `iban.national_checksum.find`, `iban.national_checksum.set` | non-canonical `00` and `01` generated where `97` and `98` are correct; no check for `RS` bank `908` and `SI` bank `01` | canonical pair; rule applied to every numeric `RS` and `SI` BBAN | ISO 13616-1:2020 §6.3.3; ECBS TR201 pp. 128, 134 |
| `iban.national_checksum.sk`, `iban.national_checksum.verify` | basic number only | prefix and basic number | NBS Decree No. 8/2009 |
| `iban.national_checksum.nl`, `iban.national_checksum.verify`, `iban.national_checksum.find`, `iban.national_checksum.set` | exempts every `INGB` account by bank code and tests every other account; the setter returns the input when the test passes | Postbank accounts by account shape (first three account digits `000`): `Unsupported`; every other account is tested; find and set answer `ErrNationalChecksumUnsupported` | ECBS TR201 p. 110; Dutch Payments Association |
| `iban.national_checksum.verify`, `iban.national_checksum.find`, `iban.national_checksum.set` | `""` for a wrong length, an unknown country or malformed input, and for a country without a rule | the precondition error of `Parse` (`ErrInvalidLength`, `ErrUnknownCountry`, `ErrInvalidFormat`, `ErrInvalidStructure`); `Unsupported` and `ErrNationalChecksumUnsupported` for a country without a rule | Section 4.5 |
| `iban.national_checksum.fr_rib`, `iban.national_checksum.verify`, `iban.national_checksum.find`, `iban.national_checksum.set` | the RIB rule also runs for unregistered formats | `ErrUnknownCountry` for them | Section 2.3 |
| `iban.verify`, `iban.verify.machine_format_only`, `iban.checksum.verify` | accepts check digits `00`, `01`, `99` when the remainder is 1 | rejects them | ISO 13616-1:2020 §6.3.3 |
| `iban.verify.machine_format_only` | lower-case letters pass in `c` positions | every lower-case letter fails; relaxed mode accepts and upper-cases | ECBS SIG203 §5.1 |
| `iban.checksum.mod97_10`, `iban.checksum.mod97_10_checksum` | non-digit characters read as `0`; the result depends on the loaded extensions | `Mod97` answers `ErrInvalidFormat`; `IsMod97One` answers `false` | ISO/IEC 7064 input contract |
| `iban.checksum.find`, `iban.checksum.set` | answers for strings under five characters | `ErrInvalidLength` | ISO 13616-1:2020 §5 |
| `iban.format.human` | groups without normalizing | normalizes, then groups | ECBS SIG203 §5.4.1 |
| `iban.format.obfuscated` | repeats characters for one to five characters | `ErrInvalidLength` under six characters | — |
| `iban.mistranscription.suggestions` | its own confusion table; a prose sentinel for out-of-range input | own table (Section 4.6); `nil` | — |
| `iban.verify`, `iban.verify.machine_format_only`, `iban.checksum.verify`, `iban.checksum.find`, `iban.checksum.set`, `iban.checksum.mod97_10`, `iban.checksum.mod97_10_checksum`, `iban.parts.all`, `iban.parts.country`, `iban.parts.checksum`, `iban.parts.bban`, `iban.parts.bank`, `iban.parts.branch`, `iban.parts.account`, `iban.parts.national_checksum`, `iban.national_checksum.verify`, `iban.national_checksum.find`, `iban.national_checksum.set`, `iban.mistranscription.suggestions`, `iban.format.obfuscated` | no limit on input length | raw input over `MaxInputBytes` (1024) is rejected before any other work, also when its normalized form would pass | — (input limit) |
| Scope: `iban.verify`, `iban.verify.machine_format_only`, `iban.country.list`, `iban.country.name`, `iban.country.domestic_example`, `iban.country.bban_example`, `iban.country.bban_format_swift`, `iban.country.bban_format_regex`, `iban.country.bban_length`, `iban.country.iban_example`, `iban.country.iban_format_swift`, `iban.country.iban_format_regex`, `iban.country.iban_length`, `iban.country.bank_id_offsets`, `iban.country.branch_id_offsets`, `iban.country.national_checksum_offsets`, `iban.country.registry_edition`, `iban.country.swift_official`, `iban.country.is_sepa`, `iban.country.iana`, `iban.country.iso3166`, `iban.country.parent_registrar`, `iban.country.currency_iso4217`, `iban.country.central_bank_url`, `iban.country.central_bank_name`, `iban.country.membership`, `iban.country.is_eu_member`, `iban.parts.all`, `iban.parts.bank`, `iban.parts.branch`, `iban.parts.account`, `iban.parts.national_checksum`, `iban.national_checksum.verify`, `iban.national_checksum.find`, `iban.national_checksum.set` | 125 prefixes | the registered prefixes only. Input with any other prefix is an unknown country: validation fails, registry-dependent parts are `""`, the national functions return their precondition error, and every country query answers "not found". The rows below cover the supported prefixes. | SWIFT IBAN Registry Release 103; EPC409-09 v8.0 §5 |
| `iban.country.name`, `iban.country.domestic_example`, `iban.country.bban_example`, `iban.country.bban_format_swift`, `iban.country.bban_format_regex`, `iban.country.bban_length`, `iban.country.iban_example`, `iban.country.iban_format_swift`, `iban.country.iban_format_regex`, `iban.country.iban_length`, `iban.country.bank_id_offsets`, `iban.country.branch_id_offsets`, `iban.country.national_checksum_offsets`, `iban.country.registry_edition`, `iban.country.swift_official` | 125 entries from an older registry snapshot, with hand edits | the registered entries, generated from Release 103; structures and positions follow the registry | SWIFT IBAN Registry Release 103 |
| `iban.country.is_sepa`, `iban.country.membership`, `iban.country.is_eu_member` | older SEPA and membership values | EPC409-09 v8.0 | EPC409-09 v8.0 |
| `iban.country.parent_registrar` | registrar codes for several territories | `"DK"` for `FO` and `GL`; `""` otherwise | ECBS TR201 V3.23 Table 4, note 3 |
| `iban.country.currency_iso4217` | older codes | current codes | ISO 4217; EPC409-09 v8.0 §5 |
| `iban.country.central_bank_url` | `http://` URLs | `https://` URLs | — |
| `iban.country.iana`, `iban.country.iso3166` | some copied or outdated values | IANA and ISO lists | Section 2.3 |
| Country getter release scope (Section 2) | example and supplemental metadata getters are available | deferred beyond v0.1.0; country snapshots contain only in-scope fields | v0.1.0 registry fields |
| `iban.national_checksum.mod97_10` | answers for MK with letters | MK with letters is unsupported | Section 4.5 |
| `iban.config.disable_gmp` | a runtime setting | nothing to select | — |
| `iban.oo.iban_wrapper`, `iban.oo.country_wrapper` | mutable objects; unused arguments | immutable values | Section 4.8 |

---

## 8. Session and Handover Log

| Date (UTC) | Role | Session | What happened |
| --- | --- | --- | --- |
| 2026-12-04 | Spec writer | Go port session | Read `globalcitizen/php-iban` `v5.03b` source, tests and data to record its observable behaviour; removed the local checkout. Scaffolded this repository without implementation code. Wrote this specification from that behaviour and the public standards cited above, including the confusion table of Section 4.6, which was written from the stated principle and not transcribed. Had the specification reviewed five times by an independent reviewer and folded the findings in. |
| 2026-12-04 | Spec handover | Shared fixture-owner session | Clarified the validation and error contract and documented how to compare the additional synthetic cases. |
| 2026-12-04 | Spec handover | Shared fixture owner | Mirrored the Release 103 structural facts, CIN cases and raw national-operation findings. |
| 2026-12-04 | Implementer | Go implementation session | Implemented from this specification, the reviewed structural facts, and synced black-box fixtures. Did not read the PHP source, tests or data. |
| 2026-12-05 | Maintainer | Release confirmation | Approved the 89-prefix Release 103 scope, publication of the cited SWIFT-derived structural facts under MIT, and the independently authored visual-confusion table. |

The Release 103 TXT digest awaits the maintainer's browser download and does not block v0.1.0.

**For the implementer, once the fixtures confirm them:** the Belgian rule, the Norwegian rule and the
MOD 97-10 pair computation of `globalcitizen/php-iban` `v5.03b` each fail a case that the public
standard decides otherwise. Report each to that project with a minimal reproduction, say that parity
testing found it, and link the reports from the pull request.
