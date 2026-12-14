package scan

const (
	maxSourceBytes              = 1 << 20
	maxFindings                 = 512
	tlsImport                   = "crypto/tls"
	defaultTLSName              = "tls"
	configType                  = "Config"
	insecureField               = "InsecureSkipVerify"
	trueIdentifier              = "true"
	dotImport                   = "."
	blankImport                 = "_"
	ruleTLSVerificationDisabled = "go.security.tls-verification-disabled"
)
