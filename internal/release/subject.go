// Project: Tribunal contributors
// Author: Indrit Zeqiri

package release

const (
	revisionWidth = 40
	zeroRevision  = "0000000000000000000000000000000000000000"
)

type Subject struct {
	Repository string
	Revision   string
}

func (s Subject) valid() bool {
	if s.Repository == "" || len(s.Revision) != revisionWidth {
		return false
	}
	for _, digit := range s.Revision {
		if (digit < '0' || digit > '9') && (digit < 'a' || digit > 'f') {
			return false
		}
	}
	return s.Revision != zeroRevision
}
