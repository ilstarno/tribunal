// Project: Tribunal contributors
// Author: Indrit Zeqiri

package projectmeta

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"strings"
)

const (
	dependencies         = "dependencies"
	devDependencies      = "devDependencies"
	optionalDependencies = "optionalDependencies"
	peerDependencies     = "peerDependencies"
	tarballSuffix        = ".tgz"
	gzipTarSuffix        = ".tar.gz"
	typeKey              = "type"
	moduleType           = "module"
	commonJSType         = "commonjs"
	esm                  = "esm"
	unspecified          = "unspecified"
	react                = "react"
	angular              = "@angular/core"
	replacementTokens    = ":/@#\\"
	localPrefix          = "."
)

var errManifest = errors.New("invalid npm project manifest")

type declaration struct {
	Package string `json:"package"`
	Section string `json:"section"`
}

type npmReport struct {
	Version      int           `json:"version"`
	ModuleFormat string        `json:"declared_js_module_format"`
	Declarations []declaration `json:"framework_declarations"`
}

func WriteNPM(ctx context.Context, in io.Reader, out io.Writer) error {
	body, err := readManifest(ctx, in, errManifest)
	if err != nil {
		return err
	}
	report, err := readNPM(body)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return json.MarshalWrite(out, report)
}

func readNPM(body []byte) (npmReport, error) {
	var manifest map[string]jsontext.Value
	if err := json.Unmarshal(body, &manifest); err != nil {
		return npmReport{}, errManifest
	}
	report := npmReport{Version: reportVersion, ModuleFormat: unspecified, Declarations: []declaration{}}
	if raw, ok := manifest[typeKey]; ok {
		value, valid := manifestString(raw)
		if !valid {
			return npmReport{}, errManifest
		}
		switch value {
		case moduleType:
			report.ModuleFormat = esm
		case commonJSType:
			report.ModuleFormat = commonJSType
		}
	}
	for _, section := range [...]string{dependencies, devDependencies, optionalDependencies, peerDependencies} {
		raw, ok := manifest[section]
		if !ok {
			continue
		}
		items, err := readDeclarations(raw, section)
		if err != nil {
			return npmReport{}, err
		}
		report.Declarations = append(report.Declarations, items...)
	}
	return report, nil
}

func readDeclarations(raw jsontext.Value, section string) ([]declaration, error) {
	var declared map[string]jsontext.Value
	if raw.Kind() != objectKind || json.Unmarshal(raw, &declared) != nil {
		return nil, errManifest
	}
	for _, spec := range declared {
		if _, valid := manifestString(spec); !valid {
			return nil, errManifest
		}
	}
	var evidence []declaration
	for _, name := range [...]string{angular, react} {
		if spec, ok := declared[name]; ok {
			value, _ := manifestString(spec)
			if unreplacedDeclaration(value) {
				evidence = append(evidence, declaration{Package: name, Section: section})
			}
		}
	}
	return evidence, nil
}

func unreplacedDeclaration(value string) bool {
	value = strings.TrimSpace(value)
	return value != "" && !strings.ContainsAny(value, replacementTokens) && !strings.HasPrefix(value, localPrefix) &&
		!strings.HasSuffix(value, tarballSuffix) && !strings.HasSuffix(value, gzipTarSuffix)
}
