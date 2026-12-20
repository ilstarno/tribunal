// Project: Tribunal contributors
// Author: Indrit Zeqiri

package ssvc

type decision string

const (
	track        decision = "track"
	trackClosely decision = "track*"
	attend       decision = "attend"
	act          decision = "act"
)

func lookup(value input) decision {
	table := [exploitationCount][automatableCount][impactCount][missionCount]decision{
		noneIndex: {
			noIndex: {
				partialIndex: {lowIndex: track, mediumIndex: track, highIndex: track},
				totalIndex:   {lowIndex: track, mediumIndex: track, highIndex: trackClosely},
			},
			yesIndex: {
				partialIndex: {lowIndex: track, mediumIndex: track, highIndex: attend},
				totalIndex:   {lowIndex: track, mediumIndex: track, highIndex: attend},
			},
		},
		pocIndex: {
			noIndex: {
				partialIndex: {lowIndex: track, mediumIndex: track, highIndex: trackClosely},
				totalIndex:   {lowIndex: track, mediumIndex: trackClosely, highIndex: attend},
			},
			yesIndex: {
				partialIndex: {lowIndex: track, mediumIndex: track, highIndex: attend},
				totalIndex:   {lowIndex: track, mediumIndex: trackClosely, highIndex: attend},
			},
		},
		activeIndex: {
			noIndex: {
				partialIndex: {lowIndex: track, mediumIndex: track, highIndex: attend},
				totalIndex:   {lowIndex: track, mediumIndex: attend, highIndex: act},
			},
			yesIndex: {
				partialIndex: {lowIndex: attend, mediumIndex: attend, highIndex: act},
				totalIndex:   {lowIndex: attend, mediumIndex: act, highIndex: act},
			},
		},
	}
	return table[value.exploitation][value.automatable][value.impact][value.mission]
}
