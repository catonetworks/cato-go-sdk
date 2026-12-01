package cato_go_sdk

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	cato_models "github.com/catonetworks/cato-go-sdk/models"
)

func TestSocketWebUIPasswordUpdateRequiresConfirmation(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		_, _ = io.WriteString(w, `{"data":{"networkConfig":{"socketWebUi":{"updatePassword":null}}}}`)
	}))
	t.Cleanup(server.Close)
	client, err := New(server.URL, "", "test-account", server.Client(), nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.SocketWebUIUpdatePassword(t.Context(), "test-account", cato_models.NetworkConfigSocketWebUIUpdatePasswordInput{
		Socket: &cato_models.SocketRefInput{By: cato_models.ObjectRefByID, Input: "test-socket"},
	})
	if !errors.Is(err, ErrSocketPasswordUpdateUnconfirmed) {
		t.Fatal("an absent update payload must leave rotation unconfirmed")
	}
	if requests.Load() != 1 {
		t.Fatalf("got %d rotation requests, want one", requests.Load())
	}
}
