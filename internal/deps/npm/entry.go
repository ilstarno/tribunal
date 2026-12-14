// Project: Tribunal contributors
// Author: Indrit Zeqiri

package npm

import (
	"encoding/json/jsontext"
	"regexp"
)

const (
	maxNameBytes       = 214
	maxVersionBytes    = 256
	nameComponent      = "[a-zA-Z0-9~][a-zA-Z0-9._~!-]*"
	packageNamePattern = "^(?:@" + nameComponent + "/)?" + nameComponent + "$"
	versionPattern     = `^(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)(?:-(?:0|[1-9][0-9]*|[0-9]*[A-Za-z-][0-9A-Za-z-]*)(?:\.(?:0|[1-9][0-9]*|[0-9]*[A-Za-z-][0-9A-Za-z-]*))*)?(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$`
)

var (
	packageName  = regexp.MustCompile(packageNamePattern)
	exactVersion = regexp.MustCompile(versionPattern)
)

type entry struct {
	Name       string         `json:"name"`
	Version    string         `json:"version"`
	Link       bool           `json:"link"`
	Workspaces jsontext.Value `json:"workspaces"`
}

func validName(name string) bool {
	return len(name) <= maxNameBytes && packageName.MatchString(name)
}
