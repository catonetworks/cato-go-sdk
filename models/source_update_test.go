package cato_models

import (
	"encoding/json"
	"reflect"
	"testing"
)

// Every source update must preserve the difference between omission and clearing.
func TestSourceUpdateListSerialization(t *testing.T) {
	inputs := []any{
		AppTenantRestrictionSourceUpdateInput{},
		ApplicationControlSourceUpdateInput{},
		ClientConnectivitySourceUpdateInput{},
		DynamicIPAllocationSourceUpdateInput{},
		InternetFirewallSourceUpdateInput{},
		PrivateAccessPolicySourceUpdateInput{},
		SdpStaticIPAllocationSourceUpdateInput{},
		SiteWebProxySourceUpdateInput{},
		SocketBypassSourceUpdateInput{},
		SocketLanFirewallSourceUpdateInput{},
		SocketLanSourceUpdateInput{},
		SplitTunnelSourceUpdateInput{},
		TLSInspectSourceUpdateInput{},
		WanFirewallSourceUpdateInput{},
		WanNetworkRuleSourceUpdateInput{},
		ZtnaAlwaysOnSourceUpdateInput{},
	}
	for _, input := range inputs {
		typ := reflect.TypeOf(input)
		t.Run(typ.Name(), func(t *testing.T) {
			for i := 0; i < typ.NumField(); i++ {
				field := typ.Field(i)
				if field.Type.Kind() != reflect.Slice {
					continue
				}
				t.Run(field.Name, func(t *testing.T) {
					value := reflect.New(typ).Elem()
					omitted, err := json.Marshal(value.Interface())
					if err != nil || string(omitted) != "{}" {
						t.Fatalf("nil lists must be omitted: %s, %v", omitted, err)
					}
					value.Field(i).Set(reflect.MakeSlice(field.Type, 0, 0))
					cleared, err := json.Marshal(value.Interface())
					if err != nil {
						t.Fatal(err)
					}
					var fields map[string]json.RawMessage
					if err := json.Unmarshal(cleared, &fields); err != nil {
						t.Fatal(err)
					}
					if len(fields) != 1 {
						t.Fatalf("expected one explicit empty list: %s", cleared)
					}
					for _, data := range fields {
						if string(data) != "[]" {
							t.Fatalf("expected empty array: %s", cleared)
						}
					}
				})
			}
		})
	}
}
