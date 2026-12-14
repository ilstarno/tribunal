// Project: Tribunal contributors
// Author: Indrit Zeqiri

package osv

type coverageSummary struct {
	InventoryRows          int `json:"inventory_rows"`
	NoCatalogEntry         int `json:"no_catalog_entry"`
	CatalogNoMatch         int `json:"catalog_no_match"`
	CatalogMatch           int `json:"catalog_match"`
	RangesNotEvaluated     int `json:"ranges_not_evaluated"`
	ListedVersionMatchRows int `json:"listed_version_match_rows"`
	SemverRangeMatchRows   int `json:"semver_range_match_rows"`
}

func summarizeCoverage(results []result, semver bool) *coverageSummary {
	summary := &coverageSummary{InventoryRows: len(results)}
	for _, row := range results {
		if row.RangesNotEvaluated {
			summary.RangesNotEvaluated++
		}
		switch {
		case !row.HasCatalogEntry:
			summary.NoCatalogEntry++
		case len(row.Matches) == 0:
			summary.CatalogNoMatch++
		default:
			summary.CatalogMatch++
			listed, ranged := coverageMatchKinds(row.Matches, semver)
			if listed {
				summary.ListedVersionMatchRows++
			}
			if ranged {
				summary.SemverRangeMatchRows++
			}
		}
	}
	return summary
}

func coverageMatchKinds(matches []match, semver bool) (listed, ranged bool) {
	if !semver {
		return len(matches) > 0, false
	}
	for _, match := range matches {
		for _, basis := range match.Basis {
			switch basis {
			case listedBasis:
				listed = true
			case semverBasis:
				ranged = true
			}
		}
		if listed && ranged {
			break
		}
	}
	return listed, ranged
}
