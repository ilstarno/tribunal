// Project: Tribunal contributors
// Author: Indrit Zeqiri

package osv

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/ilstarno/tribunal/internal/deps"
)

const (
	maxSnapshot     = 8 << 20
	maxRecords      = 4096
	maxResults      = 50000
	maxMatches      = 50000
	maxToken        = 256
	maxGroupedTerms = 100000
	goPrefix        = "v"
)

var (
	errSnapshot = errors.New("invalid or unsupported OSV snapshot")
	errLimits   = errors.New("advisory scan exceeds limits")
)

func Write(ctx context.Context, in io.Reader, dependencies []deps.Dependency, out io.Writer, options Options) error {
	evaluate := options.Semver
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(dependencies) > maxResults {
		return errLimits
	}
	data, err := io.ReadAll(io.LimitReader(in, maxSnapshot+1))
	if err != nil {
		return fmt.Errorf("read snapshot: %w", err)
	}
	if len(data) > maxSnapshot {
		return errLimits
	}
	var input []advisory
	if err := json.Unmarshal(data, &input); err != nil || len(input) == 0 || len(input) > maxRecords {
		return errSnapshot
	}
	index, withdrawn, err := buildIndex(ctx, input, evaluate)
	if err != nil {
		return err
	}
	results, err := collect(ctx, index, dependencies, evaluate)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	revision, mode := reportVersion, listedVersions
	if evaluate {
		revision, mode = semverReportVersion, semverRanges
	}
	var coverage *coverageSummary
	if options.Coverage {
		coverage = summarizeCoverage(results, evaluate)
	}
	var encoded reportBuffer
	if err := json.MarshalWrite(&encoded, report{
		Version: revision, Mode: mode, SnapshotSHA256: hex.EncodeToString(sum[:]),
		Records: len(input), Withdrawn: withdrawn, Results: results, Coverage: coverage,
	}); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	_, err = encoded.WriteTo(out)
	return err
}

func buildIndex(ctx context.Context, records []advisory, evaluate bool) (map[packageID]*listing, int, error) {
	index := make(map[packageID]*listing)
	seen := make(map[string]struct{}, len(records))
	withdrawn, terms, intervals := 0, 0, 0
	for _, item := range records {
		if err := ctx.Err(); err != nil {
			return nil, 0, err
		}
		if _, exists := seen[item.ID]; exists || !token(item.ID) || !timestamp(item.Modified) {
			return nil, 0, errSnapshot
		}
		seen[item.ID] = struct{}{}
		if item.Withdrawn != "" {
			if !timestamp(item.Withdrawn) {
				return nil, 0, errSnapshot
			}
			withdrawn++
			continue
		}
		if len(item.Affected) == 0 {
			return nil, 0, errSnapshot
		}
		aliases := slices.Clone(item.Aliases)
		for _, alias := range aliases {
			if !token(alias) {
				return nil, 0, errSnapshot
			}
		}
		slices.Sort(aliases)
		aliases = slices.Compact(aliases)
		for _, scope := range item.Affected {
			terms += 1 + len(scope.Versions) + len(scope.Ranges)
			if terms > maxGroupedTerms {
				return nil, 0, errLimits
			}
			if err := addScope(index, scope, match{ID: item.ID, Aliases: aliases}, evaluate, &intervals); err != nil {
				return nil, 0, err
			}
		}
	}
	return index, withdrawn, nil
}

func addScope(index map[packageID]*listing, scope affected, item match, evaluate bool, intervals *int) error {
	id := scope.Package
	if !token(id.Ecosystem) || !token(id.Name) || len(scope.Versions)+len(scope.Ranges) == 0 {
		return errSnapshot
	}
	id = packageKey(id)
	if !token(id.Name) {
		return errSnapshot
	}
	entry := index[id]
	if entry == nil {
		entry = &listing{versions: make(map[string]map[string]match)}
		index[id] = entry
	}
	if err := entry.indexRanges(deps.Ecosystem(id.Ecosystem), scope.Ranges, item, evaluate, intervals); err != nil {
		return err
	}
	for _, v := range scope.Versions {
		if !token(v) {
			return errSnapshot
		}
		key := version(id.Ecosystem, v)
		if key == "" {
			return errSnapshot
		}
		values := entry.versions[key]
		if values == nil {
			values = make(map[string]match)
			entry.versions[key] = values
		}
		values[item.ID] = item
	}
	return nil
}

func collect(ctx context.Context, index map[packageID]*listing, dependencies []deps.Dependency, evaluate bool) ([]result, error) {
	results := make([]result, 0, len(dependencies))
	total, checks := 0, 0
	for _, dependency := range dependencies {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		item := result{Dependency: dependency, Matches: []match{}}
		if entry := index[packageKey(packageID{Ecosystem: string(dependency.Ecosystem), Name: dependency.Name})]; entry != nil {
			item.HasCatalogEntry = true
			item.RangesNotEvaluated = entry.rangesNotEvaluated
			matches := entry.versions[version(string(dependency.Ecosystem), dependency.Version)]
			if evaluate {
				var err error
				matches, item.RangesNotEvaluated, err = entry.rangeMatches(dependency, matches, &checks)
				if err != nil {
					return nil, err
				}
			}
			for _, found := range matches {
				total += 1 + len(found.Aliases) + len(found.Basis)
				if total > maxMatches {
					return nil, errLimits
				}
				item.Matches = append(item.Matches, found)
			}
			slices.SortFunc(item.Matches, func(a, b match) int { return strings.Compare(a.ID, b.ID) })
		}
		results = append(results, item)
	}
	return results, nil
}

func packageKey(id packageID) packageID {
	switch deps.Ecosystem(id.Ecosystem) {
	case deps.NuGet:
		id.Name = strings.ToLower(id.Name)
	case deps.PyPI:
		id.Name, _ = deps.PyPIName(id.Name)
	}
	return id
}

func version(ecosystem, value string) string {
	switch deps.Ecosystem(ecosystem) {
	case deps.Go:
		return strings.TrimPrefix(value, goPrefix)
	case deps.NuGet:
		key, _ := deps.NuGetVersion(value)
		return key
	case deps.PyPI:
		key, _ := deps.PyPIVersion(value)
		return key
	case deps.Packagist:
		if key, ok := deps.ComposerVersion(value); ok {
			return key
		}
		return value
	default:
		return value
	}
}

func timestamp(value string) bool {
	_, err := time.Parse(time.RFC3339Nano, value)
	return err == nil
}

func token(value string) bool {
	return len(value) > 0 && len(value) <= maxToken &&
		!strings.ContainsFunc(value, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) || unicode.Is(unicode.Cf, r) })
}
