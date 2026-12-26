package compliance

import (
	"encoding/json"
	"github.com/OmniTrustILM/x509-compliance-provider/cmd/attributes"
	"github.com/OmniTrustILM/x509-compliance-provider/cmd/rules"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	publicKeyAlgorithmRule = "6dcf0d44-ddc3-11ec-9d64-0242ac120002"
	signatureAlgorithmRule = "b44d3ba2-e65a-11ec-8fea-0242ac120002"
	ellipticCurveRule      = "5f6baae8-e663-11ec-8fea-0242ac120002"
	keyLengthRule          = "7ed00480-e706-11ec-8fea-0242ac120002"
)

// expectedResults lists the rules that pass and fail for one certificate; every other rule is not applicable.
type expectedResults struct {
	Ok  []string `json:"ok"`
	Nok []string `json:"nok"`
}

func readCertificate(t *testing.T, name string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("testdata", name+".pem"))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func zlintRules(t *testing.T) []rules.Response {
	t.Helper()
	all, err := rService.GetRules("x509", nil)
	if err != nil {
		t.Fatal(err)
	}
	return slices.DeleteFunc(all, func(rule rules.Response) bool {
		return strings.HasPrefix(rule.Name, "cus_")
	})
}

func readExpectedResults(t *testing.T) map[string]expectedResults {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("testdata", "rule-results.json"))
	if err != nil {
		t.Fatal(err)
	}
	var expected map[string]expectedResults
	if err := json.Unmarshal(content, &expected); err != nil {
		t.Fatal(err)
	}
	return expected
}

func (e expectedResults) status(ruleName string) rules.RuleStatus {
	switch {
	case slices.Contains(e.Ok, ruleName):
		return rules.OK
	case slices.Contains(e.Nok, ruleName):
		return rules.NOK
	default:
		return rules.NA
	}
}

func TestZlintRuleResults(t *testing.T) {
	var requestRules []RequestRules
	names := map[string]string{}
	for _, rule := range zlintRules(t) {
		requestRules = append(requestRules, RequestRules{UUID: rule.UUID})
		names[rule.Name] = rule.UUID
	}

	for certificate, want := range readExpectedResults(t) {
		t.Run(certificate, func(t *testing.T) {
			response, err := tService.ComplianceCheck("x509", Request{
				Certificate: readCertificate(t, certificate),
				Rules:       requestRules,
			})
			if err != nil {
				t.Fatal(err)
			}
			if response.Status != NOK {
				t.Errorf("overall status: got %s, want %s", response.Status, NOK)
			}

			wantStatus := map[string]rules.RuleStatus{}
			for name := range names {
				wantStatus[name] = want.status(name)
			}
			got := map[string]rules.RuleStatus{}
			for _, rule := range response.Rules {
				got[rule.Name] = rule.Status
				if rule.UUID != names[rule.Name] {
					t.Errorf("%s: got UUID %q, want %q", rule.Name, rule.UUID, names[rule.Name])
				}
			}
			compareStatuses(t, got, wantStatus)
		})
	}
}

func compareStatuses(t *testing.T, got, want map[string]rules.RuleStatus) {
	t.Helper()
	for name, status := range want {
		if got[name] != status {
			t.Errorf("%s: got %q, want %q", name, got[name], status)
		}
	}
	for name := range got {
		if _, known := want[name]; !known {
			t.Errorf("unexpected rule %s in the response", name)
		}
	}
}

func TestEachZlintRuleRunsAlone(t *testing.T) {
	certificate := readCertificate(t, "tls-rsa2048")
	expected := readExpectedResults(t)["tls-rsa2048"]
	for _, rule := range zlintRules(t) {
		response, err := tService.ComplianceCheck("x509", Request{
			Certificate: certificate,
			Rules:       []RequestRules{{UUID: rule.UUID}},
		})
		if err != nil {
			t.Fatal(err)
		}
		want := []ResponseRules{{UUID: rule.UUID, Name: rule.Name, Status: expected.status(rule.Name)}}
		if !slices.Equal(response.Rules, want) {
			t.Errorf("got %v, want %v", response.Rules, want)
		}
	}
}

func TestCustomRules(t *testing.T) {
	tests := []struct {
		certificate, rule, condition, attribute string
		value                                   any
		want                                    Status
	}{
		{"tls-rsa2048", publicKeyAlgorithmRule, "Equals", "algorithm", "RSA", OK},
		{"tls-rsa2048", publicKeyAlgorithmRule, "NotEquals", "algorithm", "RSA", NOK},
		{"tls-ecdsa-p256-ov", publicKeyAlgorithmRule, "Equals", "algorithm", "ECDSA", OK},
		{"tls-rsa2048", publicKeyAlgorithmRule, "Unknown", "algorithm", "RSA", NA},
		{"root-ca-rsa4096", signatureAlgorithmRule, "Equals", "algorithm", "SHA256WITHRSA", OK},
		{"legacy-rsa1024-sha1", signatureAlgorithmRule, "NotEquals", "algorithm", "SHA1WITHRSA", NOK},
		{"tls-ecdsa-p256-ov", signatureAlgorithmRule, "Equals", "algorithm", "SHA384WITHECDSA", OK},
		{"tls-rsa2048", signatureAlgorithmRule, "Unknown", "algorithm", "SHA256WITHRSA", NA},
		{"tls-ecdsa-p256-ov", ellipticCurveRule, "Equals", "algorithm", "P-256", OK},
		{"sub-ca-ecdsa-p384", ellipticCurveRule, "NotEquals", "algorithm", "P-384", NOK},
		{"client-ecdsa-p521", ellipticCurveRule, "Unknown", "algorithm", "P-521", NA},
		{"tls-rsa2048", ellipticCurveRule, "Equals", "algorithm", "P-256", NOK},
		{"legacy-rsa1024-sha1", keyLengthRule, "Equals", "length", 1024.0, OK},
		{"tls-rsa2048", keyLengthRule, "NotEquals", "length", 2048.0, NOK},
		{"root-ca-rsa4096", keyLengthRule, "Greater", "length", 2048.0, OK},
		{"legacy-rsa1024-sha1", keyLengthRule, "Greater", "length", "2048", NOK},
		{"client-ecdsa-p521", keyLengthRule, "Lesser", "length", 521, OK},
		{"tls-rsa2048", keyLengthRule, "Unknown", "length", 2048.0, NA},
	}
	for _, test := range tests {
		ruleName := rules.GetRuleFromUuid(test.rule).Name
		name := strings.Join([]string{test.certificate, ruleName, test.condition}, "/")
		t.Run(name, func(t *testing.T) {
			response, err := tService.ComplianceCheck("x509", Request{
				Certificate: readCertificate(t, test.certificate),
				Rules: []RequestRules{{UUID: test.rule, Attributes: []attributes.RequestAttributes{
					{Name: "condition", Content: []attributes.BaseAttributeContent{{Data: test.condition}}},
					{Name: test.attribute, Content: []attributes.BaseAttributeContent{{Data: test.value}}},
				}}},
			})
			if err != nil {
				t.Fatal(err)
			}
			if response.Status != test.want {
				t.Errorf("got %s, want %s", response.Status, test.want)
			}
			want := []ResponseRules{{UUID: test.rule, Name: ruleName, Status: rules.RuleStatus(test.want)}}
			if !slices.Equal(response.Rules, want) {
				t.Errorf("got %v, want %v", response.Rules, want)
			}
		})
	}
}

func TestInvalidCertificateIsNotCompliant(t *testing.T) {
	response, err := tService.ComplianceCheck("x509", Request{
		Certificate: "bm90IGEgY2VydGlmaWNhdGU=",
		Rules:       []RequestRules{{UUID: zlintRules(t)[0].UUID}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.Status != NOK || len(response.Rules) != 0 {
		t.Errorf("got status %s with %d rules, want %s without rules", response.Status, len(response.Rules), NOK)
	}
}
