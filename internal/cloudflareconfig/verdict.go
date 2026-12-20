// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cloudflareconfig

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"

	"github.com/cloudflare/cloudflare-go/v7/zones"
)

type verdict string

const (
	satisfied        verdict = "satisfied"
	violation        verdict = "violation"
	indeterminate    verdict = "indeterminate"
	maxEnvelopeDepth         = 16
)

type settingEnvelope struct {
	Success bool            `json:"success"`
	Errors  jsontext.Value  `json:"errors"`
	Result  *zoneSSLSetting `json:"result"`
}

type zoneSSLSetting struct {
	ID    string  `json:"id"`
	Value *string `json:"value"`
}

func classifyZoneSSL(body []byte) (verdict, bool) {
	var envelope settingEnvelope
	if !boundedEnvelope(body) || json.Unmarshal(body, &envelope) != nil || !envelope.Success || envelope.Result == nil ||
		envelope.Result.ID != settingSSL || envelope.Result.Value == nil || *envelope.Result.Value == "" || !clearErrors(envelope.Errors) {
		return indeterminate, false
	}
	switch zones.SSLValue(*envelope.Result.Value) {
	case zones.SSLValueStrict, zones.SSLValueOriginPull:
		return satisfied, true
	case zones.SSLValueOff, zones.SSLValueFlexible, zones.SSLValueFull:
		return violation, true
	default:
		return indeterminate, true
	}
}

func clearErrors(raw jsontext.Value) bool {
	if len(raw) == 0 {
		return true
	}
	if raw.Kind() != jsontext.KindBeginArray {
		return false
	}
	var entries []jsontext.Value
	return json.Unmarshal(raw, &entries) == nil && len(entries) == 0
}

func boundedEnvelope(body []byte) bool {
	decoder := jsontext.NewDecoder(bytes.NewReader(body))
	for {
		if _, err := decoder.ReadToken(); err != nil {
			return err == io.EOF
		}
		if decoder.StackDepth() > maxEnvelopeDepth {
			return false
		}
	}
}
