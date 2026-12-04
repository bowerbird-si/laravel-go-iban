package iban

import (
	"errors"
	"math/big"
	"strings"
	"testing"
)

func TestMod97(t *testing.T) {
	for _, digits := range []string{"0", "00098", strings.Repeat("0123", 256)} {
		integer, _ := new(big.Int).SetString(digits, 10)
		want := int(integer.Mod(integer, big.NewInt(97)).Int64())
		if got, err := Mod97(digits); got != want || err != nil {
			t.Errorf("Mod97 = %d, %v; want %d", got, err, want)
		}
	}
	for _, digits := range []string{"", "98\n", "９８", "a98"} {
		if _, err := Mod97(digits); !errors.Is(err, ErrInvalidFormat) {
			t.Errorf("Mod97(%q) error = %v", digits, err)
		}
	}
	if _, err := Mod97(strings.Repeat("1", MaxInputBytes+1)); !errors.Is(err, ErrInvalidLength) {
		t.Errorf("Mod97 length error = %v", err)
	}
	if !IsMod97One("98") || IsMod97One("100") || IsMod97One("") {
		t.Error("unexpected MOD 97 predicate result")
	}
}

func TestChecksumStringReplace(t *testing.T) {
	if got := ChecksumStringReplace("ABZ12ab-\xff"); got != "10113512ab-\xff" {
		t.Errorf("replacement = %q", got)
	}
}

func TestChecksum(t *testing.T) {
	if got, err := FindChecksum("iban: beXX-5390 0754 7034"); got != "68" || err != nil {
		t.Errorf("FindChecksum = %q, %v", got, err)
	}
	for _, input := range []string{"BE00000000000002", "BE01000000000081", "BE99000000000063"} {
		if VerifyChecksum(input) {
			t.Errorf("accepted noncanonical checksum in %q", input)
		}
		got, err := SetChecksum(input)
		if err != nil || !VerifyChecksum(got) {
			t.Errorf("SetChecksum(%q) = %q, %v", input, got, err)
		}
	}
	if got, err := SetChecksum("ZZ00539007547034"); err != nil || !VerifyChecksum(got) {
		t.Errorf("checksum for unregistered country = %q, %v", got, err)
	}
	if _, err := FindChecksum("BE68"); !errors.Is(err, ErrInvalidLength) {
		t.Errorf("FindChecksum length error = %v", err)
	}
	if _, err := FindChecksum("1E685"); !errors.Is(err, ErrInvalidFormat) {
		t.Errorf("FindChecksum format error = %v", err)
	}
}
