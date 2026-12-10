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
		if request.Variables["accountId"] != "123" {
			t.Errorf("account scope lost: %v", request.Variables)
		}
		filtered := strings.Contains(request.Query, "hardwareManagementFiltered")
		if strings.Contains(request.Query, "socketInventoryDistribution") == filtered {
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
