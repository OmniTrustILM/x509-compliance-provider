package compliance

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/pem"
	"github.com/OmniTrustILM/x509-compliance-provider/cmd/rules"
	"math/big"
	"slices"
	"testing"
	"time"
)

// notNFC is U+105D2 U+0307, which Unicode 16 and later compose to the single character U+105C9.
const notNFC = "\U000105D2\u0307"

func TestInternationalizedNameRules(t *testing.T) {
	const (
		notUnicodeRule      = "e_international_dns_name_not_unicode"
		notNFCRule          = "e_international_dns_name_not_nfc"
		explicitTextNFCRule = "w_ext_cert_policy_explicit_text_not_nfc"
	)
	tests := []struct {
		name, dnsName, explicitText string
		want                        map[string]rules.RuleStatus
	}{
		{"valid", "xn--bcher-kva.example", "b\u00fccher", map[string]rules.RuleStatus{
			notUnicodeRule: rules.OK, notNFCRule: rules.OK, explicitTextNFCRule: rules.OK}},
		{"Punycode label with only ASCII", "xn--example-.com", "text", map[string]rules.RuleStatus{
			notUnicodeRule: rules.NOK, notNFCRule: rules.NA, explicitTextNFCRule: rules.OK}},
		{"DNS name not in NFC", "xn--rsa5163k.test", "text", map[string]rules.RuleStatus{
			notUnicodeRule: rules.OK, notNFCRule: rules.NOK, explicitTextNFCRule: rules.OK}},
		{"explicit text not in NFC", "example.com", notNFC, map[string]rules.RuleStatus{
			notUnicodeRule: rules.OK, notNFCRule: rules.OK, explicitTextNFCRule: rules.NOK}},
	}
	catalog := zlintRules(t)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			certificate := createCertificate(t, test.dnsName, test.explicitText)
			got := map[string]rules.RuleStatus{}
			for name := range test.want {
				index := slices.IndexFunc(catalog, func(rule rules.Response) bool { return rule.Name == name })
				response, err := tService.ComplianceCheck("x509", Request{
					Certificate: certificate,
					Rules:       []RequestRules{{UUID: catalog[index].UUID}},
				})
				if err != nil {
					t.Fatal(err)
				}
				for _, rule := range response.Rules {
					got[rule.Name] = rule.Status
				}
			}
			compareStatuses(t, got, test.want)
		})
	}
}

func createCertificate(t *testing.T, dnsName, explicitText string) string {
	t.Helper()
	type userNotice struct {
		ExplicitText string `asn1:"utf8"`
	}
	type policyQualifier struct {
		ID        asn1.ObjectIdentifier
		Qualifier userNotice
	}
	type policyInformation struct {
		ID         asn1.ObjectIdentifier
		Qualifiers []policyQualifier
	}
	policies, err := asn1.Marshal([]policyInformation{{
		ID: asn1.ObjectIdentifier{2, 23, 140, 1, 2, 1},
		Qualifiers: []policyQualifier{{
			ID:        asn1.ObjectIdentifier{1, 3, 6, 1, 5, 5, 7, 2, 2},
			Qualifier: userNotice{ExplicitText: explicitText},
		}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber:    big.NewInt(1),
		NotBefore:       time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC),
		NotAfter:        time.Date(2024, time.March, 1, 0, 0, 0, 0, time.UTC),
		DNSNames:        []string{dnsName},
		ExtraExtensions: []pkix.Extension{{Id: asn1.ObjectIdentifier{2, 5, 29, 32}, Value: policies}},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, key.Public(), key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}
