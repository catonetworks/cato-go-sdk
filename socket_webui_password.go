package cato_go_sdk

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/gqlgo/gqlgenc/graphqljson"
	"github.com/hashicorp/go-retryablehttp"
)

var (
	ErrSocketPasswordUpdateUnconfirmed = errors.New("the Cato API did not confirm the password update")
	ErrSocketPasswordUpdateEndpoint    = errors.New("password updates require a valid HTTPS API endpoint")
	// ErrSocketPasswordUpdateTransport means rotation stopped before sending a request.
	ErrSocketPasswordUpdateTransport = errors.New("password updates require a standard HTTP transport")
	// ErrSocketPasswordStatusPersistenceFailed means the Socket confirmed the new password, but the API could not save its status.
	ErrSocketPasswordStatusPersistenceFailed = errors.New("the Socket password changed, but the Cato API could not save its status. Do not retry the password change")
)

const socketPasswordStatusPersistenceFailedCode = "SOCKET_PASSWORD_STATUS_PERSISTENCE_FAILED"

// SocketPasswordUpdateError carries a recognized error code or HTTP status.
// Server-provided messages and request or response bodies are omitted.
type SocketPasswordUpdateError struct {
	Code       string
	StatusCode int
}

func (e *SocketPasswordUpdateError) Error() string {
	if e.Code == socketPasswordStatusPersistenceFailedCode {
		return ErrSocketPasswordStatusPersistenceFailed.Error()
	}
	return "the Cato API rejected the Socket password update"
}

func (e *SocketPasswordUpdateError) Is(target error) bool {
	return target == ErrSocketPasswordStatusPersistenceFailed && e.Code == socketPasswordStatusPersistenceFailedCode
}

func newSocketPasswordClient(configured *http.Client) (*http.Client, error) {
	var client http.Client
	if configured != nil {
		client = *configured
	}
	if wrapper, ok := client.Transport.(*retryablehttp.RoundTripper); ok {
		if wrapper == nil || wrapper.Client == nil || wrapper.Client.HTTPClient == nil {
			return nil, ErrSocketPasswordUpdateTransport
		}
		underlying := wrapper.Client.HTTPClient
		client.Transport = underlying.Transport
		if client.Jar == nil {
			client.Jar = underlying.Jar
		}
		if underlying.Timeout > 0 && (client.Timeout <= 0 || underlying.Timeout < client.Timeout) {
			client.Timeout = underlying.Timeout
		}
	}
	if client.Transport == nil {
		client.Transport = http.DefaultTransport
	}
	transport, ok := client.Transport.(*http.Transport)
	if !ok || transport == nil {
		return nil, ErrSocketPasswordUpdateTransport
	}
	// Clone preserves proxy and TLS configuration and excludes registered protocol handlers.
	direct := transport.Clone()
	direct.TLSNextProto = nil
	client.Transport = direct
	if client.Timeout <= 0 {
		client.Timeout = 60 * time.Second
	}
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return &client, nil
}

func executeSocketPasswordUpdate(configured *http.Client, req *http.Request, result any) error {
	if req.URL.Scheme != "https" || req.URL.Hostname() == "" || req.URL.User != nil {
		return ErrSocketPasswordUpdateEndpoint
	}
	client, err := newSocketPasswordClient(configured)
	if err != nil {
		return err
	}
	defer client.CloseIdleConnections()
	// Rotation is non-idempotent and its input contains two passwords.
	// Skip the generic retries, trace capture, and body logging for this operation.
	req.GetBody = nil
	response, err := client.Do(req) // #nosec G704 -- The caller configures the API endpoint. Redirects are disabled.
	if err != nil {
		return ErrSocketPasswordUpdateUnconfirmed
	}
	defer func() { _ = response.Body.Close() }()

	switch response.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return &SocketPasswordUpdateError{StatusCode: response.StatusCode}
	case http.StatusOK:
		return decodeSocketPasswordUpdate(response.Body, result)
	default:
		return ErrSocketPasswordUpdateUnconfirmed
	}
}

func decodeSocketPasswordUpdate(responseBody io.Reader, result any) error {
	const maxResponseBytes = 1 << 20
	body, err := io.ReadAll(io.LimitReader(responseBody, maxResponseBytes+1))
	if err != nil || len(body) > maxResponseBytes {
		return ErrSocketPasswordUpdateUnconfirmed
	}
	var envelope struct {
		Data   json.RawMessage
		Errors []struct {
			Extensions struct{ Code string }
		}
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return ErrSocketPasswordUpdateUnconfirmed
	}
	if len(envelope.Errors) != 0 {
		switch code := envelope.Errors[0].Extensions.Code; code {
		case "WRONG_CURRENT_PASSWORD", "PASSWORD_POLICY_REJECTED", "INVALID_INPUT", "INVALID_SOCKET_REFERENCE",
			"SOCKET_NOT_FOUND", "SOCKET_NOT_REGISTERED", "PASSWORD_MANAGEMENT_DISABLED", socketPasswordStatusPersistenceFailedCode:
			return &SocketPasswordUpdateError{Code: code}
		default:
			return ErrSocketPasswordUpdateUnconfirmed
		}
	}
	if err := graphqljson.UnmarshalData(envelope.Data, result); err != nil {
		return ErrSocketPasswordUpdateUnconfirmed
	}
	if rotation, ok := result.(*SocketWebUIUpdatePassword); ok {
		state := rotation.GetNetworkConfig().GetSocketWebUI().GetUpdatePassword().GetPasswordStatus().GetPasswordStatus()
		if state == nil || *state == "" {
			return ErrSocketPasswordUpdateUnconfirmed
		}
	}
	return nil
}
