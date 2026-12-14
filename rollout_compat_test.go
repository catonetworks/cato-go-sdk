package cato_go_sdk

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	cato_models "github.com/catonetworks/cato-go-sdk/models"
)

func TestHardwareManagementUsesCLIOperation(t *testing.T) {
	const operationName = "hardwareManagement"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			OperationName string         `json:"operationName"`
			Query         string         `json:"query"`
			Variables     map[string]any `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if request.OperationName != operationName {
			t.Errorf("unexpected operation name: %q", request.OperationName)
		}
		if _, exists := request.Variables["socketInventoryDistributionInput"]; exists {
			t.Error("unused rollout input sent to server")
		}
		if request.Variables["accountId"] != "123" {
			t.Errorf("account scope lost: %v", request.Variables)
		}
		if strings.Contains(request.Query, "socketInventoryDistribution") {
			t.Errorf("unexpected distribution selection: %s", request.Query)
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

func TestRolloutDocumentsUseCLIOperationNames(t *testing.T) {
	documents := map[string]string{
		"mutation privateApplicationCreatePrivateApplication":         PrivateApplicationCreatePrivateApplicationDocument,
		"mutation privateApplicationUpdatePrivateApplication":         PrivateApplicationUpdatePrivateApplicationDocument,
		"mutation ztnaAppConnectorAddZtnaAppConnector":                ZtnaAppConnectorAddZtnaAppConnectorDocument,
		"mutation ztnaAppConnectorAssignSocketToZtnaAppConnector":     ZtnaAppConnectorAssignSocketToZtnaAppConnectorDocument,
		"mutation ztnaAppConnectorRemoveZtnaAppConnector":             ZtnaAppConnectorRemoveZtnaAppConnectorDocument,
		"mutation ztnaAppConnectorUnassignSocketFromZtnaAppConnector": ZtnaAppConnectorUnassignSocketFromZtnaAppConnectorDocument,
		"mutation ztnaAppConnectorUpdateZtnaAppConnector":             ZtnaAppConnectorUpdateZtnaAppConnectorDocument,
		"query catalogsCatalogApplicationList":                        CatalogsCatalogApplicationListDocument,
		"query copilot":                                               CopilotDocument,
		"query hardwareManagement":                                    HardwareManagementDocument,
		"query privateApplicationPrivateApplication":                  PrivateApplicationPrivateApplicationDocument,
		"query privateApplicationPrivateApplicationList":              PrivateApplicationPrivateApplicationListDocument,
		"query siteSiteGeneralDetails":                                SiteSiteGeneralDetailsDocument,
		"query ztnaAppConnectorZtnaAppConnector":                      ZtnaAppConnectorZtnaAppConnectorDocument,
		"query ztnaAppConnectorZtnaAppConnectorList":                  ZtnaAppConnectorZtnaAppConnectorListDocument,
	}
	for declaration, document := range documents {
		if !strings.HasPrefix(document, declaration+" (") {
			firstLine, _, _ := strings.Cut(document, "\n")
			t.Errorf("document begins with %q, want %q", firstLine, declaration)
		}
	}
	if strings.Contains(SiteSiteGeneralDetailsDocument, "siteBandwidthLimit") {
		t.Error("site query selects rollout field siteBandwidthLimit")
	}
}

func TestDefaultMutationUsesSafeSelectionWithoutRetry(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var request struct {
			OperationName string         `json:"operationName"`
			Query         string         `json:"query"`
			Variables     map[string]any `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if request.OperationName != "privateApplicationCreatePrivateApplication" || request.Variables["accountId"] != "123" {
			t.Error("mutation operation name or account scope changed")
		}
		if strings.Contains(request.Query, "probingType") {
			t.Error("mutation selects probing fields before rollout")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"errors":[{"message":"application already exists"}]}`))
	}))
	defer server.Close()
	client, err := New(server.URL, "test-token", "123", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.PrivateApplicationCreatePrivateApplication(context.Background(), "123", cato_models.CreatePrivateApplicationInput{Name: "test app"})
	if err == nil || !strings.Contains(err.Error(), "application already exists") {
		t.Fatalf("expected original API error, got %v", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("mutation sent %d times; want exactly one", calls.Load())
	}
}
