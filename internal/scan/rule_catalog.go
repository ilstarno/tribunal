// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import (
	"encoding/json/v2"
	"io"
)

const ruleCatalogVersion = 1

type ruleCatalog struct {
	Version int               `json:"version"`
	Rules   []ruleDescription `json:"rules"`
}

type ruleDescription struct {
	ID             string          `json:"id"`
	ReviewCategory *reviewCategory `json:"review_category,omitempty"`
}

func WriteRuleCatalog(out io.Writer) error {
	certificate := reviewCategory{
		ID: certificateCWE, URI: certificateCWEURI,
		Condition: "Applies when the setting causes peer certificate validation to be skipped without an effective replacement.",
	}
	digest := reviewCategory{
		ID: digestCWE, URI: digestCWEURI,
		Condition: "Applies when the digest is relied on to provide security.",
	}
	input := reviewCategory{
		ID: inputCWE, URI: inputCWEURI,
		Condition: "Applies when the call resolves to the standard gets function.",
	}
	return json.MarshalWrite(out, ruleCatalog{Version: ruleCatalogVersion, Rules: []ruleDescription{
		{ID: ruleABAPNativeSQL},
		{ID: apexSharingReview},
		{ID: cUnboundedInputRule, ReviewCategory: &input},
		{ID: cppUnboundedInput, ReviewCategory: &input},
		{ID: csharpCertificateRule, ReviewCategory: &certificate},
		{ID: ruleUnboundedHeader},
		{ID: ruleShortRSAKey, ReviewCategory: &reviewCategory{
			ID: keyStrengthCWE, URI: keyStrengthCWEURI,
			Condition: "Applies when the key is used for encryption and is too small for the protection required.",
		}},
		{ID: ruleTLSVerificationDisabled, ReviewCategory: &certificate},
		{ID: javaWeakDigest, ReviewCategory: &digest},
		{ID: javascriptTLSRule, ReviewCategory: &certificate},
		{ID: kotlinWeakDigest, ReviewCategory: &digest},
		{ID: pythonShellRule},
		{ID: reactHTMLReviewRule},
		{ID: rustInsecureTLS, ReviewCategory: &certificate},
	}})
}
