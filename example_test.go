package iban_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-iban"
)

func Example() {
	value, err := iban.Parse("IBAN: be68 5390-0754 7034")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(value.Human())
	fmt.Println(value.Obfuscated())
	// Output:
	// BE68 5390 0754 7034
	// BE** **** **** 7034
}
