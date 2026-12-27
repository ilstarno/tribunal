// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reviewmeta

import (
	"bytes"
	"errors"
	"testing"
	"testing/fstest"

	"github.com/ilstarno/tribunal/internal/casefile"
	"github.com/ilstarno/tribunal/internal/event"
)

func TestCatalogRejectsInvalidFieldAssets(t *testing.T) {
	const file = "fields/example.xml"
	bodies := []string{
		`<field-group id="example" version="1"><field id="value" kind="text" description="Test description"><nested/></field></field-group>`,
		`<field-group id="example" version="1"><field id="value" id="duplicate" kind="text" description="Test description"/></field-group>`,
		`<field-group id="example" version="1"><foreign:field id="value" kind="text" description="Test description"/></field-group>`,
		`<field-group id="example" version="1"><?unexpected instruction?><field id="value" kind="text" description="Test description"/></field-group>`,
		`<field-group id="example" version="1"><field description="Test description" id="value" kind="guessed"></field></field-group>`,
		`<field-group id="different" version="1"><field description="Test description" id="value" kind="text"></field></field-group>`,
		`<field-group id="example" version="99"><field description="Test description" id="value" kind="text"></field></field-group>`,
		`<field-group id="example" version="1"><field description="Test description" id="value" kind="text"></field-group>`,
		`<field-group id="example" version="1"><field id="value" kind="text" description="Test description" extra="x"></field></field-group>`,
		`<field-group id="example" version="1"><field id="value" kind="text" description="Test description"></field><extra></extra></field-group>`,
		`<field-group id="example" version="1"><field id="value" kind="text" description="Test description"></field></field-group><extra></extra>`,
		`<!DOCTYPE field-group><field-group id="example" version="1"><field id="value" kind="text" description="Test description"></field></field-group>`,
	}
	for _, body := range bodies {
		files := fstest.MapFS{file: &fstest.MapFile{Data: []byte(body)}}
		if _, err := readAssets[FieldGroup](files, fieldAssets, validateGroup); !errors.Is(err, ErrInvalidCatalog) {
			t.Fatalf("accepted invalid field asset: %s (%v)", body, err)
		}
	}
}

func TestEvidenceRejectsXMLIncompatibleCoordinateWithoutWriting(t *testing.T) {
	item, err := casefile.New("manual", "report-\uFFFF.go", 1)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := WriteCase(&out, item, event.Checkpoint{Version: event.JournalVersion, Stage: event.Record}, event.Present, "unverified"); !errors.Is(err, ErrInvalidCatalog) || out.Len() != 0 {
		t.Fatalf("invalid XML coordinate produced %v and %q", err, out.String())
	}
}
