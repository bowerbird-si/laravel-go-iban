package iban

// Initial records for core integration tests come from design/SPEC.md, sections
// 2.3 and 4.3–4.7. The full Release 103 table replaces these records.
var registry = []countryRecord{
	{
		code: "BE", name: "Belgium", layout: "3!n7!n2!n", iban: "BE68539007547034",
		bban: "539007547034", currency: "EUR", bankURL: "https://www.nbb.be/",
		bank: OffsetRange{0, 2, true}, national: OffsetRange{10, 11, true},
		elements: []element{{3, 'n'}, {7, 'n'}, {2, 'n'}}, length: 12,
	},
	{
		code: "NL", name: "Netherlands", layout: "4!a10!n", iban: "NL91ABNA0417164300",
		bban: "ABNA0417164300", currency: "EUR", bank: OffsetRange{0, 3, true},
		elements: []element{{4, 'a'}, {10, 'n'}}, length: 14,
	},
}
