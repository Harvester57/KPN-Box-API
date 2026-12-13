package main

import (
	"encoding/json"
	"regexp"
	"strings"
)

// secretKey matches object keys whose values must never leave the box:
// Wi-Fi passphrases and keys (KeyPassPhrase, PreSharedKey, SAEPassphrase,
// WEPKey, any *Key), RADIUS secrets, the WPS block and PIN codes, and
// anything named like a password, token or credential. The bare "Key"
// identifier of PCB instances, the DimPin LED and EpAssocFail counters do
// not match; the snapshot's leak check guards against a miss.
var secretKey = regexp.MustCompile(
	`(?i)(passphrase|password|passwd|psk|[a-z]key$|keypass|secret|pincode|selfpin|^pin$|wps|^sae|radius|token|credential|salt|hash)`)

// notSecret lists keys the pattern catches whose values are plain settings.
var notSecret = map[string]bool{"WPSMode": true, "WPSEnable": true}

const redacted = "<redacted>"

// redact replaces the value of every secret-looking key, at any depth, and
// returns the scrubbed document plus every non-empty string it removed, so
// the caller can prove none of them survives anywhere else in the output.
func redact(raw json.RawMessage) (json.RawMessage, []removedValue, error) {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, nil, err
	}
	var removed []removedValue
	v = walk(v, &removed)
	out, err := json.Marshal(v)
	return out, removed, err
}

// removedValue is a string taken out of the document and the key it sat
// under. Only the key is ever printed.
type removedValue struct {
	Key, Value string
}

func walk(v any, removed *[]removedValue) any {
	switch t := v.(type) {
	case map[string]any:
		for k, child := range t {
			if secretKey.MatchString(k) && !notSecret[k] {
				collect(k, child, removed)
				t[k] = redacted
				continue
			}
			t[k] = walk(child, removed)
		}
		return t
	case []any:
		for i, child := range t {
			t[i] = walk(child, removed)
		}
		return t
	}
	return v
}

func collect(key string, v any, removed *[]removedValue) {
	switch t := v.(type) {
	case string:
		if s := strings.TrimSpace(t); len(s) >= 4 { // shorter values would match by accident
			*removed = append(*removed, removedValue{key, s})
		}
	case map[string]any:
		for k, c := range t {
			collect(key+"."+k, c, removed)
		}
	case []any:
		for _, c := range t {
			collect(key, c, removed)
		}
	}
}
