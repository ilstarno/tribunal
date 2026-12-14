// Project: Tribunal contributors
// Author: Indrit Zeqiri

package proof

type relationship string

const (
	sameTenant  relationship = "same-tenant"
	crossTenant relationship = "cross-tenant"
)
