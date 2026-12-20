// Project: Tribunal contributors
// Author: Indrit Zeqiri

package ssvc

import (
	"encoding/json/jsontext"
	"slices"

	"github.com/ilstarno/tribunal/internal/snapshotjson"
)

const (
	exploitationKey = "exploitation"
	automatableKey  = "automatable"
	impactKey       = "technical_impact"
	missionKey      = "mission_and_well_being_impact"
	fieldCount      = 4
)

const (
	noneIndex = iota
	pocIndex
	activeIndex
	exploitationCount
)

const (
	noIndex = iota
	yesIndex
	automatableCount
)

const (
	partialIndex = iota
	totalIndex
	impactCount
)

const (
	lowIndex = iota
	mediumIndex
	highIndex
	missionCount
)

const unknownIndex = -1

type input struct {
	exploitation int
	automatable  int
	impact       int
	mission      int
}

func parse(raw jsontext.Value) (input, bool) {
	fields, ok := snapshotjson.Object(raw, exploitationKey, automatableKey, impactKey, missionKey)
	if !ok || len(fields) != fieldCount {
		return input{}, false
	}
	result := input{
		exploitation: index(fields[exploitationKey], []string{noneIndex: "none", pocIndex: "public poc", activeIndex: "active"}),
		automatable:  index(fields[automatableKey], []string{noIndex: "no", yesIndex: "yes"}),
		impact:       index(fields[impactKey], []string{partialIndex: "partial", totalIndex: "total"}),
		mission:      index(fields[missionKey], []string{lowIndex: "low", mediumIndex: "medium", highIndex: "high"}),
	}
	return result, result.valid()
}

func (i input) valid() bool {
	return i.exploitation != unknownIndex && i.automatable != unknownIndex &&
		i.impact != unknownIndex && i.mission != unknownIndex
}

func index(value jsontext.Value, labels []string) int {
	label, _ := snapshotjson.String(value)
	return slices.Index(labels, label)
}
