// Project: Tribunal contributors
// Author: Indrit Zeqiri

package osv

import (
	"errors"
	"testing"

	"github.com/ilstarno/tribunal/internal/deps"
)

func TestRangeCheckBudgetDoesNotReturnPartialMatches(t *testing.T) {
	entry := listing{intervals: []rangeMatch{
		{window: semverInterval{unboundedStart: true}, item: match{ID: "EXAMPLE-1"}},
		{window: semverInterval{unboundedStart: true}, item: match{ID: "EXAMPLE-2"}},
	}}
	checks := maxIntervalChecks - 1
	matches, _, err := entry.rangeMatches(deps.Dependency{Version: "1.0.0"}, nil, &checks)
	if !errors.Is(err, errLimits) || len(matches) != 0 {
		t.Fatalf("got %v and %v, want bounded failure with no matches", matches, err)
	}
}
