package gqlops

import (
	"bytes"
	"strings"
	"testing"
)

func TestCurateHardwarePreservesInventoryArguments(t *testing.T) {
	input := []byte(`query hardware($accountId: ID!, $hardwareSearchInput: HardwareSearchInput, $hardwareEstimateShippingCostInput: HardwareEstimateShippingCostInput!) {
 hardware(accountId: $accountId) {
  hardware(input: $hardwareSearchInput) { items { id } }
  estimateShippingCost(input: $hardwareEstimateShippingCostInput) { cost }
  productsForShippingCalculator { productNames }
 }
}`)
	result, err := curateCLIContent("query.hardware.txt", input)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(result), "estimateShippingCost") || strings.Contains(string(result), "hardwareEstimateShippingCostInput") {
		t.Fatalf("inventory still requires shipping estimate input: %s", result)
	}
	for _, retained := range []string{"$accountId", "$hardwareSearchInput", "items", "productsForShippingCalculator"} {
		if !strings.Contains(string(result), retained) {
			t.Fatalf("lost inventory selection %q: %s", retained, result)
		}
	}
	again, err := curateCLIContent("query.hardware.txt", result)
	if err != nil || !bytes.Equal(again, result) {
		t.Fatalf("hardware curation is not idempotent: %v", err)
	}
}
