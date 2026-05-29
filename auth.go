package tmsx

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// authTransport is the http.RoundTripper that injects TMSX dual-channel auth on
// every outgoing request:
//
//	HTTP headers:  X-Agent-Code, X-Username
//	JSON body:     RequestHeader { AgentCode, UserName, Password, RequestTime, TransactionID }
//
// Callers never construct a RequestHeader manually.
type authTransport struct {
	agentCode string
	username  string
	password  string
	base      http.RoundTripper // usually http.DefaultTransport
}

func (t *authTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// Clone to avoid mutating the caller's request.
	clone := req.Clone(req.Context())
	clone.Header.Set("X-Agent-Code", t.agentCode)
	clone.Header.Set("X-Username", t.username)

	contentType := clone.Header.Get("Content-Type")
	if strings.Contains(contentType, "application/json") && clone.Body != nil {
		bodyBytes, err := io.ReadAll(clone.Body)
		if err == nil && len(bodyBytes) > 0 {
			if newBody, ok := injectBodyEnvelope(bodyBytes, t.agentCode, t.username, t.password); ok {
				clone.Body = io.NopCloser(bytes.NewReader(newBody))
				clone.ContentLength = int64(len(newBody))
				clone.Header.Set("Content-Length", strconv.Itoa(len(newBody)))
			} else {
				clone.Body = io.NopCloser(bytes.NewReader(bodyBytes))
			}
		}
	}

	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(clone)
}

func injectBodyEnvelope(body []byte, agentCode, username, password string) ([]byte, bool) {
	var parsed map[string]any
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, false
	}
	if _, exists := parsed["RequestHeader"]; exists {
		return nil, false // caller supplied one
	}
	parsed["RequestHeader"] = map[string]any{
		"AgentCode":     agentCode,
		"UserName":      username,
		"Password":      password,
		"RequestTime":   isoNow(),
		"TransactionID": newTransactionID(),
	}
	out, err := json.Marshal(parsed)
	if err != nil {
		return nil, false
	}
	return out, true
}

func isoNow() string {
	now := time.Now().UTC()
	return now.Format("2006-01-02T15:04:05.000Z")
}

func newTransactionID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// Fall back to time-based ID — uniqueness only matters for correlation.
		return fmt.Sprintf("ts-%d", time.Now().UnixNano())
	}
	// RFC 4122 v4 format.
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%s-%s-%s-%s-%s",
		hex.EncodeToString(b[0:4]),
		hex.EncodeToString(b[4:6]),
		hex.EncodeToString(b[6:8]),
		hex.EncodeToString(b[8:10]),
		hex.EncodeToString(b[10:16]),
	)
}
