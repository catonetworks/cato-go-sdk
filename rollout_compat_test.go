package cato_go_sdk

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHardwareManagementUsesCurrentInventoryQuery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if request.Variables["accountId"] != "123" {
			t.Errorf("account scope lost: %v", request.Variables)
		}
		if !strings.Contains(request.Query, "query hardwareManagement ") || strings.Contains(request.Query, "socketInventoryDistribution") {
			t.Errorf("unexpected inventory query: %s", request.Query)
		}
		if _, exists := request.Variables["socketInventoryDistributionInput"]; exists {
			t.Errorf("unexpected distribution input: %v", request.Variables)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"hardwareManagement":{}}}`))
	}))
	defer server.Close()
	client, err := New(server.URL, "test-token", "wrong-default", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.HardwareManagement(context.Background(), nil, "123"); err != nil {
		t.Fatal(err)
	}
}

func TestCanonicalQueriesOmitFilteredFields(t *testing.T) {
	if strings.Contains(SiteGeneralDetailsDocument, "siteBandwidthLimit") {
		t.Fatal("site query selects rollout field")
	}
	if strings.Contains(CopilotDocument, "getAccountAgentScope") {
		t.Fatal("Copilot query selects retired field")
	}
}
