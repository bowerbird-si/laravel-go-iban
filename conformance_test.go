package iban

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const fixtureDir = "testdata/conformance"

type fixtureCase struct {
	ID, Ability, Op string
	Input           struct {
		IBAN, Value, Numeric, Country, Initial, Override string
		MachineFormatOnly                                bool     `json:"machine_format_only"`
		CheckCodes                                       []string `json:"check_codes"`
	}
	Expected json.RawMessage
}

type fixtureOverride struct {
	Reason   string
	SpecRow  string `json:"spec_row"`
	Expected json.RawMessage
}

func readFixtureJSON(t *testing.T, path string, target any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, target); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

func TestConformance(t *testing.T) {
	var manifest struct {
		Version int `json:"format_version"`
		Total   int `json:"total_cases"`
		Files   map[string]int
	}
	readFixtureJSON(t, filepath.Join(fixtureDir, "manifest.json"), &manifest)
	if manifest.Version != 1 {
		t.Fatalf("unsupported fixture format %d", manifest.Version)
	}
	matrix, err := os.ReadFile("parity.toml")
	if err != nil {
		t.Fatal(err)
	}
	countLine := regexp.MustCompile(`(?m)^count = (\d+)$`).FindSubmatch(matrix)
	if countLine == nil || string(countLine[1]) != strconv.Itoa(manifest.Total) {
		t.Fatal("fixture manifest count differs from parity.toml")
	}
	for _, group := range []string{"checksum", "country", "format", "mistranscriptions", "national_checksum", "oo", "parts", "verify"} {
		if manifest.Files[group+".json"] <= 0 {
			t.Errorf("missing required fixture group %q", group)
		}
	}
	abilities := make(map[string]bool)
	for _, match := range regexp.MustCompile(`(?m)^id = "([^"]+)"$`).FindAllStringSubmatch(string(matrix), -1) {
		abilities[match[1]] = true
	}

	overrides := make(map[string]fixtureOverride)
	readFixtureJSON(t, "testdata/go-overrides.json", &overrides)
	spec, err := os.ReadFile("design/SPEC.md")
	if err != nil {
		t.Fatal(err)
	}
	_, differences, _ := strings.Cut(string(spec), "\n## 7. Deliberate Differences from PHP")
	differences, _, _ = strings.Cut(differences, "\n## 8.")
	for id, override := range overrides {
		if override.SpecRow == "" || strings.Count(differences, override.SpecRow) != 1 {
			t.Errorf("override %q must reference a unique row in spec section 7", id)
		}
	}

	seen := make(map[string]bool)
	for file, count := range manifest.Files {
		var group struct {
			GeneratedBy struct {
				Version int `json:"format_version"`
			} `json:"generated_by"`
			Cases []fixtureCase
		}
		readFixtureJSON(t, filepath.Join(fixtureDir, file), &group)
		if group.GeneratedBy.Version != 1 || len(group.Cases) != count {
			t.Fatalf("%s: format %d, count %d (want %d)", file, group.GeneratedBy.Version, len(group.Cases), count)
		}
		for _, fixture := range group.Cases {
			if seen[fixture.ID] || !abilities[fixture.Ability] {
				t.Fatalf("%s: duplicate case or unknown ability %q", fixture.ID, fixture.Ability)
			}
			seen[fixture.ID] = true
			t.Run(fixture.ID, func(t *testing.T) {
				got, err := json.Marshal(runFixture(t, fixture))
				if err != nil {
					t.Fatal(err)
				}
				want := fixture.Expected
				if override, ok := overrides[fixture.ID]; ok {
					if strings.TrimSpace(override.Reason) == "" || jsonEqual(got, want) {
						t.Fatalf("stale or unexplained Go override")
					}
					want = override.Expected
				}
				if !jsonEqual(got, want) {
					t.Errorf("got %s; want %s", got, want)
				}
			})
		}
	}
	if len(seen) != manifest.Total {
		t.Errorf("ran %d cases; manifest says %d", len(seen), manifest.Total)
	}
	for id := range overrides {
		if !seen[id] {
			t.Errorf("override %q no longer has a fixture", id)
		}
	}
}

func jsonEqual(a, b []byte) bool {
	canonical := func(data []byte) []byte {
		var value any
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.UseNumber()
		if decoder.Decode(&value) != nil {
			return nil
		}
		encoded, _ := json.Marshal(value)
		return encoded
	}
	left, right := canonical(a), canonical(b)
	return left != nil && right != nil && bytes.Equal(left, right)
}

func fixtureResult[T any](value T, err error) any {
	if err == nil {
		return value
	}
	for name, sentinel := range map[string]error{
		"ErrInvalidFormat": ErrInvalidFormat, "ErrInvalidLength": ErrInvalidLength,
		"ErrUnknownCountry": ErrUnknownCountry, "ErrInvalidStructure": ErrInvalidStructure,
		"ErrInvalidChecksum": ErrInvalidChecksum, "ErrInvalidNationalChecksum": ErrInvalidNationalChecksum,
		"ErrNationalChecksumUnsupported": ErrNationalChecksumUnsupported,
	} {
		if errors.Is(err, sentinel) {
			return map[string]string{"error": name}
		}
	}
	panic(err)
}

func renderNationalFind(s string, expected json.RawMessage) any {
	value, err := FindNationalChecksum(s)
	if err == nil && len(expected) > 0 && isDigit(expected[0]) && !strings.HasPrefix(value, "0") {
		number, conversion := strconv.Atoi(value)
		if conversion == nil {
			return number
		}
	}
	return fixtureResult(value, err)
}

func renderNationalVerify(s string) any {
	status, err := VerifyNationalChecksum(s)
	if err != nil {
		return fixtureResult(status, err)
	}
	if status == NationalChecksumUnsupported {
		return ""
	}
	return status == NationalChecksumValid
}

func renderParts(p Parts) map[string]string {
	return map[string]string{
		"country": p.Country, "checksum": p.Checksum, "bban": p.BBAN,
		"bank": p.Bank, "branch": p.Branch, "account": p.Account, "nationalchecksum": p.NationalChecksum,
	}
}

func runFixture(t *testing.T, f fixtureCase) any {
	in := f.Input
	switch f.Op {
	case "verify_iban", "verify_iban_padded":
		if in.MachineFormatOnly {
			return VerifyStrict(in.IBAN)
		}
		return Verify(in.IBAN)
	case "iban_to_machine_format":
		return ToMachineFormat(in.IBAN)
	case "iban_to_human_format":
		return ToHumanFormat(in.IBAN)
	case "iban_to_obfuscated_format":
		return fixtureResult(ToObfuscatedFormat(in.IBAN))
	case "iban_verify_checksum":
		return VerifyChecksum(in.IBAN)
	case "iban_find_checksum", "oo_iban_find_checksum":
		return fixtureResult(FindChecksum(in.IBAN))
	case "iban_set_checksum", "oo_iban_set_checksum":
		return fixtureResult(SetChecksum(in.IBAN))
	case "iban_checksum_string_replace":
		return ChecksumStringReplace(in.Value)
	case "iban_mod97_10", "iban_mod97_10_no_gmp":
		return IsMod97One(in.Numeric)
	case "iban_mod97_10_checksum":
		return fixtureResult(Mod97(in.Numeric))
	case "iban_get_parts":
		return renderParts(ExtractParts(in.IBAN))
	case "iban_get_country_part":
		return CountryPart(in.IBAN)
	case "iban_get_checksum_part":
		return ChecksumPart(in.IBAN)
	case "iban_get_bban_part":
		return BBANPart(in.IBAN)
	case "iban_get_bank_part":
		return BankPart(in.IBAN)
	case "iban_get_branch_part":
		return BranchPart(in.IBAN)
	case "iban_get_account_part":
		return AccountPart(in.IBAN)
	case "iban_get_nationalchecksum_part":
		return NationalChecksumPart(in.IBAN)
	case "iban_verify_nationalchecksum":
		return renderNationalVerify(in.IBAN)
	case "iban_find_nationalchecksum":
		return renderNationalFind(in.IBAN, f.Expected)
	case "iban_set_nationalchecksum", "oo_iban_set_national_checksum":
		return fixtureResult(SetNationalChecksum(in.IBAN))
	case "iban_mistranscription_suggestions":
		result := []string{}
		for _, candidate := range MistranscriptionSuggestions(in.IBAN) {
			result = append(result, candidate.Machine())
		}
		return result
	case "iban_countries_summary":
		present := make(map[string]bool, len(in.CheckCodes))
		for _, code := range in.CheckCodes {
			_, present[code] = LookupCountry(code)
		}
		return map[string]any{"count": len(slices.Collect(Countries())), "present": present}
	case "oo_iban_snapshot", "oo_iban_override_args":
		return renderIBANSnapshot(t, f)
	}
	if strings.HasPrefix(f.Op, "iban_country_") || f.Op == "oo_country_snapshot" {
		return renderCountryFixture(t, f)
	}
	t.Fatalf("unknown operation %q", f.Op)
	return nil
}

func renderIBANSnapshot(t *testing.T, f fixtureCase) any {
	t.Helper()
	if f.Op == "oo_iban_override_args" {
		value, err := Parse(f.Input.Initial)
		if err != nil {
			return fixtureResult(value, err)
		}
		return map[string]any{
			"verify_with_arg": Verify(f.Input.Override), "verify_machine_with_arg": VerifyStrict(f.Input.Override),
			"country_with_arg": value.CountryCode(), "checksum_with_arg": value.Checksum(),
			"national_checksum_with_arg": value.NationalChecksum(),
		}
	}
	s := f.Input.IBAN
	value, err := Parse(s)
	if err != nil {
		return fixtureResult(value, err)
	}
	var expected map[string]json.RawMessage
	if err := json.Unmarshal(f.Expected, &expected); err != nil {
		t.Fatal(err)
	}
	return map[string]any{
		"verify": Verify(s), "verify_machine_format_only": VerifyStrict(s),
		"machine_format": value.Machine(), "human_format": value.Human(), "obfuscated_format": value.Obfuscated(),
		"country": value.CountryCode(), "checksum": value.Checksum(), "bban": value.BBAN(),
		"bank": value.Bank(), "branch": value.Branch(), "account": value.Account(),
		"national_checksum": value.NationalChecksum(), "verify_checksum": VerifyChecksum(s),
		"find_checksum": fixtureResult(FindChecksum(s)), "parts": renderParts(value.Parts()),
		"verify_national_checksum": renderNationalVerify(s),
		"find_national_checksum":   renderNationalFind(s, expected["find_national_checksum"]),
		"countries_count":          len(slices.Collect(Countries())),
	}
}

func renderOffsets(r OffsetRange) map[string]string {
	if !r.Valid {
		return map[string]string{"start": "", "stop": ""}
	}
	return map[string]string{"start": strconv.Itoa(r.Start), "stop": strconv.Itoa(r.Stop)}
}

func flagString(value bool) string {
	if value {
		return "1"
	}
	return "0"
}

func renderCountryFixture(t *testing.T, f fixtureCase) any {
	t.Helper()
	c, found := LookupCountry(f.Input.Country)
	if !found && f.Op == "oo_country_snapshot" {
		return map[string]bool{"found": false}
	}
	// Dispatch first so an unsupported prefix cannot hide an unknown operation.
	value := countryOperation(t, c, f)
	if _, deferred := value.(deferredCountryGetter); !found && !deferred {
		return false
	}
	return value
}

type deferredCountryGetter struct {
	Scope string `json:"scope"`
}

func countryOperation(t *testing.T, c Country, f fixtureCase) any {
	t.Helper()
	switch f.Op {
	case "iban_country_get_country_name":
		return c.Name()
	case "iban_country_get_bban_format_swift":
		return c.BBANFormatSWIFT()
	case "iban_country_bban_format_matches":
		return regexp.MustCompile(c.BBANFormatRegex()).MatchString(f.Input.Value)
	case "iban_country_get_bban_length":
		return strconv.Itoa(c.BBANLength())
	case "iban_country_get_iban_format_swift":
		return c.IBANFormatSWIFT()
	case "iban_country_iban_format_matches":
		return regexp.MustCompile(c.IBANFormatRegex()).MatchString(f.Input.Value)
	case "iban_country_get_iban_length":
		return strconv.Itoa(c.IBANLength())
	case "iban_country_get_bankid_offsets":
		return renderOffsets(c.BankIDOffsets())
	case "iban_country_get_branchid_offsets":
		return renderOffsets(c.BranchIDOffsets())
	case "iban_country_get_nationalchecksum_offsets":
		return renderOffsets(c.NationalChecksumOffsets())
	case "iban_country_get_country_swift_official":
		return flagString(c.SWIFTOfficial())
	case "iban_country_is_sepa":
		return flagString(c.SEPA())
	case "iban_country_get_domestic_example_present", "iban_country_get_bban_example_length",
		"iban_country_get_iban_example_valid", "iban_country_get_registry_edition",
		"iban_country_get_iana", "iban_country_get_iso3166", "iban_country_get_parent_registrar",
		"iban_country_get_currency_iso4217", "iban_country_get_central_bank_url",
		"iban_country_get_central_bank_name", "iban_country_get_membership":
		return deferredCountryGetter{Scope: "deferred beyond v0.1.0"}
	case "iban_country_get_is_eu_member":
		return c.IsEUMember()
	case "oo_country_snapshot":
		bank, branch, national := renderOffsets(c.BankIDOffsets()), renderOffsets(c.BranchIDOffsets()), renderOffsets(c.NationalChecksumOffsets())
		return map[string]any{
			"code": c.Code(), "name": c.Name(), "bban_length": strconv.Itoa(c.BBANLength()),
			"iban_length": strconv.Itoa(c.IBANLength()), "swift_official": flagString(c.SWIFTOfficial()),
			"is_sepa": flagString(c.SEPA()), "is_eu_member": c.IsEUMember(),
			"bank_id_start": bank["start"], "bank_id_stop": bank["stop"],
			"branch_id_start": branch["start"], "branch_id_stop": branch["stop"],
			"national_checksum_start": national["start"], "national_checksum_stop": national["stop"],
		}
	default:
		t.Fatalf("unknown country operation %q", f.Op)
		return nil
	}
}

func TestOOFixtureUsesSuppliedVerificationArgument(t *testing.T) {
	f := fixtureCase{Op: "oo_iban_override_args"}
	f.Input.Initial = "BE68539007547034"
	f.Input.Override = "BE68539007547035"
	got := renderIBANSnapshot(t, f).(map[string]any)
	if got["verify_with_arg"] != false || got["verify_machine_with_arg"] != false ||
		got["country_with_arg"] != "BE" || got["checksum_with_arg"] != "68" ||
		got["national_checksum_with_arg"] != "34" {
		t.Fatalf("snapshot did not verify the supplied argument and extract from the initial value: %v", got)
	}
}
