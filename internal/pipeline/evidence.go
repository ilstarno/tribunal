// Project: Tribunal contributors
// Author: Indrit Zeqiri

package pipeline

import (
	"context"
	"slices"

	"github.com/ilstarno/tribunal/internal/event"
)

type catalog interface {
	Reference(context.Context, string) (event.Reference, error)
}

func Evidence(ctx context.Context, source catalog, findings []event.Finding) ([]event.Finding, error) {
	result := slices.Clone(findings)
	for i := range result {
		ref, err := source.Reference(ctx, result[i].Path)
		if err != nil {
			return nil, err
		}
		result[i].Reference = ref
	}
	return result, nil
}
