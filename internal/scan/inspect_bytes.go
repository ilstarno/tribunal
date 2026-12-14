// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import (
	"cmp"
	"context"
	"slices"
)

func (s *walkState) inspectBytes(ctx context.Context, name string, src []byte, kind language) error {
	s.bytes += len(src)
	if s.bytes > maxCheckoutBytes {
		return errCheckoutLimit
	}
	var found []finding
	var err error
	switch kind {
	case goSource:
		found, err = inspectSource(ctx, name, src)
	case abapSource:
		found, err = inspectABAP(ctx, name, src)
	default:
		found, err = inspectStructured(ctx, name, src, kind)
	}
	if err != nil {
		return err
	}
	if len(s.findings)+len(found) > maxFindings {
		return ErrFindingsLimit
	}
	s.findings = append(s.findings, found...)
	return nil
}

func sortFindings(findings []finding) {
	slices.SortFunc(findings, func(a, b finding) int {
		return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Rule, b.Rule))
	})
}
