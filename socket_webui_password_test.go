package cato_go_sdk

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	cato_models "github.com/catonetworks/cato-go-sdk/models"
	"github.com/hashicorp/go-retryablehttp"
)

func TestDecodeSocketWebUIPasswordUpdatePreservesStatusPersistenceFailure(t *testing.T) {
	body := strings.NewReader(`{"errors":[{"message":"untrusted server detail","extensions":{"code":"SOCKET_PASSWORD_STATUS_PERSISTENCE_FAILED"}}]}`)
	err := decodeSocketPasswordUpdate(body, &SocketWebUIUpdatePassword{})
	var updateErr *SocketPasswordUpdateError
	if !errors.As(err, &updateErr) || updateErr.Code != "SOCKET_PASSWORD_STATUS_PERSISTENCE_FAILED" {
		t.Fatalf("got %v, want the typed status persistence error", err)
	}
	if !errors.Is(err, ErrSocketPasswordStatusPersistenceFailed) || errors.Is(err, ErrSocketPasswordUpdateUnconfirmed) {
		t.Fatal("the error must distinguish a confirmed change from an unconfirmed outcome")
	}
	if strings.Contains(err.Error(), "untrusted server detail") {
		t.Fatal("the error must omit server-supplied details")
	}
}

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

func TestSocketWebUIPasswordUpdateBypassesRetryClient(t *testing.T) {
	for _, status := range []int{http.StatusBadGateway, http.StatusFound} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var attempts, redirects atomic.Int32
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/redirect" {
					redirects.Add(1)
					w.WriteHeader(http.StatusBadGateway)
					return
				}
				attempts.Add(1)
				w.Header().Set("Location", "/redirect")
				w.WriteHeader(status)
			}))
			t.Cleanup(server.Close)

			retrying := retryablehttp.NewClient()
			retrying.HTTPClient = server.Client()
			retrying.Logger = nil
			retrying.RetryMax = 1
			retrying.RetryWaitMin = time.Millisecond
			retrying.RetryWaitMax = time.Millisecond
			client, err := New(server.URL, "", "test-account", retrying.StandardClient(), nil)
			if err != nil {
				t.Fatal(err)
			}
			_, err = client.SocketWebUIUpdatePassword(t.Context(), "test-account", cato_models.NetworkConfigSocketWebUIUpdatePasswordInput{
				Socket: &cato_models.SocketRefInput{By: cato_models.ObjectRefByID, Input: "test-socket"},
			})
			if !errors.Is(err, ErrSocketPasswordUpdateUnconfirmed) {
				t.Fatalf("got %v, want an unconfirmed rotation", err)
			}
			if attempts.Load() != 1 || redirects.Load() != 0 {
				t.Fatalf("got %d rotation and %d redirect requests, want one rotation request", attempts.Load(), redirects.Load())
			}
			if status == http.StatusBadGateway {
				attempts.Store(0)
				var result map[string]any
				err := client.Client.Post(t.Context(), "probe", "query probe { __typename }", &result, nil)
				if err == nil || attempts.Load() != 2 {
					t.Fatalf("got %d attempts and error %v for ordinary query, want two attempts and an error", attempts.Load(), err)
				}
			}
		})
	}
}

func TestSocketWebUIPasswordUpdateRejectsCustomTransport(t *testing.T) {
	client, err := New("https://example.invalid", "", "test-account", &http.Client{
		Transport: &struct{ http.RoundTripper }{},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.SocketWebUIUpdatePassword(t.Context(), "test-account", cato_models.NetworkConfigSocketWebUIUpdatePasswordInput{})
	if !errors.Is(err, ErrSocketPasswordUpdateTransport) {
		t.Fatalf("got %v, want the unsupported transport error", err)
	}
}
