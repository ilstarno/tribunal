// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

type BundleReport struct {
	Version        uint32              `json:"version"`
	Evidence       string              `json:"evidence"`
	Evaluated      int                 `json:"evaluated_families"`
	NotSupplied    int                 `json:"not_supplied_families"`
	NotImplemented int                 `json:"not_implemented_families"`
	Families       []FamilyObservation `json:"families"`
}

func (r BundleReport) Priorities() []FamilyID {
	ids := make([]FamilyID, 0, len(r.Families))
	for _, family := range r.Families {
		if family.State != evaluated || family.Outcome != satisfied {
			ids = append(ids, family.Family)
		}
	}
	return ids
}

func (r BundleReport) Contradictions() []FamilyID {
	ids := make([]FamilyID, 0, len(r.Families))
	for _, family := range r.Families {
		if family.State == evaluated && family.Outcome == violation {
			ids = append(ids, family.Family)
		}
	}
	return ids
}
