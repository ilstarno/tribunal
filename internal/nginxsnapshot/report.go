// Project: Tribunal contributors
// Author: Indrit Zeqiri

package nginxsnapshot

const (
	reportVersion     = 1
	profile           = "nginx-location-autoindex"
	configurationOnly = "configuration-only"
)

type state string

const (
	enabled  state = "on"
	disabled state = "off"
	absent   state = "not-stated"
)

type report struct {
	Version       int    `json:"version"`
	Profile       string `json:"profile"`
	DeclaredState state  `json:"declared_state"`
	Assessment    string `json:"assessment"`
}
