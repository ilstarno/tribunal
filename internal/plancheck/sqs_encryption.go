// Project: Tribunal contributors
// Author: Indrit Zeqiri

package plancheck

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"

	"github.com/ilstarno/tribunal/internal/snapshotjson"
)

const (
	sqsQueueType         = "aws_sqs_queue"
	sqsEncryptionControl = "aws-sqs-managed-sse-enabled"
	sqsManagedSSE        = "sqs_managed_sse_enabled"
	sqsKMSKey            = "kms_master_key_id"
	sqsUnsetKey          = ""
	sqsNullKind          = 'n'
)

func WriteSQSEncryption(ctx context.Context, address string, in io.Reader, out io.Writer) error {
	if !validAddress(address) {
		return errAddress
	}
	p, err := readPlan(ctx, in)
	if err != nil {
		return err
	}
	selected := selectResource(p, address, awsProvider, sqsQueueType)
	return json.MarshalWrite(out, result{
		Version: reportVersion, Control: sqsEncryptionControl, Status: evaluateSQSEncryption(selected),
	})
}

func evaluateSQSEncryption(selected *resourceChange) status {
	if selected == nil {
		return indeterminate
	}
	values, unknowns, ok := changeFields(selected.Change)
	if !ok || len(unknowns[sqsManagedSSE]) != 0 || len(unknowns[sqsKMSKey]) != 0 ||
		!sqsKeyAbsent(values[sqsKMSKey]) {
		return indeterminate
	}
	switch values[sqsManagedSSE].Kind() {
	case trueKind:
		return satisfied
	case falseKind:
		return violation
	default:
		return indeterminate
	}
}

func sqsKeyAbsent(raw jsontext.Value) bool {
	if len(raw) == 0 || raw.Kind() == sqsNullKind {
		return true
	}
	key, ok := snapshotjson.String(raw)
	return ok && key == sqsUnsetKey
}
