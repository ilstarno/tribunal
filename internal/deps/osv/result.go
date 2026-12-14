// Project: Tribunal contributors
// Author: Indrit Zeqiri

package osv

import "github.com/ilstarno/tribunal/internal/deps"

type result struct {
	Dependency         deps.Dependency `json:"dependency"`
	Matches            []match         `json:"matches"`
	HasCatalogEntry    bool            `json:"has_catalog_entry"`
	RangesNotEvaluated bool            `json:"ranges_not_evaluated"`
}
