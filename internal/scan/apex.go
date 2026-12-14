// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import gts "github.com/odvcencio/gotreesitter"

const (
	apexClassDeclaration = "class_declaration"
	apexModifiers        = "modifiers"
	apexModifier         = "modifier"
	apexWithoutSharing   = "without_sharing"
	apexSharingReview    = "apex.security.explicit-without-sharing"
)

func (w *syntaxWalk) apex(n *gts.Node) string {
	if !w.kind(n, apexClassDeclaration) {
		return ""
	}
	for i := range n.NamedChildCount() {
		modifiers := n.NamedChild(i)
		if !w.kind(modifiers, apexModifiers) {
			continue
		}
		for j := range modifiers.NamedChildCount() {
			modifier := modifiers.NamedChild(j)
			if w.kind(modifier, apexModifier) && w.kind(modifier.NamedChild(0), apexWithoutSharing) {
				return apexSharingReview
			}
		}
	}
	return ""
}
