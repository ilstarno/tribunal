// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cli

import (
	"encoding/json/v2"
	"io"
	"runtime"
	"runtime/debug"
	"strconv"
)

const (
	buildVersionSchema = 1
	revisionSetting    = "vcs.revision"
	modifiedSetting    = "vcs.modified"
)

type buildVersion struct {
	Version   int    `json:"version"`
	GoVersion string `json:"go_version"`
	GOOS      string `json:"goos"`
	GOARCH    string `json:"goarch"`
	Revision  string `json:"revision,omitempty"`
	Dirty     *bool  `json:"dirty,omitempty"`
}

func writeBuildVersion(out io.Writer) error {
	result := buildVersion{Version: buildVersionSchema, GoVersion: runtime.Version(), GOOS: runtime.GOOS, GOARCH: runtime.GOARCH}
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			switch setting.Key {
			case revisionSetting:
				result.Revision = setting.Value
			case modifiedSetting:
				if dirty, err := strconv.ParseBool(setting.Value); err == nil {
					result.Dirty = &dirty
				}
			}
		}
	}
	return json.MarshalWrite(out, result)
}
