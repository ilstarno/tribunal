// Project: Tribunal contributors
// Author: Indrit Zeqiri

package intotostatement

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"

	"github.com/ilstarno/tribunal/internal/snapshotjson"
)

const (
	documentType     = "https://in-toto.io/Statement/v1"
	typeKey          = "_type"
	subjectKey       = "subject"
	predicateTypeKey = "predicateType"
	predicateKey     = "predicate"
	maxInputBytes    = 1 << 20
	maxInputDepth    = 48
	maxSubjects      = 256
)

var errStatement = errors.New("invalid or unsupported in-toto Statement v1")

func Lint(ctx context.Context, in io.Reader, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	raw, ok := snapshotjson.Read(in, maxInputBytes, maxInputDepth)
	if !ok {
		return errStatement
	}
	fields, ok := snapshotjson.Object(raw, typeKey, subjectKey, predicateTypeKey, predicateKey)
	if !ok || !validStatement(fields) {
		return errStatement
	}
	count, err := countSubjects(ctx, fields[subjectKey])
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return json.MarshalWrite(out, report{Version: reportVersion, Profile: reportProfile, SubjectCount: count, Assessment: structureOnly})
}

func validStatement(fields map[string]jsontext.Value) bool {
	kind, _ := snapshotjson.String(fields[typeKey])
	predicateKind := fields[predicateKey].Kind()
	return kind == documentType && validPredicateType(fields[predicateTypeKey]) &&
		(predicateKind == jsontext.KindInvalid || predicateKind == jsontext.KindBeginObject)
}

func countSubjects(ctx context.Context, raw jsontext.Value) (int, error) {
	if raw.Kind() != jsontext.KindBeginArray {
		return 0, errStatement
	}
	decoder := jsontext.NewDecoder(bytes.NewReader(raw))
	if _, err := decoder.ReadToken(); err != nil {
		return 0, errStatement
	}
	count := 0
	for decoder.PeekKind() != jsontext.KindEndArray {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		if count >= maxSubjects {
			return 0, errStatement
		}
		value, err := decoder.ReadValue()
		if err != nil || !validSubject(value) {
			return 0, errStatement
		}
		count++
	}
	if count == 0 {
		return 0, errStatement
	}
	return count, nil
}
