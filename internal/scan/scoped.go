//go:build (linux || windows) && (amd64 || arm64)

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
	result, err := scopedScan(ctx, directory, selection)
	if err != nil {
		return err
	}
	return json.MarshalWrite(out, result)
}

func StrictDocket(ctx context.Context, directory string, out io.Writer) error {
	result, err := scopedScan(ctx, directory, nil)
	if err != nil {
		return err
	}
	return json.MarshalWrite(out, docket{Findings: result.Findings})
}

func scopedScan(ctx context.Context, directory string, selection []string) (scopeReport, error) {
	if err := ctx.Err(); err != nil {
		return scopeReport{}, err
	}
	root, err := scopeDirectory(directory)
	if err != nil {
		return scopeReport{}, fmt.Errorf("open scoped checkout: %w", err)
	}
	defer root.Close()
	access, err := newScopeAccess(root)
	if err != nil {
		return scopeReport{}, fmt.Errorf("initialize checkout access: %w", err)
	}
	defer access.close()
	policy, err := scopePolicy(root, access)
	if err != nil {
		return scopeReport{}, fmt.Errorf("read checkout ignore policy: %w", err)
	}
	s := scopedState{access: access, policy: policy}
	s.scanner.findings = make([]finding, 0)
	if selection == nil {
		err = s.walk(ctx, root, checkoutRoot, 0)
	} else {
		err = s.selectFiles(ctx, root, selection)
	}
	if err != nil {
		return scopeReport{}, err
	}
	if err := ctx.Err(); err != nil {
		return scopeReport{}, err
	}
	sortFindings(s.scanner.findings)
	return scopeReport{Version: scopeReportVersion, Coverage: s.coverage, Findings: s.scanner.findings}, nil
}
