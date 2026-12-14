// Project: Tribunal contributors
// Author: Indrit Zeqiri

package event

type Stage string

const (
	Docket   Stage = "docket"
	Evidence Stage = "evidence"
	Record   Stage = "record"
)

func Next(previous Stage) Stage {
	switch previous {
	case "":
		return Docket
	case Docket:
		return Evidence
	case Evidence:
		return Record
	default:
		return ""
	}
}
