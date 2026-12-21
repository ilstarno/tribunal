// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cli

type terraformControl struct {
	Provider terraformProvider `json:"provider"`
	Resource string            `json:"resource_type"`
	Variant  string            `json:"resource_variant,omitempty"`
	Control  string            `json:"control"`
	Command  command           `json:"command"`
	Settings []string          `json:"settings"`
}

type terraformProvider string

const (
	awsTerraform    terraformProvider = "registry.terraform.io/hashicorp/aws"
	azureTerraform  terraformProvider = "registry.terraform.io/hashicorp/azurerm"
	googleTerraform terraformProvider = "registry.terraform.io/hashicorp/google"
)

type terraformResource struct {
	Provider terraformProvider `json:"provider"`
	Resource string            `json:"resource_type"`
}
