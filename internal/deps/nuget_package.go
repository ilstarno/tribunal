// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

type nugetPackageType string

const (
	nugetDirect            nugetPackageType = "Direct"
	nugetTransitive        nugetPackageType = "Transitive"
	nugetCentralTransitive nugetPackageType = "CentralTransitive"
	nugetProject           nugetPackageType = "Project"
)

type nugetPackage struct {
	Type         nugetPackageType  `json:"type"`
	Requested    string            `json:"requested"`
	Resolved     string            `json:"resolved"`
	ContentHash  string            `json:"contentHash"`
	Dependencies map[string]string `json:"dependencies"`
}

func (p nugetPackage) inventory(name string) (Dependency, bool, error) {
	switch p.Type {
	case nugetProject:
		if p.Requested != "" || p.ContentHash != "" {
			return Dependency{}, false, ErrNuGetInvalid
		}
		return Dependency{}, false, nil
	case nugetDirect, nugetTransitive, nugetCentralTransitive:
		if _, ok := NuGetVersion(p.Resolved); !ok || len(p.Resolved) > nugetMaxVersion || !validNuGetName(name) {
			return Dependency{}, false, ErrNuGetInvalid
		}
		return Dependency{Ecosystem: NuGet, Name: name, Version: p.Resolved, Locator: nugetLocator, Evidence: Resolved}, true, nil
	default:
		return Dependency{}, false, ErrNuGetUnsupported
	}
}

func validNuGetName(name string) bool {
	return len(name) <= nugetMaxPackageID && nugetPackageID.MatchString(name)
}

func printableNuGetText(target string) bool {
	for i := range len(target) {
		if target[i] < ' ' || target[i] > '~' {
			return false
		}
	}
	return true
}
