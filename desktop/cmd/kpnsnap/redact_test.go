package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRedact(t *testing.T) {
	in := `{"status":{"wlanvap":{"vap5g0priv":{"SSID":"Home","Security":{"ModeEnabled":"WPA2-WPA3-Personal",
		"KeyPassPhrase":"hunter2hunter2","PreSharedKey":"abcdef0123","SAEPassphrase":"hunter2hunter2",
		"RadiusSecret":"rs-secret","WEPKey":""},"WPS":{"SelfPIN":"12345670","Enable":true}}},
		"list":[{"PINCode":"9999","Key":"vap5g0priv"}],"DimPin":{"Brightness":255},"WPSMode":"Enrollee"}}`
	out, removed, err := redact(json.RawMessage(in))
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, secret := range []string{"hunter2", "abcdef0123", "rs-secret", "12345670", "9999"} {
		if strings.Contains(s, secret) {
			t.Errorf("%q survived: %s", secret, s)
		}
	}
	for _, keep := range []string{`"SSID":"Home"`, `"ModeEnabled":"WPA2-WPA3-Personal"`, `"Key":"vap5g0priv"`,
		`"DimPin":{"Brightness":255}`, `"WPSMode":"Enrollee"`} {
		if !strings.Contains(s, keep) {
			t.Errorf("%s was lost: %s", keep, s)
		}
	}
	if len(removed) < 4 || removed[0].Key == "" {
		t.Errorf("removed = %v", removed)
	}
}
