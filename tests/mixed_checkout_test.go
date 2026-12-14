// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"strings"
	"testing"
)

const (
	pyCase       = "import subprocess\nsubprocess.run(['tool'], shell=True)\n"
	pyCorrected  = "import subprocess\nsubprocess.run(['tool'], shell=False)\n"
	jsCase       = "import https from 'node:https';\nhttps.request({rejectUnauthorized: false});\n"
	jsCorrected  = "import https from 'node:https';\nhttps.request({rejectUnauthorized: true});\n"
	tsCase       = "import https from 'node:https';\nconst enabled: boolean = true;\nhttps.get({rejectUnauthorized: false});\n"
	tsCorrected  = "import https from 'node:https';\nconst enabled: boolean = true;\nhttps.get({rejectUnauthorized: true});\n"
	tsxCase      = "import https from 'node:https';\nconst node = <main/>;\nhttps.request({rejectUnauthorized: false});\n"
	tsxCorrected = "import https from 'node:https';\nconst node = <main/>;\nhttps.request({rejectUnauthorized: true});\n"
)

func TestNativeMixedLanguageCheckout(t *testing.T) {
	root := t.TempDir()
	fixtures := []struct{ path, source, fix, rule string }{
		{"app.py", pyCase, pyCorrected, "python.security.subprocess-shell-enabled"},
		{"client.js", jsCase, jsCorrected, "javascript.security.https-certificate-verification-disabled"},
		{"client.ts", tsCase, tsCorrected, "javascript.security.https-certificate-verification-disabled"},
		{"client.tsx", tsxCase, tsxCorrected, "javascript.security.https-certificate-verification-disabled"},
	}
	for _, f := range fixtures {
		writeFixture(t, root, f.path, f.source)
	}
	docket := runOK(t, []string{"scan", root}, "")
	for _, f := range fixtures {
		if !strings.Contains(docket, `"rule":"`+f.rule+`","path":"`+f.path+`"`) {
			t.Fatal(docket)
		}
		writeFixture(t, root, f.path, f.fix)
	}
	writeFixture(t, root, "sample.py", "# subprocess.run(['tool'], shell=True)\n")
	writeFixture(t, root, "sample.js", "const note = 'https.get({rejectUnauthorized: false})';\n")
	if fixed := runOK(t, []string{"scan", root}, ""); fixed != empty {
		t.Fatal(fixed)
	}
}

func TestMalformedStructuredSourceIsNotReportedAsClean(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "client.py", "def f(\n")
	runRejected(t, []string{"scan", root}, "")
}
