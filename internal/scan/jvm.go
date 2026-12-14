// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import (
	"strings"

	gts "github.com/odvcencio/gotreesitter"
)

const (
	javaMethodCall      = "method_invocation"
	javaFieldAccess     = "field_access"
	javaIdentifier      = "identifier"
	javaWeakDigest      = "java.security.weak-message-digest"
	kotlinCall          = "call_expression"
	kotlinNavigation    = "navigation_expression"
	kotlinMember        = "navigation_suffix"
	kotlinCallSuffix    = "call_suffix"
	kotlinValueArgument = "value_argument"
	kotlinIdentifier    = "simple_identifier"
	kotlinWeakDigest    = "kotlin.security.weak-message-digest"
	digestRoot          = "java"
	digestPackage       = "security"
	digestType          = "MessageDigest"
	digestFactory       = "getInstance"
	digestString        = "string_literal"
	qualifiedDot        = "."
	methodNameField     = "name"
	digestField         = "field"
	md5Literal          = `"MD5"`
	sha1Literal         = `"SHA-1"`
	sha1AliasLiteral    = `"SHA1"`
	shaAliasLiteral     = `"SHA"`
)

func (w *syntaxWalk) jvm(n *gts.Node) string {
	switch w.label {
	case javaSource:
		if w.weakDigest(w.javaDigestArgument(n)) {
			return javaWeakDigest
		}
	case kotlinSource:
		if w.weakDigest(w.kotlinDigestArgument(n)) {
			return kotlinWeakDigest
		}
	}
	return ""
}

func (w *syntaxWalk) javaDigestArgument(n *gts.Node) *gts.Node {
	if !w.kind(n, javaMethodCall) || w.text(w.field(n, methodNameField)) != digestFactory {
		return nil
	}
	owner := w.field(n, objectField)
	for _, part := range [...]string{digestType, digestPackage} {
		if !w.kind(owner, javaFieldAccess) || w.text(w.field(owner, digestField)) != part {
			return nil
		}
		owner = w.field(owner, objectField)
	}
	if !w.kind(owner, javaIdentifier) || w.text(owner) != digestRoot {
		return nil
	}
	args := w.field(n, argsField)
	if args == nil || args.NamedChildCount() == 0 {
		return nil
	}
	return args.NamedChild(0)
}

func (w *syntaxWalk) kotlinDigestArgument(n *gts.Node) *gts.Node {
	if !w.kind(n, kotlinCall) || n.NamedChildCount() != 2 {
		return nil
	}
	owner := n.NamedChild(0)
	for _, part := range [...]string{digestFactory, digestType, digestPackage} {
		if !w.kind(owner, kotlinNavigation) || owner.NamedChildCount() != 2 {
			return nil
		}
		member := owner.NamedChild(1)
		if !w.kind(member, kotlinMember) || member.ChildCount() != 2 ||
			w.text(member.Child(0)) != qualifiedDot || w.text(member.Child(1)) != part {
			return nil
		}
		owner = owner.NamedChild(0)
	}
	if !w.kind(owner, kotlinIdentifier) || w.text(owner) != digestRoot {
		return nil
	}
	suffix := n.NamedChild(1)
	if !w.kind(suffix, kotlinCallSuffix) || suffix.NamedChildCount() != 1 {
		return nil
	}
	args := suffix.NamedChild(0)
	if args.NamedChildCount() == 0 {
		return nil
	}
	arg := args.NamedChild(0)
	if !w.kind(arg, kotlinValueArgument) || arg.NamedChildCount() != 1 {
		return nil
	}
	return arg.NamedChild(0)
}

func (w *syntaxWalk) weakDigest(n *gts.Node) bool {
	if !w.kind(n, digestString) {
		return false
	}
	literal := w.text(n)
	for _, algorithm := range [...]string{md5Literal, sha1Literal, sha1AliasLiteral, shaAliasLiteral} {
		if strings.EqualFold(literal, algorithm) {
			return true
		}
	}
	return false
}
