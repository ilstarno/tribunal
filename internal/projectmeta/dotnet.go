// Project: Tribunal contributors
// Author: Indrit Zeqiri

package projectmeta

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"regexp"
	"slices"
)

const (
	dotnetVersionLimit   = 96
	dotnetVersionPattern = `^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z]+([.-][0-9A-Za-z]+)*)?$`
	dotnetDisable        = "disable"
	dotnetLatestMajor    = "latestMajor"
)

var errDotnetGlobal = errors.New("invalid or unsupported .NET global.json")
var dotnetVersion = regexp.MustCompile(dotnetVersionPattern)

type dotnetInput struct {
	SDK         jsontext.Value `json:"sdk"`
	MSBuildSDKs jsontext.Value `json:"msbuild-sdks"`
}

type dotnetSDKInput struct {
	Version         jsontext.Value `json:"version"`
	RollForward     jsontext.Value `json:"rollForward"`
	AllowPrerelease jsontext.Value `json:"allowPrerelease"`
	Paths           jsontext.Value `json:"paths"`
}

type dotnetReport struct {
	Version         int    `json:"version"`
	SDKVersion      string `json:"declared_sdk_version,omitempty"`
	RollForward     string `json:"declared_roll_forward,omitempty"`
	AllowPrerelease *bool  `json:"allow_prerelease,omitzero"`
	SDKSearchPaths  *int   `json:"declared_sdk_search_paths,omitzero"`
	MSBuildSDKs     *int   `json:"declared_msbuild_sdk_count,omitzero"`
}

func WriteDotnet(ctx context.Context, in io.Reader, out io.Writer) error {
	body, err := readManifest(ctx, in, errDotnetGlobal)
	if err != nil {
		return err
	}
	report, err := readDotnet(body)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return json.MarshalWrite(out, report)
}

func readDotnet(body []byte) (dotnetReport, error) {
	var input dotnetInput
	if json.Unmarshal(body, &input) != nil {
		return dotnetReport{}, errDotnetGlobal
	}
	report := dotnetReport{Version: reportVersion}
	if input.SDK != nil && !readDotnetSDK(input.SDK, &report) {
		return dotnetReport{}, errDotnetGlobal
	}
	if input.MSBuildSDKs != nil {
		items, ok := readStringObject(input.MSBuildSDKs)
		if !ok {
			return dotnetReport{}, errDotnetGlobal
		}
		count := len(items)
		report.MSBuildSDKs = &count
	}
	return report, nil
}

func readDotnetSDK(raw jsontext.Value, report *dotnetReport) bool {
	var sdk dotnetSDKInput
	if raw.Kind() != objectKind || json.Unmarshal(raw, &sdk) != nil {
		return false
	}
	if sdk.Version != nil {
		value, ok := manifestString(sdk.Version)
		if !ok || len(value) > dotnetVersionLimit || !dotnetVersion.MatchString(value) {
			return false
		}
		report.SDKVersion = value
	}
	if sdk.RollForward != nil {
		value, ok := manifestString(sdk.RollForward)
		policies := [...]string{"patch", "feature", "minor", "major", "latestPatch", "latestFeature", "latestMinor", dotnetLatestMajor, dotnetDisable}
		if !ok || !slices.Contains(policies[:], value) || (report.SDKVersion == "" && value != dotnetLatestMajor) {
			return false
		}
		report.RollForward = value
	}
	if sdk.AllowPrerelease != nil {
		var allow *bool
		if json.Unmarshal(sdk.AllowPrerelease, &allow) != nil || allow == nil {
			return false
		}
		report.AllowPrerelease = allow
	}
	if sdk.Paths != nil {
		count, ok := countStringArray(sdk.Paths)
		if !ok {
			return false
		}
		report.SDKSearchPaths = &count
	}
	return true
}
