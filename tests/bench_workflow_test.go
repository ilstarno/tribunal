// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/cli"
)

const (
	workflowScanFiles       = 128
	workflowScanPermissions = 0o600
	workflowScanSource      = "package example\n\nfunc value(n int) int { return n + 1 }\n"
	workflowOSVRecords      = 256
	workflowOSVRecord       = `{"id":"BENCH-%04d","modified":"2026-01-01T00:00:00Z","affected":[{"package":{"ecosystem":"npm","name":"lib"},"versions":["1.2.3"]}]}`
)

func BenchmarkOfflineScopedScan(b *testing.B) {
	if runtime.GOOS != "linux" || (runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64") {
		b.Skip("strict scan benchmark requires Linux amd64 or arm64")
	}
	root := b.TempDir()
	for i := range workflowScanFiles {
		path := filepath.Join(root, fmt.Sprintf("example_%03d.go", i))
		if err := os.WriteFile(path, []byte(workflowScanSource), workflowScanPermissions); err != nil {
			b.Fatal(err)
		}
	}
	args := []string{"scan-scope", root}
	var result struct {
		Coverage struct {
			Scanned int `json:"scanned"`
		} `json:"coverage"`
		Findings []any `json:"findings"`
	}
	checkWorkflowFixture(b, args, "", &result)
	if result.Coverage.Scanned != workflowScanFiles || len(result.Findings) != 0 {
		b.Fatal("incorrect scoped scan fixture")
	}
	runOfflineWorkflow(b, args, "", workflowScanFiles*len(workflowScanSource))
}

func BenchmarkOfflineOSVAdvisories(b *testing.B) {
	manifest := filepath.Join(b.TempDir(), advisoryNPMFile)
	if err := os.WriteFile(manifest, []byte(advisoryNPMManifest), workflowScanPermissions); err != nil {
		b.Fatal(err)
	}

	var snapshot strings.Builder
	snapshot.WriteByte('[')
	for i := range workflowOSVRecords {
		if i != 0 {
			snapshot.WriteByte(',')
		}
		fmt.Fprintf(&snapshot, workflowOSVRecord, i)
	}
	snapshot.WriteByte(']')
	args := []string{advisoryCommand, "npm", manifest}
	var result struct {
		Results []struct {
			Matches []any `json:"matches"`
		} `json:"results"`
	}
	checkWorkflowFixture(b, args, snapshot.String(), &result)
	if len(result.Results) != 1 || len(result.Results[0].Matches) != workflowOSVRecords {
		b.Fatal("incorrect advisory fixture")
	}
	runOfflineWorkflow(b, args, snapshot.String(), snapshot.Len())
}

func runOfflineWorkflow(b *testing.B, args []string, input string, bytesPerOperation int) {
	b.Helper()
	b.ReportAllocs()
	b.SetBytes(int64(bytesPerOperation))
	ctx := context.Background()
	errOutput := new(bytes.Buffer)
	for b.Loop() {
		if code := cli.Run(ctx, args, strings.NewReader(input), io.Discard, errOutput); code != 0 {
			b.Fatalf("exit %d: %s", code, errOutput)
		}
	}
}

func checkWorkflowFixture(b *testing.B, args []string, input string, target any) {
	b.Helper()
	var out, stderr bytes.Buffer
	if code := cli.Run(context.Background(), args, strings.NewReader(input), &out, &stderr); code != 0 {
		b.Fatalf("fixture failed: %s", &stderr)
	}
	if err := json.Unmarshal(out.Bytes(), target); err != nil {
		b.Fatal(err)
	}
}
