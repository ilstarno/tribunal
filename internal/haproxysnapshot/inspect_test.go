// Project: Tribunal contributors
// Author: Indrit Zeqiri

package haproxysnapshot

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"strings"
	"testing"
)

const (
	headerFixture   = "global\n"
	socketFixture   = "stats socket /private/mark.sock"
	completeFixture = "# local fixture\r\n\tglobal\t# entrée\r\n" +
		socketFixture + " mode 0660 user private-user group private_group level user\r\n" +
		" stats\tsocket /private/two.sock level operator mode 600\n" +
		" stats socket /private/three.sock level admin # no echo\n" +
		socketFixture + " group staff"
	expectedFixture = `{"version":1,"profile":"haproxy-unix-stats-sockets","user":1,"operator":1,"admin":1,"not_stated":1,"assessment":"configuration-only"}`
	expectedEmpty   = `{"version":1,"profile":"haproxy-unix-stats-sockets","user":0,"operator":0,"admin":0,"not_stated":0,"assessment":"configuration-only"}`
)

func TestHAProxyStatsSocketCounts(t *testing.T) {
	for _, tc := range []struct{ text, result string }{{completeFixture, expectedFixture}, {headerFixture, expectedEmpty}} {
		var out bytes.Buffer
		if err := Inspect(t.Context(), strings.NewReader(tc.text), &out); err != nil || strings.TrimSpace(out.String()) != tc.result {
			t.Fatalf("unexpected report %v, %q", err, &out)
		}
	}
}

func TestHAProxyStatsSocketRejectsUnsupported(t *testing.T) {
	for _, text := range []string{
		"", "# no header", "global operand", headerFixture + "global", headerFixture + "defaults",
		headerFixture + "include /private/settings.cfg", headerFixture + "stats timeout 30s",
		headerFixture + "stats socket 127.0.0.1:1111", headerFixture + "stats socket unix@/private/name.sock",
		headerFixture + "stats socket @private", headerFixture + "stats socket /", headerFixture + "stats socket /private/",
		headerFixture + "stats socket /private//name.sock", headerFixture + "stats socket /private/../name.sock",
		headerFixture + "stats socket './private.sock'", headerFixture + "stats socket \"/private/split name.sock\"",
		headerFixture + "stats socket /private/na\\me.sock", headerFixture + "stats socket $private",
		headerFixture + socketFixture + "# no comment boundary", headerFixture + socketFixture + " level",
		headerFixture + socketFixture + " level Admin", headerFixture + socketFixture + " level not_stated",
		headerFixture + socketFixture + " level admin level operator", headerFixture + socketFixture + " group private group other",
		headerFixture + socketFixture + " mode 0660 mode 0600", headerFixture + socketFixture + " mode 7008",
		headerFixture + socketFixture + " mode 77", headerFixture + socketFixture + " user -private",
		headerFixture + socketFixture + " user a/b", headerFixture + socketFixture + " expose-fd listeners",
		headerFixture + socketFixture + "\rlevel user", headerFixture + socketFixture + "\r",
		headerFixture + socketFixture + "\x00", headerFixture + socketFixture + "\xff",
		completeFixture + "\nfrontend main",
	} {
		reject(t, text)
	}
}

func TestHAProxyStatsSocketBoundsAndCancellation(t *testing.T) {
	sizeBound := headerFixture + strings.Repeat(" ", maxSnapshotBytes-len(headerFixture))
	rowBound := headerFixture + strings.Repeat(socketFixture+"\n", maxDeclarations)
	tokenBound := headerFixture + "stats socket /" + strings.Repeat("p", maxTokenBytes-1)
	for _, text := range []string{sizeBound, rowBound, tokenBound} {
		if err := Inspect(t.Context(), strings.NewReader(text), io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	reject(t, sizeBound+" ")
	reject(t, rowBound+socketFixture)
	reject(t, tokenBound+"p")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := Inspect(ctx, strings.NewReader(completeFixture), io.Discard); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func reject(t *testing.T, input string) {
	t.Helper()
	var out bytes.Buffer
	if err := Inspect(t.Context(), strings.NewReader(input), &out); !errors.Is(err, errSnapshot) || out.Len() != 0 {
		t.Fatalf("expected clean refusal for %q, got %v and %q", input, err, &out)
	}
}

func FuzzInspectGlobalStatsSockets(f *testing.F) {
	f.Add(completeFixture)
	f.Add(headerFixture)
	f.Add(headerFixture + "stats socket /private/ scheme unsupported")
	f.Fuzz(func(t *testing.T, input string) {
		var out bytes.Buffer
		err := Inspect(t.Context(), strings.NewReader(input), &out)
		if err != nil {
			if !errors.Is(err, errSnapshot) || out.Len() != 0 {
				t.Fatalf("unexpected refusal: %v, %q", err, &out)
			}
			return
		}
		var result report
		if err := json.Unmarshal(out.Bytes(), &result, json.RejectUnknownMembers(true)); err != nil ||
			result.Assessment != configurationOnly || result.Profile != profile || result.User+result.Operator+result.Admin+result.NotStated > maxDeclarations {
			t.Fatalf("unexpected result: %v, %q", err, &out)
		}
	})
}
