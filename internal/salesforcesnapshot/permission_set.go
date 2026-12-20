// Project: Tribunal contributors
// Author: Indrit Zeqiri

package salesforcesnapshot

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
)

const (
	sfSuccess            = 0
	expectedRows         = 1
	permissionSetType    = "PermissionSet"
	reportVersion        = 1
	modifyAllDataControl = "salesforce-permission-set-modify-all-data-disabled"
	snapshotSource       = "salesforce-permission-set-query-snapshot"
	statusKey            = "status"
	resultKey            = "result"
	warningsKey          = "warnings"
	recordsKey           = "records"
	totalSizeKey         = "totalSize"
	doneKey              = "done"
	continuationKey      = "nextRecordsUrl"
	idKey                = "Id"
	attributesKey        = "attributes"
	permissionKey        = "PermissionsModifyAllData"
	typeKey              = "type"
)

var (
	errScope    = errors.New("expected a canonical 18-character Salesforce PermissionSet ID")
	errSnapshot = errors.New("invalid or mismatched Salesforce PermissionSet query snapshot")
)

func WriteModifyAllData(ctx context.Context, expectedID string, in io.Reader, out io.Writer) error {
	if !validPermissionSetID(expectedID) {
		return errScope
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	raw, err := readSnapshot(in)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	record, err := readRecord(raw)
	if err != nil {
		return err
	}
	granted, err := readModifyAllData(record, expectedID)
	if err != nil {
		return err
	}
	return json.MarshalWrite(out, modifyAllDataReport(granted))
}

func readRecord(raw jsontext.Value) (jsontext.Value, error) {
	snapshot, ok := readObject(raw, statusKey, resultKey, warningsKey)
	if !ok || !matchesInt(snapshot[statusKey], sfSuccess) {
		return nil, errSnapshot
	}
	if warning := snapshot[warningsKey].Kind(); warning != jsontext.KindInvalid && warning != jsontext.KindBeginArray {
		return nil, errSnapshot
	}
	result, ok := readObject(snapshot[resultKey], recordsKey, totalSizeKey, doneKey, continuationKey)
	if !ok || result[continuationKey].Kind() != jsontext.KindInvalid ||
		result[doneKey].Kind() != jsontext.KindTrue || !matchesInt(result[totalSizeKey], expectedRows) {
		return nil, errSnapshot
	}
	var records []jsontext.Value
	if json.Unmarshal(result[recordsKey], &records) != nil || len(records) != expectedRows {
		return nil, errSnapshot
	}
	return records[0], nil
}

func readModifyAllData(raw jsontext.Value, expectedID string) (bool, error) {
	record, ok := readObject(raw, idKey, attributesKey, permissionKey)
	if !ok || !matchesString(record[idKey], expectedID) {
		return false, errSnapshot
	}
	attributes, ok := readObject(record[attributesKey], typeKey)
	if !ok || !matchesString(attributes[typeKey], permissionSetType) {
		return false, errSnapshot
	}
	switch record[permissionKey].Kind() {
	case jsontext.KindTrue:
		return true, nil
	case jsontext.KindFalse:
		return false, nil
	default:
		return false, errSnapshot
	}
}
