// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reviewmeta

import (
	"encoding/xml"
	"fmt"
	"io"
	"strconv"

	"github.com/ilstarno/tribunal/internal/casefile"
	"github.com/ilstarno/tribunal/internal/event"
)

const (
	packageField = "package_id"
	xmlFormat    = "xml"
)

type caseRecord struct {
	XMLName xml.Name      `xml:"case-evidence"`
	Version int           `xml:"version,attr"`
	Groups  []recordGroup `xml:"group"`
}

func WriteCase(out io.Writer, item casefile.Case, checkpoint event.Checkpoint, reference event.Reference, verdict string) error {
	c, err := Load()
	if err != nil {
		return err
	}
	values := caseValues(item, checkpoint, reference, verdict)
	packageID, hasPackage := c.PackageID(item.Rule)
	if hasPackage {
		values[packageField] = knownValue{Identifier, catalog, packageID}
	}
	record, err := buildRecord(c, values)
	if err != nil {
		return err
	}
	return writeXML(out, record)
}

func caseValues(item casefile.Case, checkpoint event.Checkpoint, reference event.Reference, verdict string) map[string]knownValue {
	return map[string]knownValue{
		"case_id":                   {Identifier, derived, string(item.ID)},
		"review_id":                 {Identifier, journal, checkpoint.Review.String()},
		"schema_version":            {NonnegativeInteger, derived, strconv.Itoa(Version)},
		"rule_id":                   {Identifier, journal, item.Rule},
		"candidate_state":           {Enum, derived, verdict},
		"relative_path":             {Text, journal, item.Path},
		"line_start":                {NonnegativeInteger, journal, strconv.FormatUint(uint64(item.Line), 10)},
		"file_reference_state":      {Enum, journal, string(reference)},
		"checkpoint_schema_version": {NonnegativeInteger, journal, strconv.Itoa(checkpoint.Version)},
		"journal_terminal_state":    {Enum, journal, string(checkpoint.Stage)},
		"report_format":             {Enum, derived, xmlFormat},
		"report_schema_version":     {NonnegativeInteger, derived, strconv.Itoa(Version)},
	}
}

func buildRecord(c Catalog, values map[string]knownValue) (caseRecord, error) {
	record := caseRecord{Version: Version, Groups: make([]recordGroup, 0, len(c.Groups))}
	observations := 0
	for _, group := range c.Groups {
		entry := recordGroup{ID: group.ID, Fields: make([]recordField, 0, len(group.Fields))}
		for _, field := range group.Fields {
			row := recordField{ID: field.ID, Kind: field.Kind, State: notCollected}
			if value, ok := values[field.ID]; ok {
				var valid bool
				row, valid = withValue(field, value)
				if !valid {
					return caseRecord{}, fmt.Errorf("%w: invalid observation %s", ErrInvalidCatalog, field.ID)
				}
				observations++
			} else if field.ID == packageField {
				row.State = notApplicable
			}
			entry.Fields = append(entry.Fields, row)
		}
		record.Groups = append(record.Groups, entry)
	}
	if observations != len(values) {
		return caseRecord{}, fmt.Errorf("%w: missing observation definition", ErrInvalidCatalog)
	}
	return record, nil
}
