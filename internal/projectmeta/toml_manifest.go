// Project: Tribunal contributors
// Author: Indrit Zeqiri

package projectmeta

import (
	"context"

	"github.com/ilstarno/tribunal/internal/document/tomltree"
)

const (
	tomlDependencies    = "dependencies"
	tomlDevDependencies = "dev-dependencies"
	tomlBuildDeps       = "build-dependencies"
	tomlWorkspace       = "workspace"
)

type countField struct {
	name        string
	destination *int
}

func countStringFields(table tomltree.Table, fields ...countField) error {
	for _, field := range fields {
		count, err := table.StringCount(field.name)
		if err != nil {
			return err
		}
		*field.destination = count
	}
	return nil
}

func countTables(ctx context.Context, table tomltree.Table, fields ...countField) error {
	for _, field := range fields {
		if err := ctx.Err(); err != nil {
			return err
		}
		child, err := table.Table(field.name)
		if err != nil {
			return err
		}
		*field.destination = len(child)
	}
	return nil
}
