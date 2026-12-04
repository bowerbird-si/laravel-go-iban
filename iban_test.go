package iban

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"unsafe"
)

func TestParsePreconditions(t *testing.T) {
	for _, tc := range []struct {
		input  string
		strict bool
		want   error
	}{
		{"", false, ErrInvalidLength},
		{"be", true, ErrInvalidFormat},
		{"1E685", false, ErrInvalidFormat},
		{"IBANBE68539007547034", true, ErrUnknownCountry},
		{"IBAN:BE68539007547034", true, ErrInvalidFormat},
		{strings.Repeat(" ", MaxInputBytes+1), true, ErrInvalidLength},
	} {
		_, err := parse(tc.input, tc.strict)
		if !errors.Is(err, tc.want) {
			t.Errorf("parse(%q, %t) error = %v; want %v", tc.input, tc.strict, err, tc.want)
		}
	}
}

func TestZeroValueEncoding(t *testing.T) {
	var zero IBAN
	if !zero.IsZero() || zero.Parts() != (Parts{}) || zero.Human() != "" || zero.Obfuscated() != "" {
		t.Errorf("unexpected zero IBAN")
	}
	if data, err := json.Marshal(zero); string(data) != `""` || err != nil {
		t.Errorf("zero JSON = %s, %v", data, err)
	}
	if value, err := zero.Value(); value != nil || err != nil {
		t.Errorf("zero SQL value = %v, %v", value, err)
	}
	for _, source := range []any{nil, "", []byte(nil)} {
		if err := zero.Scan(source); err != nil || !zero.IsZero() {
			t.Errorf("Scan(%v) = %v, %v", source, zero, err)
		}
	}
	if err := json.Unmarshal([]byte("12"), &zero); !errors.Is(err, ErrInvalidFormat) {
		t.Errorf("numeric JSON error = %v", err)
	}
}

func FuzzParse(f *testing.F) {
	for _, seed := range []string{"BE68539007547034", "IBAN: be68 5390", "\x00\xff", strings.Repeat(" ", MaxInputBytes+1)} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		_ = ExtractParts(input)
		_, _ = VerifyNationalChecksum(input)
		_, _ = FindNationalChecksum(input)
		if repaired, err := SetNationalChecksum(input); err == nil {
			if !VerifyStrict(repaired) {
				t.Fatal("repair returned a structurally invalid IBAN")
			}
			if status, err := VerifyNationalChecksum(repaired); status != NationalChecksumValid || err != nil {
				t.Fatalf("repaired digits failed national validation: %v, %v", status, err)
			}
		}
		for _, strict := range []bool{false, true} {
			value, err := parse(input, strict)
			if err != nil {
				continue
			}
			if roundtrip, err := ParseStrict(value.Machine()); roundtrip != value || err != nil {
				t.Fatalf("electronic form failed round trip: %v", err)
			}
			if roundtrip, err := Parse(value.Human()); roundtrip != value || err != nil {
				t.Fatalf("paper form failed round trip: %v", err)
			}
		}
	})
}

func FuzzVerify(f *testing.F) {
	for _, seed := range []string{"BE68539007547034", "BE99000000000063", "\xff"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		if _, err := Parse(input); Verify(input) != (err == nil) {
			t.Fatal("Verify and Parse disagree")
		}
		if _, err := ParseStrict(input); VerifyStrict(input) != (err == nil) {
			t.Fatal("VerifyStrict and ParseStrict disagree")
		}
	})
}

func TestBelgianIBAN(t *testing.T) {
	const machine = "BE68539007547034"
	want := Parts{Country: "BE", Checksum: "68", BBAN: "539007547034", Bank: "539", Account: "007547034", NationalChecksum: "34"}
	for _, input := range []string{machine, "BE68 5390 0754 7034", "be68-5390-0754-7034", "IBAN: be68 5390 0754 7034"} {
		value, err := Parse(input)
		if err != nil || value.Machine() != machine || value.Parts() != want {
			t.Fatalf("Parse(%q) = %q, %v, parts %+v", input, value.Machine(), err, value.Parts())
		}
	}
	for input, want := range map[string]error{
		"BE00000000000002": ErrInvalidChecksum, "BE01000000000081": ErrInvalidChecksum,
		"BE99000000000063": ErrInvalidChecksum, "BE68539007547035": ErrInvalidChecksum,
		"BE68539007547043": ErrInvalidChecksum, "BE6853900754703": ErrInvalidLength,
		"BE685390075470340": ErrInvalidLength, "BE685390075470X4": ErrInvalidStructure,
		"be68539007547034": ErrInvalidFormat, "BE68 5390 0754 7034": ErrInvalidFormat,
	} {
		if _, err := ParseStrict(input); !errors.Is(err, want) {
			t.Errorf("ParseStrict(%q) error = %v; want %v", input, err, want)
		}
	}
	country, ok := LookupCountry("be")
	if !ok || country.IBANLength() != 16 || country.IBANFormatSWIFT() != "BE2!n3!n7!n2!n" ||
		!country.SEPA() || !country.IsEUMember() {
		t.Errorf("unexpected Belgian registry entry")
	}
	if status, err := VerifyNationalChecksum(machine); status != NationalChecksumValid || err != nil {
		t.Errorf("national validation = %v, %v", status, err)
	}
	if output, err := SetNationalChecksum("BE00539007547000"); output != machine || err != nil {
		t.Errorf("national repair = %q, %v", output, err)
	}
}

func TestIBANEncoding(t *testing.T) {
	const machine = "BE68539007547034"
	value, err := ParseStrict(machine)
	if err != nil {
		t.Fatal(err)
	}
	var encoded IBAN
	for _, input := range []string{`"be68 5390 0754 7034"`, `"BE68539007547034"`} {
		if err := json.Unmarshal([]byte(input), &encoded); err != nil || encoded != value {
			t.Fatalf("decode = %v, %v", encoded, err)
		}
	}
	if err := json.Unmarshal([]byte(`"BE68539007547035"`), &encoded); !errors.Is(err, ErrInvalidChecksum) || encoded != value {
		t.Errorf("failed decode changed value or returned unexpected error: %v", err)
	}
	if err := encoded.Scan([]byte(machine)); err != nil || encoded != value {
		t.Errorf("scan = %v, %v", encoded, err)
	}
	if val, err := encoded.Value(); val != machine || err != nil {
		t.Errorf("SQL value = %v, %v", val, err)
	}
}

func TestJSONInputLimit(t *testing.T) {
	const machine = "BE68539007547034"
	value, err := ParseStrict(machine)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{MaxInputBytes - len(machine) + 1, MaxInputBytes} {
		token := []byte(`"` + strings.Repeat(`\u0020`, n) + machine + `"`)
		got := value
		if err := json.Unmarshal(token, &got); !errors.Is(err, ErrInvalidLength) || got != value {
			t.Fatalf("oversized JSON changed receiver or returned unexpected error: %v", err)
		}
	}
	allowed := []byte(`"` + strings.Repeat(`\u0020`, MaxInputBytes-len(machine)) + machine + `"`)
	var got IBAN
	if err := json.Unmarshal(allowed, &got); err != nil || got != value {
		t.Fatalf("valid escaped JSON failed: %v", err)
	}
}

func TestImmutableChecksumRepair(t *testing.T) {
	value, err := ParseStrict("BE46000123456700")
	if err != nil {
		t.Fatal(err)
	}
	same, err := value.WithChecksum()
	if err != nil || same != value {
		t.Fatalf("recomputing valid digits changed the value: %v", err)
	}
	fixed, err := value.WithNationalChecksum()
	if err != nil || fixed == value || value.Machine() != "BE46000123456700" ||
		!VerifyStrict(fixed.Machine()) || fixed.VerifyNationalChecksum() != NationalChecksumValid {
		t.Fatalf("repair failed or changed the original: %v", err)
	}
	var zero IBAN
	if _, err := zero.WithChecksum(); !errors.Is(err, ErrInvalidLength) {
		t.Errorf("zero international repair error = %v", err)
	}
	if _, err := zero.WithNationalChecksum(); !errors.Is(err, ErrInvalidLength) {
		t.Errorf("zero national repair error = %v", err)
	}
	dutch, err := ParseStrict("NL91ABNA0417164300")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := dutch.WithNationalChecksum(); !errors.Is(err, ErrNationalChecksumUnsupported) {
		t.Errorf("unsupported national repair error = %v", err)
	}
}

func TestOversizedJSONRejectsBeforeAllocating(t *testing.T) {
	data := []byte(`"` + strings.Repeat(`\u0020`, MaxInputBytes+1) + `"`)
	var value IBAN
	var err error
	allocations := testing.AllocsPerRun(25, func() {
		err = value.UnmarshalJSON(data)
	})
	if !errors.Is(err, ErrInvalidLength) || allocations != 0 {
		t.Fatalf("oversized JSON error = %v, allocations per rejection = %g", err, allocations)
	}
}

func TestParseStrictDetachesInput(t *testing.T) {
	const machine = "BE68539007547034"
	buffer := strings.Repeat("x", 4096) + machine
	input := buffer[len(buffer)-len(machine):]
	value, err := ParseStrict(input)
	if err != nil || value.Machine() != machine {
		t.Fatalf("strict parse failed: %v", err)
	}
	if unsafe.StringData(value.Machine()) == unsafe.StringData(input) {
		t.Fatal("strict parse retained the input buffer")
	}
}
