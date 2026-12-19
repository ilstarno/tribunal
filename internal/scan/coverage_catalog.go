// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import (
	"encoding/json/v2"
	"io"
)

const (
	coverageCatalogVersion = 1
	importedFindingFormat  = "sarif-2.1.0"
)

type coverageCatalog struct {
	Version        int              `json:"version"`
	FindingsImport string           `json:"findings_import"`
	Targets        []coverageTarget `json:"targets"`
}

func WriteCoverageCatalog(out io.Writer) error {
	return json.MarshalWrite(out, coverageCatalog{
		Version:        coverageCatalogVersion,
		FindingsImport: importedFindingFormat,
		Targets: []coverageTarget{
			{ID: abapTarget, Status: builtInChecks, Rules: []string{ruleABAPNativeSQL}},
			{ID: angularTarget, Status: sharedChecks, Rules: []string{javascriptTLSRule}},
			{ID: apexTarget, Status: builtInChecks, Rules: []string{apexSharingReview}},
			{ID: cTarget, Status: builtInChecks, Rules: []string{cUnboundedInputRule}},
			{ID: cppTarget, Status: builtInChecks, Rules: []string{cppUnboundedInput}},
			{ID: csharpTarget, Status: builtInChecks, Rules: []string{csharpCertificateRule}},
			{ID: goTarget, Status: builtInChecks, Rules: []string{ruleUnboundedHeader, ruleShortRSAKey, ruleTLSVerificationDisabled}},
			{ID: javaTarget, Status: builtInChecks, Rules: []string{javaWeakDigest}},
			{ID: javascriptTarget, Status: builtInChecks, Rules: []string{javascriptTLSRule}},
			{ID: kotlinTarget, Status: builtInChecks, Rules: []string{kotlinWeakDigest}},
			{ID: nodeTarget, Status: sharedChecks, Rules: []string{javascriptTLSRule}},
			{ID: pythonTarget, Status: builtInChecks, Rules: []string{pythonShellRule}},
			{ID: reactTarget, Status: builtInChecks, Rules: []string{javascriptTLSRule, reactHTMLReviewRule}},
			{ID: rubyTarget, Status: importOnlyChecks, Rules: []string{}},
			{ID: rustTarget, Status: builtInChecks, Rules: []string{rustInsecureTLS}},
			{ID: typescriptTarget, Status: sharedChecks, Rules: []string{javascriptTLSRule}},
		},
	})
}
