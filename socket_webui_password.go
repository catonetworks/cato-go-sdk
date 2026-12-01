package cato_go_sdk

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/gqlgo/gqlgenc/graphqljson"
)

var (
	ErrSocketPasswordUpdateUnconfirmed = errors.New("the Cato API did not confirm the password update")
	ErrSocketPasswordUpdateEndpoint    = errors.New("password updates require a valid HTTPS API endpoint")
)

// SocketPasswordUpdateError carries a recognized error code or HTTP status.
// Server-provided messages and request or response bodies are omitted.
type SocketPasswordUpdateError struct {
	Code       string
	StatusCode int
}

func (e *SocketPasswordUpdateError) Error() string {
	return "the Cato API rejected the Socket password update"
}

func executeSocketPasswordUpdate(client *http.Client, req *http.Request, result any) error {
	if req.URL.Scheme != "https" || req.URL.Hostname() == "" || req.URL.User != nil {
		return ErrSocketPasswordUpdateEndpoint
	}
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
			"SOCKET_NOT_FOUND", "SOCKET_NOT_REGISTERED", "PASSWORD_MANAGEMENT_DISABLED":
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
