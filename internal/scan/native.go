// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import gts "github.com/odvcencio/gotreesitter"

const (
	nativeCall          = "call_expression"
	nativeIdentifier    = "identifier"
	cppQualified        = "qualified_identifier"
	cppScopeField       = "scope"
	cppStandardLibrary  = "std"
	cGets               = "gets"
	cUnboundedInputRule = "c.security.unbounded-gets"
	cppUnboundedInput   = "cpp.security.unbounded-gets"
	rustFieldExpression = "field_expression"
	rustMemberField     = "field"
	rustScopedName      = "scoped_identifier"
	rustPathField       = "path"
	rustBoolLiteral     = "boolean_literal"
	rustLiteralTrue     = "true"
	reqwestCrate        = "reqwest"
	reqwestBlocking     = "blocking"
	reqwestClient       = "Client"
	reqwestBuilder      = "ClientBuilder"
	reqwestBuild        = "builder"
	reqwestNew          = "new"
	reqwestInvalidCerts = "danger_accept_invalid_certs"
	rustInsecureTLS     = "rust.security.reqwest-certificate-verification-disabled"
)

func (w *syntaxWalk) native(n *gts.Node) string {
	if !w.kind(n, nativeCall) {
		return ""
	}
	fn := w.field(n, functionField)
	arg := w.singleNativeArgument(w.field(n, argsField))
	if arg == nil {
		return ""
	}
	switch w.label {
	case cSource, cppSource:
		return w.unboundedInput(fn)
	case rustSource:
		if w.kind(arg, rustBoolLiteral) && w.text(arg) == rustLiteralTrue && w.reqwestDisablesCertificates(fn) {
			return rustInsecureTLS
		}
	}
	return ""
}

func (w *syntaxWalk) unboundedInput(fn *gts.Node) string {
	if w.kind(fn, nativeIdentifier) && w.text(fn) == cGets {
		if w.label == cSource {
			return cUnboundedInputRule
		}
		return cppUnboundedInput
	}
	if w.label == cppSource && w.kind(fn, cppQualified) && w.text(w.field(fn, nameField)) == cGets {
		scope := w.field(fn, cppScopeField)
		if scope == nil || w.text(scope) == cppStandardLibrary {
			return cppUnboundedInput
		}
	}
	return ""
}

func (w *syntaxWalk) reqwestDisablesCertificates(fn *gts.Node) bool {
	if !w.kind(fn, rustFieldExpression) || w.text(w.field(fn, rustMemberField)) != reqwestInvalidCerts {
		return false
	}
	receiver := w.field(fn, valueField)
	if !w.kind(receiver, nativeCall) {
		return false
	}
	factory := w.field(receiver, functionField)
	owner := w.field(factory, rustPathField)
	if !w.kind(factory, rustScopedName) || !w.kind(owner, rustScopedName) {
		return false
	}
	method := w.text(w.field(factory, nameField))
	client := w.text(w.field(owner, nameField))
	if (client != reqwestClient || method != reqwestBuild) &&
		(client != reqwestBuilder || method != reqwestNew) {
		return false
	}
	crate := w.field(owner, rustPathField)
	if w.kind(crate, rustScopedName) && w.text(w.field(crate, nameField)) == reqwestBlocking {
		crate = w.field(crate, rustPathField)
	}
	return w.kind(crate, nativeIdentifier) && w.text(crate) == reqwestCrate
}

func (w *syntaxWalk) singleNativeArgument(args *gts.Node) *gts.Node {
	if args == nil {
		return nil
	}
	var argument *gts.Node
	for i := range args.NamedChildCount() {
		child := args.NamedChild(i)
		if child.IsExtra() {
			continue
		}
		if argument != nil {
			return nil
		}
		argument = child
	}
	return argument
}
