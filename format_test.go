package iban

import (
	"errors"
	"strings"
	"testing"
)

func TestToMachineFormat(t *testing.T) {
	for input, want := range map[string]string{
		"\x00\t iiban: be68-5390.0754 7034\n": "BE68539007547034",
		"IBANIBANBE68":                        "IBANBE68",
		"\fIBAN BE68":                         "IBANBE68",
		"\u00a0IBAN BE68":                     "IBANBE68",
		"BÉ68\xff":                            "B68",
		"IBAN:":                               "",
		strings.Repeat("x", MaxInputBytes+1):  strings.Repeat("X", MaxInputBytes+1),
	} {
		if got := ToMachineFormat(input); got != want {
			t.Errorf("ToMachineFormat(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestPaperFormats(t *testing.T) {
	const input = "iban: be68-5390 0754 7034"
	if got := ToHumanFormat(input); got != "BE68 5390 0754 7034" {
		t.Errorf("human format = %q", got)
	}
	for input, want := range map[string]string{
		input: "BE** **** **** 7034", "BE6853": "BE68 53", "BE68539": "BE*8 539",
	} {
		if got, err := ToObfuscatedFormat(input); got != want || err != nil {
			t.Errorf("obfuscated format = %q, %v; want %q", got, err, want)
		}
	}
	for _, input := range []string{"BE685", strings.Repeat(" ", MaxInputBytes) + input} {
		if _, err := ToObfuscatedFormat(input); !errors.Is(err, ErrInvalidLength) {
			t.Errorf("obfuscated format error = %v", err)
		}
	}
}

func FuzzToMachineFormat(f *testing.F) {
	for _, seed := range []string{"", "\x00iiban: be68-5390", "\xff\u00a0IBAN\t", strings.Repeat("x", MaxInputBytes+1)} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		got := ToMachineFormat(s)
		if len(got) > len(s) {
			t.Fatalf("normalization grew input from %d to %d bytes", len(s), len(got))
		}
		for i := range len(got) {
			if !isLetter(got[i]) && !isDigit(got[i]) {
				t.Fatalf("normalization produced an invalid byte %q", got[i])
			}
		}
	})
}
