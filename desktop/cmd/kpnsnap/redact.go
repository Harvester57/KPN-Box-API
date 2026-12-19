package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/netip"
	"regexp"
	"sort"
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

var (
	macRegex  = regexp.MustCompile(`(?i)\b(?:[0-9a-f]{2}:){5,}[0-9a-f]{2}\b`)
	ipv4Regex = regexp.MustCompile(`(?:[0-9]{1,3}\.){3}[0-9]{1,3}(?:/[0-9]{1,2})?`)
	ipv6Regex = regexp.MustCompile(`(?i)(?:[0-9a-f]{0,4}:){2,}(?:[0-9a-f]{0,4}|(?:[0-9]{1,3}\.){3}[0-9]{1,3})(?:/[0-9]{1,3})?`)

	cgnatPrefix   = netip.MustParsePrefix("100.64.0.0/10")
	broadcastIPv4 = netip.MustParseAddr("255.255.255.255")
)

var preservedExactNames = map[string]bool{
	"lan":           true,
	"brguest":       true,
	"guest":         true,
	"data":          true,
	"voip":          true,
	"iptv":          true,
	"lo":            true,
	"default":       true,
	"Edit Name":     true,
	"Edit Type":     true,
	"PowerGreen":    true,
	"PowerRed":      true,
	"WifiGreen":     true,
	"WifiRed":       true,
	"InternetGreen": true,
	"PhoneGreen":    true,
	"TvGreen":       true,
	"Root":          true,
}

var preservedNamePrefixes = []string{
	"eth",
	"ETH",
	"ppp_",
	"vap",
	"rad",
	"wl",
	"ath",
	"wifi",
	"bridge",
}

func isPreservedSystemName(s string) bool {
	if preservedExactNames[s] {
		return true
	}
	for _, p := range preservedNamePrefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

// anonymizer replaces MACs, public IPs, and identifying labels with consistent
// synthetic placeholders within one snapshot run.
type anonymizer struct {
	macs      map[string]string
	ipv4s     map[string]string
	ipv6s     map[string]string
	serials   map[string]string
	ssids     map[string]string
	names     map[string]string
	descs     map[string]string
	macSeq    int
	ipv4Seq   int
	ipv6Seq   int
	serialSeq int
	ssidSeq   int
	nameSeq   int
	descSeq   int
}

func newAnonymizer() *anonymizer {
	return &anonymizer{
		macs:    make(map[string]string),
		ipv4s:   make(map[string]string),
		ipv6s:   make(map[string]string),
		serials: make(map[string]string),
		ssids:   make(map[string]string),
		names:   make(map[string]string),
		descs:   make(map[string]string),
	}
}

func (a *anonymizer) anonymizeJSON(raw json.RawMessage) (json.RawMessage, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("unexpected trailing JSON data")
	}
	v = a.anonymizeValue("", v)
	return json.Marshal(v)
}

func (a *anonymizer) anonymizeValue(key string, v any) any {
	switch t := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		out := make(map[string]any, len(t))
		for _, k := range keys {
			newK := a.anonymizeString(k)
			out[newK] = a.anonymizeValue(k, t[k])
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, child := range t {
			out[i] = a.anonymizeValue(key, child)
		}
		return out
	case string:
		if t == "" || t == redacted {
			return t
		}
		switch key {
		case "SerialNumber":
			return a.anonIdent(a.serials, &a.serialSeq, "serial", t)
		case "SSID":
			return a.anonIdent(a.ssids, &a.ssidSeq, "ssid", t)
		case "FriendlyName", "HostName":
			return a.anonIdent(a.names, &a.nameSeq, "name", t)
		case "Description":
			return a.anonIdent(a.descs, &a.descSeq, "desc", t)
		case "Name":
			if !isPreservedSystemName(t) {
				return a.anonIdent(a.names, &a.nameSeq, "name", t)
			}
		}
		return a.anonymizeString(t)
	default:
		return v
	}
}

func (a *anonymizer) anonymizeString(s string) string {
	s = replaceRegex(s, ipv6Regex, a.replaceIPv6)
	s = replaceRegex(s, ipv4Regex, a.replaceIPv4)
	s = replaceRegex(s, macRegex, a.replaceMAC)
	return s
}

func (a *anonymizer) anonIdent(m map[string]string, seq *int, prefix, val string) string {
	if v, ok := m[val]; ok {
		return v
	}
	*seq++
	v := fmt.Sprintf("%s-%d", prefix, *seq)
	m[val] = v
	return v
}

func (a *anonymizer) anonMAC(mac string) string {
	norm := strings.ToUpper(mac)
	if v, ok := a.macs[norm]; ok {
		return v
	}
	a.macSeq++
	v := fmt.Sprintf("02:00:00:00:%02X:%02X", a.macSeq/256, a.macSeq%256)
	a.macs[norm] = v
	return v
}

func (a *anonymizer) anonIPv4(addr netip.Addr) string {
	key := addr.String()
	if v, ok := a.ipv4s[key]; ok {
		return v
	}
	a.ipv4Seq++
	n := a.ipv4Seq
	var v string
	switch {
	case n <= 254:
		v = fmt.Sprintf("203.0.113.%d", n)
	case n <= 508:
		v = fmt.Sprintf("198.51.100.%d", n-254)
	case n <= 762:
		v = fmt.Sprintf("192.0.2.%d", n-508)
	default:
		k := n - 763
		v = fmt.Sprintf("198.18.%d.%d", (k/254)%256, (k%254)+1)
	}
	a.ipv4s[key] = v
	return v
}

func (a *anonymizer) anonIPv6(addr netip.Addr) string {
	key := addr.String()
	if v, ok := a.ipv6s[key]; ok {
		return v
	}
	a.ipv6Seq++
	n := a.ipv6Seq
	var v string
	if n <= 0xffff {
		v = fmt.Sprintf("2001:db8::%x", n)
	} else {
		v = fmt.Sprintf("2001:db8:%x::%x", n>>16, n&0xffff)
	}
	a.ipv6s[key] = v
	return v
}

func (a *anonymizer) replaceIPv6(s string, start, end int) (string, bool) {
	cand := s[start:end]
	prefix := ""
	effStart := start
	if strings.HasPrefix(cand, ":") && !strings.HasPrefix(cand, "::") {
		prefix = ":"
		cand = cand[1:]
		effStart++
	}
	if prefix == "" && effStart > 0 && (isAlphaNum(s[effStart-1]) || s[effStart-1] == '.') {
		return "", false
	}
	if end < len(s) && (isAlphaNum(s[end]) || s[end] == '.' || s[end] == ':') {
		return "", false
	}
	if slash := strings.IndexByte(cand, '/'); slash >= 0 {
		pfx, err := netip.ParsePrefix(cand)
		if err != nil || !isGlobalIPv6(pfx.Addr()) {
			return "", false
		}
		return fmt.Sprintf("%s%s/%d", prefix, a.anonIPv6(pfx.Addr()), pfx.Bits()), true
	}
	addr, err := netip.ParseAddr(cand)
	if err != nil || !isGlobalIPv6(addr) {
		return "", false
	}
	return prefix + a.anonIPv6(addr), true
}

func (a *anonymizer) replaceIPv4(s string, start, end int) (string, bool) {
	if start > 0 && (isAlphaNum(s[start-1]) || s[start-1] == '.') {
		return "", false
	}
	if end < len(s) && (isAlphaNum(s[end]) || s[end] == '.') {
		return "", false
	}
	cand := s[start:end]
	if strings.ContainsRune(cand, '/') {
		pfx, err := netip.ParsePrefix(cand)
		if err != nil || !isPublicIPv4(pfx.Addr()) {
			return "", false
		}
		return fmt.Sprintf("%s/%d", a.anonIPv4(pfx.Addr()), pfx.Bits()), true
	}
	addr, err := netip.ParseAddr(cand)
	if err != nil || !isPublicIPv4(addr) {
		return "", false
	}
	return a.anonIPv4(addr), true
}

func (a *anonymizer) replaceMAC(s string, start, end int) (string, bool) {
	if isInsideIPv6Token(s, start, end) {
		return "", false
	}
	parts := strings.Split(s[start:end], ":")
	switch len(parts) {
	case 6:
		return a.anonMAC(s[start:end]), true
	case 7:
		if strings.EqualFold(parts[0], "01") {
			return "01:" + a.anonMAC(strings.Join(parts[1:], ":")), true
		}
	}
	return "", false
}

func isPublicIPv4(addr netip.Addr) bool {
	if !addr.Is4() {
		return false
	}
	if addr.IsPrivate() || addr.IsLoopback() || addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() || addr.IsMulticast() || addr.IsUnspecified() ||
		addr == broadcastIPv4 || cgnatPrefix.Contains(addr) {
		return false
	}
	return true
}

func isGlobalIPv6(addr netip.Addr) bool {
	if !addr.Is6() || addr.Is4In6() {
		return false
	}
	if addr.IsPrivate() || addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() ||
		addr.IsLoopback() || addr.IsMulticast() || addr.IsUnspecified() {
		return false
	}
	return true
}

func isInsideIPv6Token(s string, start, end int) bool {
	l := start
	for l > 0 && (isHex(s[l-1]) || s[l-1] == ':') {
		l--
	}
	r := end
	for r < len(s) && (isHex(s[r]) || s[r] == ':' || s[r] == '.') {
		r++
	}
	if l == start && r == end {
		return false
	}
	addr, err := netip.ParseAddr(s[l:r])
	return err == nil && addr.Is6()
}

func replaceRegex(s string, re *regexp.Regexp, fn func(s string, start, end int) (string, bool)) string {
	matches := re.FindAllStringIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	changed := false
	for _, m := range matches {
		repl, ok := fn(s, m[0], m[1])
		if !ok {
			continue
		}
		if !changed {
			b.Grow(len(s))
			changed = true
		}
		b.WriteString(s[last:m[0]])
		b.WriteString(repl)
		last = m[1]
	}
	if !changed {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

func isAlphaNum(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isHex(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}
