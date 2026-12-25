package main

import (
	"context"
	"github.com/OmniTrustILM/x509-compliance-provider/cmd"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.uber.org/zap"
)

func TestReadConfiguration(t *testing.T) {
	var cfg Config
	readConfigFile(&cfg)
	if cfg.Server.Port != "8080" || cfg.Server.Protocol != "http" || cfg.Log.Level != "PANIC" {
		t.Errorf("unexpected configuration from the file: %+v", cfg)
	}

	t.Setenv("SERVER_PORT", "9090")
	t.Setenv("SERVER_PROTOCOL", "https")
	t.Setenv("LOG_LEVEL", "DEBUG")
	readEnvironmentVariables(&cfg)
	if cfg.Server.Port != "9090" || cfg.Server.Protocol != "https" || cfg.Log.Level != "DEBUG" {
		t.Errorf("environment variables do not override the file: %+v", cfg)
	}
}

func TestServicesAreWired(t *testing.T) {
	infoEndpoints, complianceEndpoints, rulesEndpoints, attributeEndpoints, healthEndpoint :=
		createEndPoints(createService(zap.NewNop().Sugar()))
	handler := cmd.NewHttpServer(CompositeRouter, context.Background(), infoEndpoints, complianceEndpoints,
		rulesEndpoints, attributeEndpoints, healthEndpoint)

	for path, want := range map[string]string{
		"/v1":                               "complianceProvider",
		"/v1/health":                        "ok",
		"/v1/complianceProvider/x509/rules": "cus_elliptic_curve",
	} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusOK {
			t.Errorf("GET %s: got status %d", path, recorder.Code)
		}
		if !strings.Contains(recorder.Body.String(), want) {
			t.Errorf("GET %s: the response does not contain %q", path, want)
		}
	}
}
