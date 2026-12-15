// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reportview

import (
	"embed"
	"fmt"
	"html/template"
	"io"

	"github.com/ilstarno/tribunal/internal/event"
)

const htmlTemplate = "review.html"

//go:embed review.html
var assets embed.FS

func HTML(out io.Writer, entry event.Checkpoint) error {
	page, err := makePage(entry)
	if err != nil {
		return err
	}
	view, err := template.ParseFS(assets, htmlTemplate)
	if err != nil {
		return fmt.Errorf("prepare HTML report: %w", err)
	}
	if err := view.Execute(reportWriter{out}, page); err != nil {
		return fmt.Errorf("write HTML report: %w", err)
	}
	return nil
}
