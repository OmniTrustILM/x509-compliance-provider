package cmd

import (
	"context"
	"encoding/json"
	"github.com/OmniTrustILM/x509-compliance-provider/cmd/attributes"
	"github.com/OmniTrustILM/x509-compliance-provider/cmd/compliance"
	"github.com/OmniTrustILM/x509-compliance-provider/cmd/health"
	"github.com/OmniTrustILM/x509-compliance-provider/cmd/info"
	"github.com/OmniTrustILM/x509-compliance-provider/cmd/rules"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

const (
	groupUuid     = "5235104e-ddb2-11ec-9d64-0242ac120002"
	keyLengthUuid = "7ed00480-e706-11ec-8fea-0242ac120002"
)

func newHandler() http.Handler {
	logger := zap.NewNop().Sugar()
	router := mux.NewRouter()
	return NewHttpServer(router, context.Background(),
		info.MakeEndpoints(info.NewService(logger), router),
		compliance.MakeEndpoints(compliance.NewService(logger)),
		rules.MakeEndpoints(rules.NewService(logger, "../rules.json", "../groups.json")),
		attributes.MakeEndpoints(),
		health.MakeEndpoints(health.NewService()))
}

func call(t *testing.T, method, path, body string, response any) {
	t.Helper()
	recorder := httptest.NewRecorder()
	newHandler().ServeHTTP(recorder, httptest.NewRequest(method, path, strings.NewReader(body)))
	if recorder.Code != http.StatusOK {
		t.Fatalf("%s %s: got status %d: %s", method, path, recorder.Code, recorder.Body)
	}
	if contentType := recorder.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "application/json") {
		t.Errorf("%s %s: got content type %q", method, path, contentType)
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), response); err != nil {
		t.Fatal(err)
	}
}

func TestInfoListsAllEndpoints(t *testing.T) {
	var response []info.Response
	call(t, http.MethodGet, "/v1", "", &response)
	want := []info.Response{{
		FunctionGroupCode: "complianceProvider",
		Kinds:             []string{"x509"},
		EndPoints: []info.EndPointsInfo{
			{Name: "listSupportedFunctions", Context: "/v1", Method: "GET"},
			{Name: "listAttributes", Context: "/v1/complianceProvider/{kind}/attributes", Method: "GET"},
			{Name: "validateAttributes", Context: "/v1/complianceProvider/{kind}/attributes", Method: "POST"},
			{Name: "getHealth", Context: "/v1/health", Method: "GET"},
			{Name: "checkCompliance", Context: "/v1/complianceProvider/{kind}/compliance", Method: "POST"},
			{Name: "listRules", Context: "/v1/complianceProvider/{kind}/rules", Method: "GET"},
			{Name: "listGroups", Context: "/v1/complianceProvider/{kind}/groups", Method: "GET"},
			{Name: "listGroupDetails", Context: "/v1/complianceProvider/{kind}/groups/{uuid}", Method: "GET"},
		},
	}}
	if !reflect.DeepEqual(response, want) {
		t.Errorf("got %+v, want %+v", response, want)
	}
}

func TestHealth(t *testing.T) {
	var response health.Health
	call(t, http.MethodGet, "/v1/health", "", &response)
	if response.Status != "ok" {
		t.Errorf("got status %q", response.Status)
	}
}

func TestAttributes(t *testing.T) {
	var listed []string
	call(t, http.MethodGet, "/v1/complianceProvider/x509/attributes", "", &listed)
	if len(listed) != 0 {
		t.Errorf("got %d attributes, want none", len(listed))
	}
	var validated any
	call(t, http.MethodPost, "/v1/complianceProvider/x509/attributes", "[]", &validated)
	if validated != nil {
		t.Errorf("got %v, want null", validated)
	}
}

func TestRulesAndGroups(t *testing.T) {
	tests := []struct {
		path string
		want int
	}{
		{"rules", 291},
		{"rules?certificateType=X.509", 291},
		{"rules?certificateType=SSH", 0},
		{"groups", 9},
		{"groups/" + groupUuid, 123},
	}
	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			var response []map[string]any
			call(t, http.MethodGet, "/v1/complianceProvider/x509/"+test.path, "", &response)
			if len(response) != test.want {
				t.Errorf("got %d entries, want %d", len(response), test.want)
			}
		})
	}
}

func TestCompliance(t *testing.T) {
	certificate, err := os.ReadFile("compliance/testdata/tls-rsa2048.pem")
	if err != nil {
		t.Fatal(err)
	}
	request, err := json.Marshal(compliance.Request{
		Certificate: string(certificate),
		Rules: []compliance.RequestRules{{UUID: keyLengthUuid, Attributes: []attributes.RequestAttributes{
			{Name: "condition", Content: []attributes.BaseAttributeContent{{Data: "Greater"}}},
			{Name: "length", Content: []attributes.BaseAttributeContent{{Data: 2048}}},
		}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var response compliance.Response
	call(t, http.MethodPost, "/v1/complianceProvider/x509/compliance", string(request), &response)
	want := compliance.Response{
		Status: compliance.OK,
		Rules:  []compliance.ResponseRules{{UUID: keyLengthUuid, Name: "cus_key_length", Status: rules.OK}},
	}
	if !reflect.DeepEqual(response, want) {
		t.Errorf("got %+v, want %+v", response, want)
	}
}

func TestComplianceRejectsMalformedRequest(t *testing.T) {
	recorder := httptest.NewRecorder()
	newHandler().ServeHTTP(recorder, httptest.NewRequest(http.MethodPost,
		"/v1/complianceProvider/x509/compliance", strings.NewReader("{")))
	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("got status %d", recorder.Code)
	}
}
