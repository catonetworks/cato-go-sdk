package gqlops

import (
	"bytes"
	"strings"
	"testing"
)

func TestFilterClientPreservesAPIAndDropsUnusedVariables(t *testing.T) {
	input := []byte("package example\n" +
		"const InventoryDocument = `query inventory($accountId: ID!, $rollout: Input) { inventory { id rollout } }`\n" +
		"const InventoryFilteredDocument = `query inventoryFiltered($accountId: ID!) { inventory { id } }`\n" +
		"type Inventory struct { ID string; Rollout string }\n" +
		"func (c *Client) Inventory(accountID string, rollout *Input) {\n" +
		" vars := map[string]any{\"accountId\": accountID, \"rollout\": rollout}\n" +
		" _ = vars\n}\n")
	got, err := filterClient(input)
	if err != nil {
		t.Fatal(err)
	}
	for _, retained := range []string{
		"query inventory($accountId: ID!) { inventory { id } }",
		"Inventory(accountID string, rollout *Input)",
		"Rollout string",
		`"accountId": accountID`,
	} {
		if !strings.Contains(string(got), retained) {
			t.Errorf("lost released API or request scope %q", retained)
		}
	}
	if strings.Contains(string(got), `"rollout": rollout`) {
		t.Fatal("unused rollout input remains in request variables")
	}
	again, err := filterClient(got)
	if err != nil || !bytes.Equal(again, got) {
		t.Fatalf("filtering is not idempotent: %v", err)
	}
}

func TestFilterClientRejectsMissingOriginal(t *testing.T) {
	_, err := filterClient([]byte("package example\nconst MissingFilteredDocument = `query missingFiltered { id }`\n"))
	if err == nil {
		t.Fatal("expected missing original document to fail generation")
	}
}
