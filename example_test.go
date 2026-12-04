package iban_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-iban"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	fmt.Println(iban.Version != "")
	// Output: true
}
