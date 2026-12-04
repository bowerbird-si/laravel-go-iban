package iban

import (
	"slices"
	"strings"
)

// confusions is the independently authored visual-confusion table in design/SPEC.md.
func confusions(b byte) string {
	switch b {
	case '0':
		return "DOQ"
	case '1':
		return "7IL"
	case '2':
		return "Z"
	case '3':
		return "8B"
	case '5':
		return "S"
	case '6':
		return "BG"
	case '7':
		return "1T"
	case '8':
		return "3B"
	case '9':
		return "GQ"
	case 'B':
		return "368PR"
	case 'C':
		return "GO"
	case 'D':
		return "0"
	case 'E':
		return "F"
	case 'F':
		return "EPT"
	case 'G':
		return "69CS"
	case 'H':
		return "N"
	case 'I':
		return "1JL"
	case 'J':
		return "IU"
	case 'K':
		return "RX"
	case 'L':
		return "1I"
	case 'M':
		return "NW"
	case 'N':
		return "MH"
	case 'O':
		return "0CQ"
	case 'P':
		return "BFR"
	case 'Q':
		return "09O"
	case 'R':
		return "BKP"
	case 'S':
		return "5G"
	case 'T':
		return "7F"
	case 'U':
		return "JV"
	case 'V':
		return "UWY"
	case 'W':
		return "MV"
	case 'X':
		return "K"
	case 'Y':
		return "V"
	case 'Z':
		return "2"
	default:
		return ""
	}
}

// MistranscriptionSuggestions finds valid IBANs after plausible character swaps,
// like PHP's iban_mistranscription_suggestions. For example, "BE68539O07547O34"
// suggests "BE68539007547034".
func MistranscriptionSuggestions(s string) []IBAN {
	if len(s) > MaxInputBytes {
		return nil
	}
	s = ToMachineFormat(s)
	if len(s) < 5 || len(s) > 34 || VerifyStrict(s) {
		return nil
	}
	var result []IBAN
	add := func(candidate string) {
		value, err := ParseStrict(candidate)
		if err == nil && !slices.Contains(result, value) {
			result = append(result, value)
		}
	}
	var counts [256]int
	for i := range len(s) {
		counts[s[i]]++
		for _, replacement := range confusions(s[i]) {
			add(s[:i] + string(replacement) + s[i+1:])
		}
	}
	for i := range len(s) {
		b := s[i]
		if counts[b] < 2 {
			continue
		}
		counts[b] = 0
		for _, replacement := range confusions(b) {
			add(strings.ReplaceAll(s, string(b), string(replacement)))
		}
	}
	return result
}
