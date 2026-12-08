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

func TestHardwareInventoryAndShippingEstimateHaveSeparateInputs(t *testing.T) {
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
		if strings.Contains(request.Query, "query hardwareEstimateShippingCost") {
			if request.Variables["input"] == nil || !strings.Contains(request.Query, "estimateShippingCost(input:") {
				t.Errorf("shipping estimate input missing: %+v", request)
			}
		} else if strings.Contains(request.Query, "estimateShippingCost") || len(request.Variables) != 2 {
			t.Errorf("inventory unexpectedly requires shipping estimate input: %+v", request)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"hardware":{}}}`))
	}))
	defer server.Close()
	client, err := New(server.URL, "test-token", "wrong-default", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	// This invocation is also a compile-time check of the released signature.
	if _, err := client.Hardware(context.Background(), "123", nil); err != nil {
		t.Fatal(err)
	}
	input := cato_models.HardwareEstimateShippingCostInput{Shipments: []*cato_models.HardwareShipmentInput{}}
	if _, err := client.HardwareEstimateShippingCost(context.Background(), "123", input); err != nil {
		t.Fatal(err)
	}
}
