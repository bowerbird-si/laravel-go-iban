package laraveliban

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-iban"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

func TestRuleRejectsInvalidInput(t *testing.T) {
	rule, err := NewRule(Message("Invalid :attribute."))
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []any{nil, 123, true, []byte("BE68539007547034"), "bad"} {
		var failure *validation.Failure
		err := rule.Validate(context.Background(), validation.Field{Value: v, Present: true})
		if !errors.As(err, &failure) || failure.Rule != "iban" || failure.Message != "Invalid :attribute." {
			t.Errorf("rule failure for %T = %v", v, err)
		}
	}
}

func TestRuleRejectsInvalidOptions(t *testing.T) {
	for _, opt := range []RuleOption{Countries(), Countries("ZZ"), Message(""), nil} {
		if _, err := NewRule(opt); err == nil {
			t.Error("rule accepted an invalid option")
		}
	}
}

type ibanForm struct {
	Account string `json:"account"`
}

type recordingRule struct {
	rule   Rule
	fields []validation.Field
}

func (r *recordingRule) Validate(ctx context.Context, field validation.Field) error {
	r.fields = append(r.fields, field)
	return r.rule.Validate(ctx, field)
}

func TestLaravelSubmittedValueAndDefault(t *testing.T) {
	for _, tc := range []struct {
		name      string
		data      map[string]any
		fallback  string
		wantCall  bool
		wantValue any
	}{
		{"omitted", map[string]any{}, "", false, nil},
		{"blank", map[string]any{"account": ""}, "", false, nil},
		{"null", map[string]any{"account": nil}, "", false, nil},
		{"blank with default", map[string]any{"account": " "}, "invalid default", true, "invalid default"},
		{"submitted supersedes default", map[string]any{"account": "input"}, "invalid default", true, "input"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			form := ibanForm{Account: tc.fallback}
			// Validator.Input expects a target that has already been bound.
			if submitted, ok := tc.data["account"].(string); ok && strings.TrimSpace(submitted) != "" {
				form.Account = submitted
			}
			record := &recordingRule{}
			v := validation.Validator{Rules: validation.For(&form, rule.Field(&form.Account, record))}
			failures, err := v.Validate(context.Background(), validation.Input{
				Target: &form, Data: tc.data, DefaultsFromTarget: true,
			})
			if err != nil {
				t.Fatal(err)
			}
			if !tc.wantCall {
				if len(record.fields) != 0 || len(failures) != 0 {
					t.Fatalf("blank field reached validation: %v", failures)
				}
				return
			}
			if len(record.fields) != 1 || record.fields[0].Value != tc.wantValue || !record.fields[0].Present {
				t.Fatalf("observed fields %+v; wanted one call with %v", record.fields, tc.wantValue)
			}
			if len(failures) != 1 {
				t.Fatalf("wanted one validation failure, got %v", failures)
			}
		})
	}
}

func TestLaravelBoundIBANAndFormBinding(t *testing.T) {
	type boundForm struct {
		Account iban.IBAN `json:"account"`
	}
	valid, err := iban.ParseStrict("NL91ABNA0417164300")
	if err != nil {
		t.Fatal(err)
	}
	filter, err := NewRule(Countries("be", "BE"))
	if err != nil {
		t.Fatal(err)
	}
	bound := boundForm{Account: valid}
	failures, err := validation.Validate(context.Background(), &bound, rule.Field(&bound.Account, filter))
	if err != nil || len(failures) != 1 {
		t.Fatalf("Dutch bound IBAN passed Belgian filter: %v, %v", failures, err)
	}
	newRequest := func() *web.Request {
		req := httptest.NewRequest("POST", "/", strings.NewReader(`{"account":"BE68539007547035"}`))
		req.Header.Set("Content-Type", "application/json")
		return web.NewRequest(req)
	}
	typedRule := &recordingRule{rule: filter}
	err = newRequest().ValidateInto(&bound, rule.Field(&bound.Account, typedRule))
	if err == nil || len(typedRule.fields) != 0 {
		t.Fatalf("typed field should fail binding before the rule: %v", err)
	}

	var form ibanForm
	stringRule := &recordingRule{rule: filter}
	err = newRequest().ValidateInto(&form, rule.Field(&form.Account, rule.Required, stringRule))
	var inputErr *web.InputError
	if !errors.As(err, &inputErr) || len(stringRule.fields) != 1 {
		t.Fatalf("string field should reach the IBAN rule: %v", err)
	}
}

func TestViewFormatter(t *testing.T) {
	var absent *iban.IBAN
	format := formatView(iban.IBAN.Obfuscated)
	for _, input := range []any{nil, absent, "", iban.IBAN{}} {
		if got, err := format(input); got != "" || err != nil {
			t.Errorf("empty formatting = %q, %v", got, err)
		}
	}
	if got, err := format("be68 5390 0754 7034"); got != "BE** **** **** 7034" || err != nil {
		t.Errorf("formatting = %q, %v", got, err)
	}
	if _, err := format("bad"); err == nil {
		t.Error("formatter accepted invalid input")
	}
}

func TestLaravelJSONNumberIsRejected(t *testing.T) {
	request := httptest.NewRequest("POST", "/", strings.NewReader(`{"account":42}`))
	request.Header.Set("Content-Type", "application/json")
	var form ibanForm
	record := &recordingRule{}
	err := web.NewRequest(request).ValidateInto(&form, rule.Field(&form.Account, record))
	var inputErr *web.InputError
	if !errors.As(err, &inputErr) || len(record.fields) != 0 {
		t.Fatalf("number should fail binding before the rule, got %v and %v", err, record.fields)
	}
}

func TestRuleFilters(t *testing.T) {
	type namedString string
	const nationalMismatch = "BE46000123456700"
	for _, tc := range []struct {
		name    string
		options []RuleOption
		input   any
		valid   bool
	}{
		{"relaxed", nil, namedString("iban: be68 5390-0754 7034"), true},
		{"strict", []RuleOption{MachineFormatOnly()}, "be68539007547034", false},
		{"EU", []RuleOption{EUMemberOnly(), SEPAOnly()}, "BE68539007547034", true},
		{"SEPA outside EU", []RuleOption{SEPAOnly()}, "GB29NWBK60161331926819", true},
		{"EU excludes UK", []RuleOption{EUMemberOnly()}, "GB29NWBK60161331926819", false},
		{"unsupported optional", []RuleOption{VerifyNationalChecksum()}, "DE89370400440532013000", true},
		{"unsupported required", []RuleOption{RequireNationalChecksum()}, "DE89370400440532013000", false},

		{"default check", nil, nationalMismatch, true},
		{"national check", []RuleOption{VerifyNationalChecksum()}, nationalMismatch, false},
		{"required national", []RuleOption{RequireNationalChecksum()}, "BE68539007547034", true},
		{"intersect", []RuleOption{Countries("BE", "NL"), Countries("NL")}, "BE68539007547034", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			check, err := NewRule(tc.options...)
			if err != nil {
				t.Fatal(err)
			}
			err = check.Validate(context.Background(), validation.Field{Value: tc.input, Present: true})
			if (err == nil) != tc.valid {
				t.Errorf("valid = %t, error = %v; want valid = %t", err == nil, err, tc.valid)
			}
		})
	}
}

func TestLaravelRequestDefaultModes(t *testing.T) {
	const defaultValue = "BE68539007547034"
	for _, body := range []string{`{}`, `{"account":""}`, `{"account":null}`} {
		request := httptest.NewRequest("POST", "/", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		form := ibanForm{Account: defaultValue}
		record := &recordingRule{}
		if err := web.NewRequest(request).ValidateInto(&form, rule.Field(&form.Account, record)); err != nil {
			t.Fatalf("body %s: %v", body, err)
		}
		if len(record.fields) != 0 {
			t.Fatalf("body %s called the ordinary rule for a blank field", body)
		}
	}

	request := httptest.NewRequest("GET", "/?account=", nil)
	form := ibanForm{Account: defaultValue}
	record := &recordingRule{}
	if err := web.NewRequest(request).QueryInto(&form, rule.Field(&form.Account, record)); err != nil {
		t.Fatal(err)
	}
	if len(record.fields) != 1 || record.fields[0].Value != defaultValue || !record.fields[0].Present {
		t.Fatalf("query rule did not receive the default exactly once: %+v", record.fields)
	}
}
