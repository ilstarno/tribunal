// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"errors"
	"strings"
	"testing"
)

const spdxTestEmpty = `{"spdxVersion":"SPDX-2.3","SPDXID":"SPDXRef-DOCUMENT","packages":[]}`
const spdxTestPackage = `{"SPDXID":"SPDXRef-Example","name":"example","externalRefs":[{"referenceCategory":"PACKAGE-MANAGER","referenceType":"purl","referenceLocator":"pkg:npm/example@1.0.0"}]}`

func TestSPDXBoundsAndStableCoordinates(t *testing.T) {
	oversized := strings.NewReader(strings.Repeat(" ", spdxMaxBytes+1))
	if rows, err := ReadSPDX(oversized); rows != nil || !errors.Is(err, ErrSPDXLimit) {
		t.Fatalf("unexpected size result: %v, %v", rows, err)
	}
	second := strings.Replace(spdxTestPackage, "SPDXRef-Example", "SPDXRef-Second", 1)
	raw := strings.Replace(spdxTestEmpty, "[]", "["+spdxTestPackage+","+second+"]", 1)
	rows, err := ReadSPDX(strings.NewReader(raw))
	if err != nil || len(rows) != 1 || rows[0].Locator != "packages/npm/example@1.0.0" {
		t.Fatalf("unexpected coordinates: %v, %v", rows, err)
	}
}

func FuzzReadSPDX(f *testing.F) {
	f.Add(spdxTestEmpty)
	f.Add(strings.Replace(spdxTestEmpty, "[]", "["+spdxTestPackage+"]", 1))
	f.Fuzz(func(t *testing.T, raw string) {
		rows, err := ReadSPDX(strings.NewReader(raw))
		if err != nil && rows != nil {
			t.Fatal("invalid input produced partial inventory")
		}
	})
}
