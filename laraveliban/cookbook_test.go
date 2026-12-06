package laraveliban_test

import (
	"context"
	"testing"
	"testing/fstest"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/bowerbird-si/laravel-go-iban"
	"github.com/bowerbird-si/laravel-go-iban/laraveliban"
)

type cookbookBeneficiary struct {
	Account string `json:"account"`
}

// cookbookAccepts runs one rule against one submitted string.
func cookbookAccepts(t *testing.T, check laraveliban.Rule, account string) bool {
	t.Helper()
	form := cookbookBeneficiary{Account: account}
	failures, err := validation.Validate(context.Background(), &form,
		rule.Field(&form.Account, rule.Required, check))
	if err != nil {
		t.Fatal(err)
	}
	return len(failures) == 0
}

// TestCookbookBeneficiaryForm verifies the recipe "Validate a beneficiary field in Laravel for Go".
func TestCookbookBeneficiaryForm(t *testing.T) {
	check, err := laraveliban.NewRule(
		laraveliban.SEPAOnly(),
		laraveliban.Message("Enter a SEPA IBAN for the :attribute."),
	)
	if err != nil {
		t.Fatal(err)
	}

	form := cookbookBeneficiary{Account: "be68 5390 0754 7034"}
	failures, err := validation.Validate(context.Background(), &form,
		rule.Field(&form.Account, rule.Required, check).Label("beneficiary account"))
	if err != nil || len(failures) != 0 {
		t.Fatalf("valid form: failures = %v, err = %v", failures, err)
	}
	// The rule has passed: parse the string to get the typed value for storage.
	value, err := iban.Parse(form.Account)
	if err != nil || value.Machine() != "BE68539007547034" {
		t.Errorf("Parse after validation = %v, %v", value, err)
	}

	for _, account := range []string{"BR7672940518367294051836729CA", "not an IBAN", "BE68 5390 0754 7035"} {
		form := cookbookBeneficiary{Account: account}
		failures, err := validation.Validate(context.Background(), &form,
			rule.Field(&form.Account, rule.Required, check).Label("beneficiary account"))
		if err != nil {
			t.Fatal(err)
		}
		got := failures.Messages("account")
		if len(got) != 1 || got[0] != "Enter a SEPA IBAN for the beneficiary account." {
			t.Errorf("%q: messages = %v", account, got)
		}
	}

	// An empty field fails rule.Required.
	if cookbookAccepts(t, check, "") {
		t.Error("an empty field must fail rule.Required")
	}

	// Without options the default message applies.
	plain, err := laraveliban.NewRule()
	if err != nil {
		t.Fatal(err)
	}
	form = cookbookBeneficiary{Account: "nope"}
	failures, _ = validation.Validate(context.Background(), &form, rule.Field(&form.Account, plain))
	if got := failures.Messages("account"); len(got) != 1 || got[0] != "The account must be a valid IBAN." {
		t.Errorf("default message = %v", got)
	}
}

// TestCookbookNationalChecksumIntake verifies the recipe "Choose how strictly to check national digits".
func TestCookbookNationalChecksumIntake(t *testing.T) {
	// Multinational intake: check national digits where a rule exists.
	verify, err := laraveliban.NewRule(laraveliban.VerifyNationalChecksum())
	if err != nil {
		t.Fatal(err)
	}
	// Belgian intake: the country has a rule and the account must pass it.
	require, err := laraveliban.NewRule(laraveliban.Countries("BE"), laraveliban.RequireNationalChecksum())
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		account         string
		verify, require bool
	}{
		{"BE68539007547034", true, true},
		{"BE46000123456700", false, false}, // international digits pass, national digits fail
		{"DE89370400440532013000", true, false},
		{"NL91ABNA0417164300", true, false},
	} {
		if got := cookbookAccepts(t, verify, tc.account); got != tc.verify {
			t.Errorf("verify rule on %s = %v, want %v", tc.account, got, tc.verify)
		}
		if got := cookbookAccepts(t, require, tc.account); got != tc.require {
			t.Errorf("require rule on %s = %v, want %v", tc.account, got, tc.require)
		}
	}

	// The same verdict is available without a rule.
	for account, want := range map[string]iban.NationalChecksumStatus{
		"BE68539007547034":       iban.NationalChecksumValid,
		"BE46000123456700":       iban.NationalChecksumInvalid,
		"DE89370400440532013000": iban.NationalChecksumUnsupported,
	} {
		value, err := iban.Parse(account)
		if err != nil {
			t.Fatal(err)
		}
		if got := value.VerifyNationalChecksum(); got != want {
			t.Errorf("%s status = %v, want %v", account, got, want)
		}
	}
}

// TestCookbookMaskedStatement verifies the recipe "Show masked accounts in a template".
func TestCookbookMaskedStatement(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{laraveliban.New()},
		Views: fstest.MapFS{
			"statement.html": {Data: []byte(`Paid from {{ibanObfuscated .}} ({{ibanHuman .}})`)},
		},
		Routes: laravel.Routes{Web: func(router *routing.Router, _ *config.Config) {
			router.Get("/statement", func(*web.Request) *web.Response {
				return web.View("statement", "IBAN: be68 5390-0754 7034")
			})
		}},
	})
	client.Get("/statement").AssertOK().
		AssertSee("Paid from BE** **** **** 7034 (BE68 5390 0754 7034)")
}
