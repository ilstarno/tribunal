// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reviewpack

const (
	schemaVersion     = 1
	versionText       = "1"
	maxPackageBytes   = 64 << 10
	maxReferences     = 256
	maxTitleBytes     = 256
	maxScopeBytes     = 2048
	maxRevisionDigits = 10
	decimalBase       = 10
	revisionBits      = 32
	packageRoot       = "review-package-update"
	idAttribute       = "id"
	versionAttribute  = "version"
	revisionAttribute = "revision"
	refAttribute      = "ref"
	titleElement      = "title"
	scopeElement      = "scope"
	ruleElement       = "rule"
	advisoryElement   = "advisory"
	metadataOnly      = "metadata-only"
	packageIDPattern  = "^[a-z][a-z0-9_-]{0,63}$"
	advisoryIDPattern = "^(CVE-[0-9]{4}-[0-9]{4,19}|GHSA-[23456789cfghjmpqrvwx]{4}-[23456789cfghjmpqrvwx]{4}-[23456789cfghjmpqrvwx]{4})$"
)
