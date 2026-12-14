// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cli

import "github.com/ilstarno/tribunal/internal/usecase"

const (
	semverOption   = "--semver"
	advisoryArgs   = 2
	coverageOption = "--coverage"
)

func parseAdvisoryArguments(args []string) (usecase.AdvisoryRequest, bool) {
	var request usecase.AdvisoryRequest
	for len(args) > advisoryArgs {
		switch args[0] {
		case semverOption:
			if request.Semver {
				return usecase.AdvisoryRequest{}, false
			}
			request.Semver = true
		case coverageOption:
			if request.Coverage {
				return usecase.AdvisoryRequest{}, false
			}
			request.Coverage = true
		default:
			return usecase.AdvisoryRequest{}, false
		}
		args = args[1:]
	}
	if len(args) != advisoryArgs || !usecase.SupportedManifest(args[0]) {
		return usecase.AdvisoryRequest{}, false
	}
	request.Format, request.Manifest = args[0], args[1]
	return request, true
}
