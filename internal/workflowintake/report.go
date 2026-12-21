// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowintake

const assessment = "operator-declarations-only"

type report struct {
	Version    uint32       `json:"version"`
	Assessment string       `json:"assessment"`
	Status     status       `json:"status"`
	Answered   uint32       `json:"answered"`
	Unknown    []questionID `json:"unknown"`
	Next       *question    `json:"next"`
}

func summarize(catalog []question, answers map[questionID]answerState) report {
	result := report{
		Version:    schemaVersion,
		Assessment: assessment,
		Status:     recorded,
		Answered:   uint32(len(answers)),
		Unknown:    make([]questionID, 0),
	}
	for index := range catalog {
		field := &catalog[index]
		state, exists := answers[field.ID]
		switch {
		case !exists && result.Next == nil:
			result.Next = field
		case state == unknown:
			result.Unknown = append(result.Unknown, field.ID)
		}
	}
	if result.Next != nil {
		result.Status = answering
	} else if len(result.Unknown) > 0 {
		result.Status = needsInput
	}
	return result
}
