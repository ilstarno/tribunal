// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import gts "github.com/odvcencio/gotreesitter"

const (
	csharpMemberAccess    = "member_access_expression"
	csharpReceiverField   = "expression"
	csharpMemberNameField = "name"
	httpClientHandler     = "HttpClientHandler"
	qualifiedHTTPHandler  = "System.Net.Http.HttpClientHandler"
	acceptAnyCertificate  = "DangerousAcceptAnyServerCertificateValidator"
	csharpCertificateRule = "csharp.security.certificate-verification-disabled"
	reactAttribute        = "jsx_attribute"
	reactHTMLAttribute    = "dangerouslySetInnerHTML"
	reactExpression       = "jsx_expression"
	reactStringAttribute  = "string"
	reactHTMLReviewRule   = "react.security.raw-html-review"
)

func (w *syntaxWalk) managedUI(n *gts.Node) string {
	switch w.label {
	case csharpSource:
		if w.kind(n, csharpMemberAccess) && w.text(w.field(n, csharpMemberNameField)) == acceptAnyCertificate {
			receiver := w.text(w.field(n, csharpReceiverField))
			if receiver == httpClientHandler || receiver == qualifiedHTTPHandler {
				return csharpCertificateRule
			}
		}
	case jsxSource, tsxSource, javascriptSource, typescriptSource:
		if w.kind(n, reactAttribute) && w.text(n.NamedChild(0)) == reactHTMLAttribute {
			value := n.NamedChild(1)
			if w.kind(value, reactExpression) || w.kind(value, reactStringAttribute) {
				return reactHTMLReviewRule
			}
		}
	}
	return ""
}
