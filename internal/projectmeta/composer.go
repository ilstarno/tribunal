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
	composerPHP        = "php"
	composerLaravel    = "laravel/framework"
	composerSymfony    = "symfony/framework-bundle"
	composerExtension  = "ext-"
	composerPlugins    = "allow-plugins"
	composerControl    = "platform"
	composerKnownTypes = "library project metapackage composer-plugin"
	trueJSONKind       = 't'
	falseJSONKind      = 'f'
)

var errComposerManifest = errors.New("invalid Composer project manifest")

type composerInput struct {
	Type                jsontext.Value `json:"type"`
	Requires            jsontext.Value `json:"require"`
	Development         jsontext.Value `json:"require-dev"`
	Autoload            jsontext.Value `json:"autoload"`
	DevelopmentAutoload jsontext.Value `json:"autoload-dev"`
	Scripts             jsontext.Value `json:"scripts"`
	Config              jsontext.Value `json:"config"`
}

type composerReport struct {
	Version             int              `json:"version"`
	Kind                string           `json:"declared_package_type,omitempty"`
	Runtime             *composerSection `json:"require,omitzero"`
	Development         *composerSection `json:"require_dev,omitzero"`
	Autoload            *int             `json:"autoload_kind_count,omitzero"`
	DevelopmentAutoload *int             `json:"autoload_dev_kind_count,omitzero"`
	Scripts             *int             `json:"declared_script_count,omitzero"`
	PluginPolicy        *bool            `json:"explicit_plugin_policy,omitzero"`
	PlatformOverride    *bool            `json:"declares_platform_override,omitzero"`
}

type composerSection struct {
	Count      int  `json:"declarations"`
	PHP        bool `json:"declares_php"`
	Extensions int  `json:"extension_declarations"`
	Laravel    bool `json:"laravel_framework_declared,omitzero"`
	Symfony    bool `json:"symfony_framework_bundle_declared,omitzero"`
}

func WriteComposer(ctx context.Context, in io.Reader, out io.Writer) error {
	body, err := readManifest(ctx, in, errComposerManifest)
	if err != nil {
		return err
	}
	report, err := readComposer(body)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return json.MarshalWrite(out, report)
}

func readComposer(body []byte) (composerReport, error) {
	var input composerInput
	if json.Unmarshal(body, &input) != nil {
		return composerReport{}, errComposerManifest
	}
	report := composerReport{Version: reportVersion}
	if input.Type != nil {
		value, ok := manifestString(input.Type)
		if !ok {
			return composerReport{}, errComposerManifest
		}
		for kind := range strings.FieldsSeq(composerKnownTypes) {
			if value == kind {
				report.Kind = kind
			}
		}
	}
	for _, field := range [...]struct {
		raw  jsontext.Value
		dest **composerSection
	}{{input.Requires, &report.Runtime}, {input.Development, &report.Development}} {
		if field.raw != nil {
			section, ok := readComposerSection(field.raw)
			if !ok {
				return composerReport{}, errComposerManifest
			}
			*field.dest = &section
		}
	}
	for _, field := range [...]struct {
		raw  jsontext.Value
		dest **int
	}{{input.Autoload, &report.Autoload}, {input.DevelopmentAutoload, &report.DevelopmentAutoload}, {input.Scripts, &report.Scripts}} {
		if field.raw != nil {
			items, ok := readObject(field.raw)
			if !ok {
				return composerReport{}, errComposerManifest
			}
			count := len(items)
			*field.dest = &count
		}
	}
	if input.Config != nil && !readComposerConfig(input.Config, &report) {
		return composerReport{}, errComposerManifest
	}
	return report, nil
}

func readComposerSection(raw jsontext.Value) (composerSection, bool) {
	items, ok := readStringObject(raw)
	if !ok {
		return composerSection{}, false
	}
	section := composerSection{Count: len(items)}
	for name := range items {
		switch {
		case name == composerPHP:
			section.PHP = true
		case name == composerLaravel:
			section.Laravel = true
		case name == composerSymfony:
			section.Symfony = true
		case strings.HasPrefix(name, composerExtension) && len(name) > len(composerExtension):
			section.Extensions++
		}
	}
	return section, true
}

func readComposerConfig(raw jsontext.Value, report *composerReport) bool {
	config, ok := readObject(raw)
	if !ok {
		return false
	}
	if value, exists := config[composerPlugins]; exists {
		switch value.Kind() {
		case trueJSONKind, falseJSONKind, objectKind:
			present := true
			report.PluginPolicy = &present
		default:
			return false
		}
	}
	if value, exists := config[composerControl]; exists {
		if value.Kind() != objectKind {
			return false
		}
		present := true
		report.PlatformOverride = &present
	}
	return true
}
