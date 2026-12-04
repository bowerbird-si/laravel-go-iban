package iban

import (
	"slices"
	"strings"
	"testing"
)

func TestConfusionOrder(t *testing.T) {
	for source, want := range map[byte]string{'B': "368PR", 'G': "69CS", 'I': "1JL", 'H': "N", '4': ""} {
		if got := confusions(source); got != want {
			t.Errorf("confusions(%q) = %q; want %q", source, got, want)
		}
	}
}

func TestSuggestionsRejectOutOfRange(t *testing.T) {
	for _, input := range []string{"", "BE68", strings.Repeat("X", 35), strings.Repeat(" ", MaxInputBytes+1)} {
		if got := MistranscriptionSuggestions(input); got != nil {
			t.Errorf("MistranscriptionSuggestions(%q) = %v; want nil", input, got)
		}
	}
}

func FuzzMistranscriptionSuggestions(f *testing.F) {
	for _, seed := range []string{"BE68539O07547O34", "BE68000000012789", "VG96VPVG00000L2345678901", "\xff"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		results := MistranscriptionSuggestions(input)
		if len(results) == 0 && results != nil {
			t.Fatal("empty result should be nil")
		}
		for index, result := range results {
			if !VerifyStrict(result.Machine()) || slices.Contains(results[:index], result) {
				t.Fatal("invalid or duplicate suggestion")
			}
		}
	})
}

func TestBelgianSuggestionOrder(t *testing.T) {
	for input, want := range map[string][]string{
		"BE68539O07547O34": {"BE68539007547034"},
		"BE68000000012789": {"BE68000000072789", "BE63000000012739"},
		"BE68539007547034": nil,
	} {
		var got []string
		for _, candidate := range MistranscriptionSuggestions(input) {
			got = append(got, candidate.Machine())
		}
		if !slices.Equal(got, want) {
			t.Errorf("suggestions(%q) = %v; want %v", input, got, want)
		}
	}
}
