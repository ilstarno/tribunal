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
	statement, err := Read(ctx, in)
	if err != nil {
		return err
	}
	return json.MarshalWrite(out, report{Version: reportVersion, Profile: reportProfile, SubjectCount: statement.SubjectCount, Assessment: structureOnly})
}

func Read(ctx context.Context, in io.Reader) (Statement, error) {
	if err := ctx.Err(); err != nil {
		return Statement{}, err
	}
	raw, ok := snapshotjson.Read(in, maxInputBytes, maxInputDepth)
	if !ok {
		return Statement{}, errStatement
	}
	fields, ok := snapshotjson.Object(raw, typeKey, subjectKey, predicateTypeKey, predicateKey)
	if !ok {
		return Statement{}, errStatement
	}
	kind, _ := snapshotjson.String(fields[typeKey])
	predicateType, _ := snapshotjson.String(fields[predicateTypeKey])
	predicate := fields[predicateKey]
	if kind != documentType || !ValidTypeURI(predicateType) ||
		(predicate.Kind() != jsontext.KindInvalid && predicate.Kind() != jsontext.KindBeginObject) {
		return Statement{}, errStatement
	}
	count, err := countSubjects(ctx, fields[subjectKey])
	if err != nil {
		return Statement{}, err
	}
	if err := ctx.Err(); err != nil {
		return Statement{}, err
	}
	return Statement{SubjectCount: count, PredicateType: predicateType, Predicate: predicate}, nil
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
