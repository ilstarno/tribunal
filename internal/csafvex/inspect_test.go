// Project: Tribunal contributors
// Author: Indrit Zeqiri

package csafvex

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"strconv"
	"strings"
	"testing"
)

const (
	envelopeStart  = `{"document":{"category":"csaf_vex","csaf_version":"2.0"},"vulnerabilities":[`
	envelopeEnd    = `]}`
	firstRow       = `{"cve":"CVE-2099-0010","product_status":{"fixed":["private A","private B"],"known_affected":["private C"],"known_not_affected":["private D"],"under_investigation":["private E"]}}`
	secondRow      = `{"cve":"CVE-2099-0011","product_status":{"fixed":["private A"]}}`
	goodInput      = envelopeStart + firstRow + "," + secondRow + envelopeEnd
	expectedOutput = `{"version":1,"format":"csaf-vex-2.0","vulnerability_count":2,"declared_status_counts":{"fixed":3,"known_affected":1,"known_not_affected":1,"under_investigation":1},"verification":"unverified"}`
)

func TestCSAFVEXDeclaredCounts(t *testing.T) {
	for _, input := range []string{goodInput, envelopeStart + secondRow + "," + firstRow + envelopeEnd} {
		var out bytes.Buffer
		if err := Inspect(t.Context(), strings.NewReader(input), &out); err != nil || strings.TrimSpace(out.String()) != expectedOutput {
			t.Fatalf("unexpected result: %v, %q", err, &out)
		}
	}
}

func TestCSAFVEXRefusesMalformedOrConflictingInput(t *testing.T) {
	mutations := [][2]string{
		{`"2.0"`, `"2.1"`},
		{`"csaf_vex"`, `"csaf_security_advisory"`},
		{`"csaf_version":"2.0"`, `"csaf_version":"2.0","CsafVersion":"2.0"`},
		{`"CVE-2099-0010"`, `"cve-2099-0010"`},
		{`"CVE-2099-0010"`, `"CVE-2099-00000000000000000000"`},
		{`"CVE-2099-0010"`, `"CVE-2099-010"`},
		{`"CVE-2099-0010"`, `null`},
		{`"CVE-2099-0010"`, `"CVE-2099-0011"`},
		{`"cve":`, `"CVE":`},
		{`"fixed":["private A","private B"]`, `"fixed":[]`},
		{`"fixed":["private A","private B"]`, `"fixed":null`},
		{`"fixed":["private A","private B"]`, `"fixed":[null]`},
		{`"fixed":["private A","private B"]`, `"fixed":{"id":"private A"}`},
		{`"fixed":["private A","private B"]`, `"fixed":["private A","private A"]`},
		{`"known_affected":["private C"]`, `"known_affected":["private A"]`},
		{`"known_affected":["private C"]`, `"known-affected":["private C"]`},
		{`"known_affected":["private C"]`, `"known_affected":["private C"],"known_affected":["private F"]`},
		{`"known_affected":["private C"]`, `"first_affected":["private C"]`},
		{`"known_affected":["private C"]`, `"arbitrary":["private C"]`},
		{`"private A"`, `" private A"`},
		{`"private A"`, `"\u202eprivate A"`},
		{`"private A"`, `"\u0000private A"`},
		{`"private A"`, "\"" + "\xff" + "\""},
		{`"product_status":{"fixed":["private A"]}`, `"product_status":{}`},
		{`"product_status":{"fixed":["private A"]}`, `"product_status":null`},
	}
	for _, mutation := range mutations {
		input := strings.Replace(goodInput, mutation[0], mutation[1], 1)
		if input == goodInput {
			t.Fatalf("fixture did not contain %q", mutation[0])
		}
		reject(t, input)
	}
	reject(t, envelopeStart+envelopeEnd)
	reject(t, goodInput+` {}`)
	reject(t, strings.TrimSuffix(goodInput, "}")+`,"ignored":{"x":1,"x":2}}`)
}

func TestCSAFVEXBounds(t *testing.T) {
	exactBytes := goodInput + strings.Repeat(" ", maxInputBytes-len(goodInput))
	if err := Inspect(t.Context(), strings.NewReader(exactBytes), io.Discard); err != nil {
		t.Fatal(err)
	}
	reject(t, exactBytes+" ")
	reject(t, strings.TrimSuffix(goodInput, "}")+`,"ignored":`+strings.Repeat("[", maxInputDepth)+`null`+strings.Repeat("]", maxInputDepth)+"}")
	reject(t, strings.Replace(goodInput, "private B", strings.Repeat("b", maxProductIDBytes+1), 1))
	var rows, products []string
	for i := range maxVulnerabilities + 1 {
		rows = append(rows, strings.Replace(secondRow, "0011", strconv.Itoa(i+10_000), 1))
	}
	for i := range maxProductsPerStatus + 1 {
		products = append(products, strconv.Quote("product "+strconv.Itoa(i)))
	}
	rowInput := func(rows []string) string { return envelopeStart + strings.Join(rows, ",") + envelopeEnd }
	productInput := func(products []string) string {
		return strings.Replace(goodInput, `"private A","private B"`, strings.Join(products, ","), 1)
	}
	for _, input := range []string{rowInput(rows[:maxVulnerabilities]), productInput(products[:maxProductsPerStatus])} {
		if err := Inspect(t.Context(), strings.NewReader(input), io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	reject(t, rowInput(rows))
	reject(t, productInput(products))
}

func TestCSAFVEXCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := Inspect(ctx, strings.NewReader(goodInput), io.Discard); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func reject(t *testing.T, input string) {
	t.Helper()
	var out bytes.Buffer
	if err := Inspect(t.Context(), strings.NewReader(input), &out); !errors.Is(err, errSnapshot) || out.Len() != 0 {
		t.Fatalf("expected clean refusal, got %v, %q", err, &out)
	}
}

func FuzzCSAFVEXSnapshot(f *testing.F) {
	f.Add(goodInput)
	f.Add(goodInput + `{}`)
	f.Add(envelopeStart + envelopeEnd)
	f.Fuzz(func(t *testing.T, raw string) {
		var out bytes.Buffer
		err := Inspect(t.Context(), strings.NewReader(raw), &out)
		if err != nil {
			if !errors.Is(err, errSnapshot) || out.Len() != 0 {
				t.Fatalf("unexpected refusal %v, %q", err, &out)
			}
			return
		}
		var result report
		if err := json.Unmarshal(out.Bytes(), &result); err != nil || result.Verification != unverified || result.VulnerabilityCount < 1 {
			t.Fatalf("invalid result %v, %q", err, &out)
		}
	})
}
