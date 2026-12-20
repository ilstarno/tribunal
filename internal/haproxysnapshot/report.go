// Project: Tribunal contributors
// Author: Indrit Zeqiri

package haproxysnapshot

const (
	reportVersion     = 1
	profile           = "haproxy-unix-stats-sockets"
	configurationOnly = "configuration-only"
)

type level string

const (
	levelUser      level = "user"
	levelOperator  level = "operator"
	levelAdmin     level = "admin"
	levelNotStated level = "not_stated"
)

type report struct {
	Version    int    `json:"version"`
	Profile    string `json:"profile"`
	User       int    `json:"user"`
	Operator   int    `json:"operator"`
	Admin      int    `json:"admin"`
	NotStated  int    `json:"not_stated"`
	Assessment string `json:"assessment"`
}

func (r *report) add(declared level) {
	switch declared {
	case levelUser:
		r.User++
	case levelOperator:
		r.Operator++
	case levelAdmin:
		r.Admin++
	case levelNotStated:
		r.NotStated++
	}
}
