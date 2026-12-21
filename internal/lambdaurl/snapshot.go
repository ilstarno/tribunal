// Project: Tribunal contributors
// Author: Indrit Zeqiri

package lambdaurl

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
	maxInputBytes   = 64 << 10
	maxDepth        = 12
	version         = 1
	savedResponse   = "saved-aws-lambda-function-url-config"
	fullFunctionARN = `^arn:aws(?:-[a-z0-9]+)*:lambda:[a-z][a-z0-9-]*-[0-9]+:[0-9]{12}:function:[A-Za-z0-9_-]{1,64}(?::(?:\$LATEST|[A-Za-z0-9_-]{1,128}))?$`
)

var (
	functionARN  = regexp.MustCompile(fullFunctionARN)
	errSelection = errors.New("expected a full Lambda function ARN")
	errSnapshot  = errors.New("invalid or unsupported Lambda URL configuration snapshot")
	errScope     = errors.New("Lambda URL snapshot does not match the expected function ARN")
)

type response struct {
	ARN              string         `json:"FunctionArn"`
	Auth             string         `json:"AuthType"`
	Cors             jsontext.Value `json:"Cors"`
	CreationTime     jsontext.Value `json:"CreationTime"`
	LastModifiedTime jsontext.Value `json:"LastModifiedTime"`
	URL              jsontext.Value `json:"FunctionUrl"`
	InvokeMode       jsontext.Value `json:"InvokeMode"`
}

type report struct {
	Version  int    `json:"version"`
	Evidence string `json:"evidence"`
	Control  string `json:"control"`
	Status   Status `json:"status"`
}

func CheckSnapshot(ctx context.Context, expected string, in io.Reader, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !functionARN.MatchString(expected) {
		return errSelection
	}
	raw, ok := snapshotjson.Read(in, maxInputBytes, maxDepth)
	if !ok {
		return errSnapshot
	}
	var value response
	if json.Unmarshal(raw, &value, json.RejectUnknownMembers(true)) != nil {
		return errSnapshot
	}
	if value.ARN != expected {
		return errScope
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return json.MarshalWrite(out, report{
		Version: version, Evidence: savedResponse, Control: Control, Status: AssessAuth(value.Auth),
	})
}
