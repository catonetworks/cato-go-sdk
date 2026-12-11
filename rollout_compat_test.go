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

func TestHardwareManagementRetainsReleasedSignature(t *testing.T) {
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
	// An untyped nil used to bind to the removed input and became a nil interceptor.
	if _, err := client.HardwareManagement(context.Background(), nil, "123", nil); err != nil {
		t.Fatal(err)
	}
	input := &cato_models.SocketInventoryDistributionInput{}
	if _, err := client.HardwareManagement(context.Background(), nil, "123", input); err != nil {
		t.Fatal(err)
	}
	if _, err := client.HardwareManagementFiltered(context.Background(), nil, "123"); err != nil {
		t.Fatal(err)
	}
}

func TestReleasedRolloutResponseFieldsRemainAvailable(t *testing.T) {
	// These selections were already exposed by v1.3.2 and must compile after generation.
	site := SiteGeneralDetails_Site_SiteGeneralDetails{}
	_ = site.SiteBandwidthLimit
	_ = site.GetSiteBandwidthLimit()
	connector := ZtnaAppConnectorZtnaAppConnector_ZtnaAppConnector_ZtnaAppConnector{}
	_ = connector.LanInterface
	_ = connector.GetLanInterface()
	probing := PrivateApplicationPrivateApplication_PrivateApplication_PrivateApplication_PrivateAppProbing{}
	_ = probing.Port
	_ = probing.GetProbingType()
	application := CatalogsCatalogApplicationList_Catalogs_CatalogApplicationList_Application{}
	_ = application.Asn
	_ = application.GetStaticIPRange()
	inventory := HardwareManagement_HardwareManagement{}
	_ = inventory.GetSocketInventoryDistribution()
	if strings.Contains(SiteGeneralDetailsFilteredDocument, "siteBandwidthLimit") {
		t.Fatal("filtered site query still selects rollout field")
	}
	if strings.Contains(CopilotFilteredDocument, "getAccountAgentScope") {
		t.Fatal("filtered Copilot query still selects retired field")
	}
}

// Default methods and Filtered methods must use the same safe selection set.
// This also catches a future regeneration accidentally restoring legacy requests.
func TestDefaultDocumentsUseRolloutSafeSelections(t *testing.T) {
	pairs := [][2]string{
		{PrivateApplicationCreatePrivateApplicationDocument, PrivateApplicationCreatePrivateApplicationFilteredDocument},
		{PrivateApplicationUpdatePrivateApplicationDocument, PrivateApplicationUpdatePrivateApplicationFilteredDocument},
		{ZtnaAppConnectorAddZtnaAppConnectorDocument, ZtnaAppConnectorAddZtnaAppConnectorFilteredDocument},
		{ZtnaAppConnectorAssignSocketToZtnaAppConnectorDocument, ZtnaAppConnectorAssignSocketToZtnaAppConnectorFilteredDocument},
		{ZtnaAppConnectorRemoveZtnaAppConnectorDocument, ZtnaAppConnectorRemoveZtnaAppConnectorFilteredDocument},
		{ZtnaAppConnectorUnassignSocketFromZtnaAppConnectorDocument, ZtnaAppConnectorUnassignSocketFromZtnaAppConnectorFilteredDocument},
		{ZtnaAppConnectorUpdateZtnaAppConnectorDocument, ZtnaAppConnectorUpdateZtnaAppConnectorFilteredDocument},
		{CatalogsCatalogApplicationListDocument, CatalogsCatalogApplicationListFilteredDocument},
		{CopilotDocument, CopilotFilteredDocument},
		{HardwareManagementDocument, HardwareManagementFilteredDocument},
		{PrivateApplicationPrivateApplicationDocument, PrivateApplicationPrivateApplicationFilteredDocument},
		{PrivateApplicationPrivateApplicationListDocument, PrivateApplicationPrivateApplicationListFilteredDocument},
		{SiteGeneralDetailsDocument, SiteGeneralDetailsFilteredDocument},
		{ZtnaAppConnectorZtnaAppConnectorDocument, ZtnaAppConnectorZtnaAppConnectorFilteredDocument},
		{ZtnaAppConnectorZtnaAppConnectorListDocument, ZtnaAppConnectorZtnaAppConnectorListFilteredDocument},
	}
	for _, pair := range pairs {
		safe := strings.Replace(pair[1], "Filtered (", " (", 1)
		if pair[0] != safe {
			t.Errorf("default document does not use filtered selection: %s", strings.Split(pair[0], "\n")[0])
		}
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
