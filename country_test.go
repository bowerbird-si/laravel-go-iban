package iban

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestRelease103Registry(t *testing.T) {
	var facts struct {
		Countries []struct {
			Code                  string `json:"country"`
			Name                  string
			SEPA                  bool   `json:"is_sepa"`
			EU                    bool   `json:"is_eu_member"`
			Length                int    `json:"iban_length"`
			Layout                string `json:"bban_structure"`
			Bank, Branch, Account []int
		}
	}
	readFixtureJSON(t, "design/countries.json", &facts)
	codes := slices.Collect(Countries())
	if len(codes) != 89 || len(codes) != len(facts.Countries) {
		t.Fatalf("registry has %d prefixes and %d factual rows", len(codes), len(facts.Countries))
	}
	for index, row := range facts.Countries {
		t.Run(row.Code, func(t *testing.T) {
			c, found := LookupCountry(strings.ToLower(row.Code))
			if !found || codes[index] != row.Code || c.Name() != row.Name ||
				c.SEPA() != row.SEPA || c.IsEUMember() != row.EU || !c.SWIFTOfficial() ||
				c.IBANLength() != row.Length || c.BBANLength() != row.Length-4 ||
				c.BBANFormatSWIFT() != row.Layout || c.IBANFormatSWIFT() != row.Code+"2!n"+row.Layout {
				t.Fatalf("registry entry differs from its reviewed facts")
			}
			if strings.Contains(c.Name(), "@") {
				t.Fatal("unexpected contact data in country name")
			}
			if c.BankIDOffsets() != rowRange(row.Bank) || c.BranchIDOffsets() != rowRange(row.Branch) {
				t.Fatal("registry offsets differ from the reviewed facts")
			}
			raw := row.Code + "00"
			var groups []string
			for _, element := range regexp.MustCompile(`([1-9][0-9]*)!([nac])`).FindAllStringSubmatch(row.Layout, -1) {
				width := 0
				for _, digit := range element[1] {
					width = width*10 + int(digit-'0')
				}
				char := map[string]string{"n": "3", "a": "K", "c": "R"}[element[2]]
				group := strings.Repeat(char, width)
				groups = append(groups, group)
				raw += group
			}
			machine, err := SetChecksum(raw)
			if err != nil {
				t.Fatal(err)
			}
			iban, err := ParseStrict(machine)
			if err != nil || iban.Country() != c {
				t.Fatalf("synthetic example failed strict validation: %v", err)
			}
			bbanMatches := regexp.MustCompile(c.BBANFormatRegex()).FindStringSubmatch(iban.BBAN())
			ibanMatches := regexp.MustCompile(c.IBANFormatRegex()).FindStringSubmatch(machine)
			if !slices.Equal(bbanMatches, append([]string{iban.BBAN()}, groups...)) ||
				!slices.Equal(ibanMatches, append([]string{machine, iban.Checksum()}, groups...)) {
				t.Fatal("pattern group boundaries differ from the reviewed layout")
			}
			if iban.Account() != rangePart(iban.BBAN(), rowRange(row.Account)) {
				t.Fatal("account extraction differs from the reviewed facts")
			}
		})
	}
}

func rowRange(row []int) OffsetRange {
	if len(row) == 0 {
		return OffsetRange{}
	}
	return OffsetRange{Start: row[0] - 1, Stop: row[1] - 1, Valid: true}
}

func TestRegistrySourceNotice(t *testing.T) {
	notice, err := os.ReadFile("NOTICE")
	if err != nil || !strings.Contains(string(notice), "Unicode") {
		t.Fatalf("missing Unicode source notice: %v", err)
	}
}
