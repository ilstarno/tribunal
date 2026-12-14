// Project: Tribunal contributors
// Author: Indrit Zeqiri

package usecase

type AdvisoryRequest struct {
	Format   string
	Manifest string
	Semver   bool
	Coverage bool
}
