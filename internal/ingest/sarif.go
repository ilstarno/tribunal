// Project: Tribunal contributors
// Author: Indrit Zeqiri

package ingest

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/url"

	"github.com/ilstarno/tribunal/internal/platform"
)

const (
	sarifVersion  = "2.1.0"
	maxSARIFBytes = 4 << 20
	maxLocations  = 384
)

var errSARIF = errors.New("unsupported or invalid SARIF input")

func SARIF(ctx context.Context, in io.Reader, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	data, err := io.ReadAll(io.LimitReader(in, maxSARIFBytes+1))
	if err != nil {
		return fmt.Errorf("read SARIF: %w", err)
	}
	if len(data) > maxSARIFBytes {
		return errSARIF
	}
	var log sarifLog
	if json.Unmarshal(data, &log) != nil || log.Version != sarifVersion || log.Runs == nil {
		return errSARIF
	}
	findings, err := toClaims(ctx, log)
	if err != nil {
		return err
	}
	return json.MarshalWrite(out, docket{Findings: findings})
}

func toClaims(ctx context.Context, log sarifLog) ([]claim, error) {
	findings := make([]claim, 0)
	for i, run := range log.Runs {
		for j, result := range run.Results {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			if !platform.ValidRule(result.Rule) || len(result.Locations) == 0 {
				return nil, fmt.Errorf("%w: run %d result %d needs a rule ID and source location", errSARIF, i, j)
			}
			for k, loc := range result.Locations {
				if len(findings) >= maxLocations {
					return nil, fmt.Errorf("%w: source-location limit exceeded", errSARIF)
				}
				path, ok := localPath(loc.Physical.Artifact)
				if !ok || loc.Physical.Region.Line == 0 {
					return nil, fmt.Errorf("%w: run %d result %d location %d must be a direct checkout-relative URI and line", errSARIF, i, j, k)
				}
				findings = append(findings, claim{Rule: result.Rule, Path: path, Line: loc.Physical.Region.Line})
			}
		}
	}
	return findings, nil
}

func localPath(artifact sarifArtifact) (string, bool) {
	if artifact.Base != "" || artifact.Index != nil {
		return "", false
	}
	uri, err := url.Parse(artifact.URI)
	if err != nil || uri.IsAbs() || uri.Host != "" || uri.User != nil || uri.RawQuery != "" || uri.ForceQuery || uri.Fragment != "" || uri.Opaque != "" {
		return "", false
	}
	return uri.Path, platform.ValidPath(uri.Path)
}
