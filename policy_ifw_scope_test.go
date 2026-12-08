package cato_go_sdk

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInternetFirewallIndexesRetainSectionOwnership(t *testing.T) {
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
		if !strings.Contains(request.Query, "subPolicyId") || request.Variables["accountId"] != "123" {
			t.Errorf("ownership or account scope missing: %+v", request)
		}
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(request.Query, "sections") {
			fmt.Fprint(w, `{"data":{"policy":{"internetFirewall":{"policy":{"sections":[{"section":{"id":"child-section","name":"Child","subPolicyId":"sub-1"}}]}}}}}`)
		} else {
			fmt.Fprint(w, `{"data":{"policy":{"internetFirewall":{"policy":{"rules":[{"rule":{"id":"child-rule","name":"Child rule","section":{"id":"child-section","name":"Child","subPolicyId":"sub-1"}}}]}}}}}`)
		}
	}))
	defer server.Close()
	client, err := New(server.URL, "test-token", "wrong-default", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	sections, err := client.PolicyInternetFirewallSectionsIndex(context.Background(), "123")
	if err != nil {
		t.Fatal(err)
	}
	owner := sections.Policy.InternetFirewall.Policy.Sections[0].Section.SubPolicyID
	if owner == nil || *owner != "sub-1" {
		t.Fatalf("section ownership lost: %v", owner)
	}
	rules, err := client.PolicyInternetFirewallRulesIndex(context.Background(), "123")
	if err != nil {
		t.Fatal(err)
	}
	owner = rules.Policy.InternetFirewall.Policy.Rules[0].Rule.Section.SubPolicyID
	if owner == nil || *owner != "sub-1" {
		t.Fatalf("rule section ownership lost: %v", owner)
	}
}
