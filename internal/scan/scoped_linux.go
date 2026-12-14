//go:build linux && (amd64 || arm64)

// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
)

func ScopedFiles(ctx context.Context, directory string, in io.Reader, out io.Writer) error {
	selection, err := ReadSelection(in)
	if err != nil {
		return err
	}
	return ScopedCheckout(ctx, directory, selection, out)
}

func ScopedCheckout(ctx context.Context, directory string, selection []string, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	root, err := scopeDirectory(directory)
	if err != nil {
		return fmt.Errorf("open scoped checkout: %w", err)
	}
	defer root.Close()
	descriptors, err := descriptorDirectory()
	if err != nil {
		return fmt.Errorf("open checkout descriptor directory: %w", err)
	}
	defer descriptors.Close()
	policy, err := scopePolicy(root, descriptors)
	if err != nil {
		return fmt.Errorf("read checkout ignore policy: %w", err)
	}
	s := scopedState{descriptors: descriptors, policy: policy}
	s.scanner.findings = make([]finding, 0)
	if selection == nil {
		err = s.walk(ctx, root, checkoutRoot, 0)
	} else {
		err = s.selectFiles(ctx, root, selection)
	}
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	sortFindings(s.scanner.findings)
	return json.MarshalWrite(out, scopeReport{Version: scopeReportVersion, Coverage: s.coverage, Findings: s.scanner.findings})
}
