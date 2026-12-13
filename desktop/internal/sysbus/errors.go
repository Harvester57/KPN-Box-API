// Package sysbus implements the SoftAtHome mod_sah_ws (sah-ws-4) JSON-RPC
// transport used by the KPN Box 12: unauthenticated calls, short-lived
// authenticated sessions with guaranteed X-Sah-Logout release, envelope
// normalization and PCB error mapping. It has no knowledge of the domain
// objects it carries; see package kpnbox for typed access.
package sysbus

import (
	"errors"
	"fmt"
)

// PCB / mod_sah_ws error codes (docs/01-architecture-and-transport.md, section 5).
const (
	CodePermissionDenied = 13
	CodeInvalidValue     = 196609
	CodeInvalidType      = 196610
	CodeNotFound         = 196618
	CodeExecutionFailed  = 196630
)

// Sentinel errors. Match them with errors.Is; *RPCError and *HTTPError values
// report the matching sentinel through their Is methods.
var (
	// ErrAuth means the box rejected the credentials (HTTP 401 on createContext).
	ErrAuth = errors.New("sysbus: credentials rejected")
	// ErrAuthRequired means no usable credentials are available, either because
	// none are stored or because a previous attempt was rejected and the caller
	// has not supplied new ones yet.
	ErrAuthRequired = errors.New("sysbus: credentials required")
	// ErrPermission is PCB error 13. On an authenticated call it usually means
	// the session context expired or was invalidated.
	ErrPermission = errors.New("sysbus: permission denied")
	// ErrNotFound is PCB error 196618 (unknown object, parameter or method).
	ErrNotFound = errors.New("sysbus: object or parameter not found")
	// ErrInvalidValue is PCB error 196609 or 196610 (validator or type failure).
	ErrInvalidValue = errors.New("sysbus: invalid parameter value")
	// ErrExecFailed is PCB error 196630 (daemon-side failure).
	ErrExecFailed = errors.New("sysbus: function execution failed")
	// ErrConnection means the box could not be reached.
	ErrConnection = errors.New("sysbus: cannot reach the box")
	// ErrTimeout means a request did not complete in time.
	ErrTimeout = errors.New("sysbus: request timed out")
	// ErrParse means the box answered with a body that is not a known envelope.
	ErrParse = errors.New("sysbus: malformed response")
	// ErrClosed means the session manager has been shut down.
	ErrClosed = errors.New("sysbus: session manager closed")
)

// RPCError is a PCB error returned inside a JSON-RPC envelope.
type RPCError struct {
	Service     string
	Method      string
	Code        int
	Description string
	Info        string
}

func (e *RPCError) Error() string {
	msg := fmt.Sprintf("sysbus: %s:%s: error %d", e.Service, e.Method, e.Code)
	if e.Description != "" {
		msg += " (" + e.Description + ")"
	}
	if e.Info != "" {
		msg += ": " + e.Info
	}
	return msg
}

// Is maps PCB error codes onto the package sentinels.
func (e *RPCError) Is(target error) bool {
	switch target {
	case ErrPermission:
		return e.Code == CodePermissionDenied
	case ErrNotFound:
		return e.Code == CodeNotFound
	case ErrInvalidValue:
		return e.Code == CodeInvalidValue || e.Code == CodeInvalidType
	case ErrExecFailed:
		return e.Code == CodeExecutionFailed
	}
	return false
}

// HTTPError is a non-200 HTTP answer that carries no usable JSON-RPC envelope.
type HTTPError struct {
	Service    string
	Method     string
	StatusCode int
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("sysbus: %s:%s: unexpected HTTP %d", e.Service, e.Method, e.StatusCode)
}

// Is reports HTTP 401 as ErrAuth.
func (e *HTTPError) Is(target error) bool {
	return target == ErrAuth && e.StatusCode == 401
}
