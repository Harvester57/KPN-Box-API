package sysbus

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// Result is a normalized JSON-RPC answer.
//
// mod_sah_ws answers in four shapes (docs/01, section 4):
//  1. {"status": <value>}                 direct value (get/set, Devices:get, Firewall:get*, ...)
//  2. {"status": true|0, "data": {...}}   status flag plus payload (NMC:getWANStatus, createContext)
//  3. {"status": null, "data": {...}}     out-arguments of void methods (Time:getStatus, ToD:listMST)
//  4. {"status": null, "errors": [...]}   error, also the top-level {"error": N, ...} form
//
// Shape 4 never produces a Result; it is returned as *RPCError.
type Result struct {
	Status json.RawMessage
	Data   json.RawMessage
}

// Payload returns the data member when the envelope carries one, otherwise
// the status member. This is the useful value for every shape.
func (r Result) Payload() json.RawMessage {
	if !isNull(r.Data) {
		return r.Data
	}
	return r.Status
}

// Decode unmarshals the payload into v.
func (r Result) Decode(v any) error {
	p := r.Payload()
	if isNull(p) {
		return fmt.Errorf("%w: empty payload", ErrParse)
	}
	if err := json.Unmarshal(p, v); err != nil {
		return fmt.Errorf("%w: %v", ErrParse, err)
	}
	return nil
}

// Bool reports a boolean status such as the answer of a set call.
// Missing or null status counts as false.
func (r Result) Bool() bool {
	var b bool
	if err := json.Unmarshal(r.Status, &b); err == nil {
		return b
	}
	return false
}

func isNull(raw json.RawMessage) bool {
	t := bytes.TrimSpace(raw)
	return len(t) == 0 || string(t) == "null"
}

type wireError struct {
	Error       int    `json:"error"`
	Description string `json:"description"`
	Info        string `json:"info"`
}

type wireEnvelope struct {
	Status json.RawMessage `json:"status"`
	Data   json.RawMessage `json:"data"`
	Errors []wireError     `json:"errors"`
	// sah-ws-1 wraps everything in {"result": ...}; harmless to accept.
	Result json.RawMessage `json:"result"`
	// Top-level error form, used for example when the Content-Type is rejected.
	Error       *int   `json:"error"`
	Description string `json:"description"`
	Info        string `json:"info"`
}

// ParseEnvelope normalizes a raw POST /ws answer body. It is exported for
// fixture-driven tests in other packages.
func ParseEnvelope(service, method string, body []byte) (Result, error) {
	return parseEnvelope(service, method, body)
}

// parseEnvelope normalizes a POST /ws body into a Result or a typed error.
func parseEnvelope(service, method string, body []byte) (Result, error) {
	var env wireEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		return Result{}, fmt.Errorf("%w: %s:%s: %v", ErrParse, service, method, err)
	}
	if !isNull(env.Result) {
		return parseEnvelope(service, method, env.Result)
	}
	if env.Error != nil {
		return Result{}, &RPCError{
			Service: service, Method: method,
			Code: *env.Error, Description: env.Description, Info: env.Info,
		}
	}
	if len(env.Errors) > 0 {
		e := env.Errors[0]
		return Result{}, &RPCError{
			Service: service, Method: method,
			Code: e.Error, Description: e.Description, Info: e.Info,
		}
	}
	return Result{Status: env.Status, Data: env.Data}, nil
}

// repairIntrospection fixes the streaming error fragment mod_sah_ws emits on
// GET /ws/<path> for partially readable objects: a body that starts with
// `,"errors":[...]` instead of a complete object.
func repairIntrospection(body []byte) []byte {
	s := strings.TrimSpace(string(body))
	if strings.HasPrefix(s, ",") {
		return []byte("{" + strings.TrimLeft(s, ",") + "}")
	}
	return []byte(s)
}
