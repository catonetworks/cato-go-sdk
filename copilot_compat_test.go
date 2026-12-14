package cato_go_sdk

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	cato_models "github.com/catonetworks/cato-go-sdk/models"
)

func TestCopilotRetainsAccountAgentScopeAPI(t *testing.T) {
	t.Parallel()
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
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(request.Query, "mutation copilotUpdateAccountAgentScope") {
			input, ok := request.Variables["copilotUpdateAccountAgentScopeInput"].(map[string]any)
			if !ok || input["enabled"] != true {
				t.Errorf("legacy mutation input changed: %v", request.Variables)
			}
			_, _ = w.Write([]byte(`{"errors":[{"message":"retired operation"}]}`))
			return
		}
		if strings.Contains(request.Query, "getAccountAgentScope") {
			t.Error("default Copilot query selects the retired field")
		}
		_, _ = w.Write([]byte(`{"data":{"copilot":{"aiAgentMode":{"enabled":true}}}}`))
	}))
	defer server.Close()
	client, err := New(server.URL, "test-token", "wrong-default", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.Copilot(context.Background(), "123")
	if err != nil {
		t.Fatal(err)
	}
	if !response.GetCopilot().GetAiAgentMode().GetEnabled() {
		t.Fatal("AI agent mode response lost")
	}
	// The released response type/getter remains available even though it is no longer requested.
	if response.GetCopilot().GetGetAccountAgentScope() != nil {
		t.Fatal("omitted account agent scope should be nil")
	}
	input := cato_models.CopilotUpdateAccountAgentScopeInput{Enabled: true}
	_, err = client.CopilotUpdateAccountAgentScope(context.Background(), "123", input)
	if err == nil || !strings.Contains(err.Error(), "retired operation") {
		t.Fatalf("expected the original API error, got %v", err)
	}
}
