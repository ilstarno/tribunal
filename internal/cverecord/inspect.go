// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cverecord

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"regexp"

	"github.com/ilstarno/tribunal/internal/snapshotjson"
)

const (
	maxRecordBytes     = 8 << 20
	maxRecordDepth     = 64
	recordType         = "CVE_RECORD"
	recordVersion      = "5.2"
	recordVersionPatch = "5.2.0"
	orgIDPattern       = `^[0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-4[0-9A-Fa-f]{3}-[89ABab][0-9A-Fa-f]{3}-[0-9A-Fa-f]{12}$`
	recordIDPattern    = `^CVE-[0-9]{4}-[0-9]{4,19}$`
	reportVersion      = 1
	unverified         = "unverified"
	dataTypeKey        = "dataType"
	dataVersionKey     = "dataVersion"
	metadataKey        = "cveMetadata"
	assignerKey        = "assignerOrgId"
	containersKey      = "containers"
	cnaKey             = "cna"
	idKey              = "cveId"
	stateKey           = "state"
	serialKey          = "serial"
)

var (
	recordID  = regexp.MustCompile(recordIDPattern)
	orgID     = regexp.MustCompile(orgIDPattern)
	errScope  = errors.New("expected a canonical CVE identifier")
	errRecord = errors.New("invalid or mismatched CVE Record Format 5.2 snapshot")
)

func Inspect(ctx context.Context, expectedID string, in io.Reader, out io.Writer) error {
	if !recordID.MatchString(expectedID) {
		return errScope
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	raw, ok := snapshotjson.Read(in, maxRecordBytes, maxRecordDepth)
	if !ok {
		return errRecord
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	outcome, err := inspectRecord(raw, expectedID)
	if err != nil {
		return err
	}
	return json.MarshalWrite(out, outcome)
}

func inspectRecord(raw jsontext.Value, expectedID string) (report, error) {
	entry, ok := snapshotjson.Object(raw, dataTypeKey, dataVersionKey, metadataKey, containersKey)
	if !ok {
		return report{}, errRecord
	}
	dataType, _ := snapshotjson.String(entry[dataTypeKey])
	version, _ := snapshotjson.String(entry[dataVersionKey])
	if dataType != recordType || (version != recordVersion && version != recordVersionPatch) {
		return report{}, errRecord
	}
	containers, ok := snapshotjson.Object(entry[containersKey], cnaKey)
	if !ok || containers[cnaKey].Kind() != jsontext.KindBeginObject {
		return report{}, errRecord
	}
	meta, ok := snapshotjson.Object(entry[metadataKey], idKey, stateKey, serialKey, assignerKey)
	if !ok {
		return report{}, errRecord
	}
	id, _ := snapshotjson.String(meta[idKey])
	assigner, _ := snapshotjson.String(meta[assignerKey])
	declaredState, _ := snapshotjson.String(meta[stateKey])
	if id != expectedID || !orgID.MatchString(assigner) || !validState(state(declaredState)) {
		return report{}, errRecord
	}
	serial, ok := readSerial(meta[serialKey])
	if !ok {
		return report{}, errRecord
	}
	return report{
		Version: reportVersion, DataVersion: version, ID: id,
		DeclaredState: state(declaredState), Serial: serial, Verification: unverified,
	}, nil
}

func readSerial(raw jsontext.Value) (*uint64, bool) {
	switch raw.Kind() {
	case jsontext.KindInvalid:
		return nil, true
	case jsontext.KindNumber:
		var serial uint64
		if json.Unmarshal(raw, &serial) == nil && serial > 0 {
			return &serial, true
		}
	}
	return nil, false
}
