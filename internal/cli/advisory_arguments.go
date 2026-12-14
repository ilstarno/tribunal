// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cli

import "github.com/ilstarno/tribunal/internal/usecase"

const (
	semverOption           = "--semver"
	advisoryArgs           = 2
	advisoryArgsWithOption = 3
)

func parseAdvisoryArguments(args []string) (usecase.AdvisoryRequest, bool) {
	var request usecase.AdvisoryRequest
	if len(args) == advisoryArgsWithOption && args[0] == semverOption {
		request.Semver = true
		args = args[1:]
	}
	if len(args) != advisoryArgs || !usecase.SupportedManifest(args[0]) {
		return usecase.AdvisoryRequest{}, false
	}
	request.Format, request.Manifest = args[0], args[1]
	return request, true
}
