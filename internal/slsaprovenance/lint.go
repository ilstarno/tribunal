// Project: Tribunal contributors
// Author: Indrit Zeqiri

package slsaprovenance

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"

	"github.com/ilstarno/tribunal/internal/intotostatement"
	"github.com/ilstarno/tribunal/internal/snapshotjson"
)

const (
	predicateType         = "https://slsa.dev/provenance/v1"
	buildDefinitionKey    = "buildDefinition"
	buildTypeKey          = "buildType"
	externalParametersKey = "externalParameters"
	runDetailsKey         = "runDetails"
	builderKey            = "builder"
	builderIDKey          = "id"
)

var errProvenance = errors.New("invalid or unsupported SLSA Build Provenance v1 predicate")

func Lint(ctx context.Context, in io.Reader, out io.Writer) error {
	statement, err := intotostatement.Read(ctx, in)
	if err != nil {
		return err
	}
	if statement.PredicateType != predicateType || !validPredicate(statement.Predicate) {
		return errProvenance
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	result := report{Version: reportVersion, Profile: reportProfile, SubjectCount: statement.SubjectCount, Assessment: structureOnly}
	return json.MarshalWrite(out, result)
}

func validPredicate(raw jsontext.Value) bool {
	fields, ok := snapshotjson.Object(raw, buildDefinitionKey, runDetailsKey)
	return ok && validBuildDefinition(fields[buildDefinitionKey]) && validRunDetails(fields[runDetailsKey])
}

func validBuildDefinition(raw jsontext.Value) bool {
	fields, ok := snapshotjson.Object(raw, buildTypeKey, externalParametersKey)
	if !ok || fields[externalParametersKey].Kind() != jsontext.KindBeginObject {
		return false
	}
	uri, _ := snapshotjson.String(fields[buildTypeKey])
	return intotostatement.ValidTypeURI(uri)
}

func validRunDetails(raw jsontext.Value) bool {
	fields, ok := snapshotjson.Object(raw, builderKey)
	if !ok {
		return false
	}
	builder, ok := snapshotjson.Object(fields[builderKey], builderIDKey)
	if !ok {
		return false
	}
	uri, _ := snapshotjson.String(builder[builderIDKey])
	return intotostatement.ValidTypeURI(uri)
}
