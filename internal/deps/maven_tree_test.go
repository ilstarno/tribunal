// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

const (
	mavenTreeTestRoot     = `"groupId":"org.sample","artifactId":"app","version":"1.0-SNAPSHOT","type":"pom","scope":"","classifier":"","optional":"false"`
	mavenTreeTestDirect   = `"groupId":"org.example","artifactId":"direct","version":"1.2.3","type":"jar","scope":"provided","classifier":"","optional":"false"`
	mavenTreeTestNested   = `"groupId":"org.example","artifactId":"transitive","version":"2.1.0.Final","type":"jar","scope":"runtime","classifier":"","optional":"true"`
	mavenTreeTestPositive = `{` + mavenTreeTestRoot + `,"children":[{` + mavenTreeTestDirect + `,"children":[{` + mavenTreeTestNested + `}]},{` + mavenTreeTestNested + `}]}`
)

func TestReadMavenTreeInventory(t *testing.T) {
	rows, err := ReadMavenTree(strings.NewReader(mavenTreeTestPositive))
	want := []Dependency{
		{Ecosystem: Maven, Name: "org.example:direct", Version: "1.2.3", Locator: "org.example:direct:1.2.3", Evidence: Resolved},
		{Ecosystem: Maven, Name: "org.example:transitive", Version: "2.1.0.Final", Locator: "org.example:transitive:2.1.0.Final", Evidence: Resolved},
	}
	if err != nil || len(rows) != len(want) {
		t.Fatalf("got %+v, %v; want %+v", rows, err, want)
	}
	for i := range want {
		if rows[i] != want[i] {
			t.Fatalf("got row %+v; want %+v", rows[i], want[i])
		}
	}
	if rows, err = ReadMavenTree(strings.NewReader("{" + mavenTreeTestRoot + "}")); err != nil || len(rows) != 0 {
		t.Fatalf("root without dependencies returned %+v, %v", rows, err)
	}
}

func TestReadMavenTreeRejectsInvalidOrUnsupportedNodes(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  error
	}{
		{"duplicate field", strings.Replace(mavenTreeTestPositive, mavenTreeTestDirect, mavenTreeTestDirect+`,"version":"1.2.3"`, 1), ErrMavenTreeInvalid},
		{"multiple modules", mavenTreeTestPositive + "{}", ErrMavenTreeInvalid},
		{"invalid tail", mavenTreeTestPositive + "bad", ErrMavenTreeInvalid},
		{"nested conflict", strings.Replace(mavenTreeTestPositive, "2.1.0.Final", "3.6.0", 1), ErrMavenTreeInvalid},
		{"omission placeholder", strings.Replace(mavenTreeTestPositive, mavenTreeTestNested, "", 1), ErrMavenTreeInvalid},
		{"unknown field", strings.Replace(mavenTreeTestPositive, mavenTreeTestNested, mavenTreeTestNested+`,"omitted":true`, 1), ErrMavenTreeInvalid},
		{"missing optional", strings.Replace(mavenTreeTestPositive, `,"optional":"true"`, "", 1), ErrMavenTreeInvalid},
		{"boolean optional", strings.Replace(mavenTreeTestPositive, `"optional":"true"`, `"optional":true`, 1), ErrMavenTreeInvalid},
		{"null array", "{" + mavenTreeTestRoot + `,"children":null}`, ErrMavenTreeInvalid},
		{"classified jar", strings.Replace(mavenTreeTestPositive, mavenTreeTestDirect, strings.Replace(mavenTreeTestDirect, `"classifier":""`, `"classifier":"sources"`, 1), 1), ErrMavenTreeUnsupported},
		{"system scope", strings.Replace(mavenTreeTestPositive, `"scope":"provided"`, `"scope":"system"`, 1), ErrMavenTreeUnsupported},
		{"non-jar type", strings.Replace(mavenTreeTestPositive, `"type":"jar"`, `"type":"war"`, 1), ErrMavenTreeUnsupported},
		{"snapshot dependency", strings.Replace(mavenTreeTestPositive, "1.2.3", "1.2.3-SNAPSHOT", 1), ErrMavenTreeUnsupported},
		{"dynamic version", strings.Replace(mavenTreeTestPositive, "1.2.3", "[1.2.3,)", 1), ErrMavenTreeUnsupported},
		{"size cap", strings.Repeat(" ", mavenTreeMaxBytes+1), ErrMavenTreeLimit},
		{"duplicate rows count toward cap", "{" + mavenTreeTestRoot + `,"children":[` + strings.Repeat("{"+mavenTreeTestDirect+"},", mavenTreeMaxRows) + "{" + mavenTreeTestDirect + "}]}", ErrMavenTreeLimit},
		{"depth cap", makeMavenTestDeep(), ErrMavenTreeLimit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows, err := ReadMavenTree(strings.NewReader(tc.input))
			if rows != nil || !errors.Is(err, tc.want) {
				t.Fatalf("got %d rows and %v; want no rows and %v", len(rows), err, tc.want)
			}
		})
	}
}

func makeMavenTestDeep() string {
	var tree strings.Builder
	tree.WriteString("{" + mavenTreeTestRoot + `,"children":[`)
	for i := range mavenTreeMaxDepth + 1 {
		node := strings.Replace(mavenTreeTestDirect, "direct", fmt.Sprintf("child%d", i), 1)
		tree.WriteString("{" + node)
		if i < mavenTreeMaxDepth {
			tree.WriteString(`,"children":[`)
		}
	}
	tree.WriteString("}")
	tree.WriteString(strings.Repeat("]}", mavenTreeMaxDepth+1))
	return tree.String()
}

func FuzzReadMavenTree(f *testing.F) {
	f.Add(mavenTreeTestPositive)
	f.Add("{" + mavenTreeTestRoot + "}")
	f.Add(`{"groupId":"sample","groupId":"duplicate"}`)
	f.Add(`null`)
	f.Fuzz(func(t *testing.T, input string) {
		rows, err := ReadMavenTree(strings.NewReader(input))
		if err != nil {
			if rows != nil {
				t.Fatal("partial dependency inventory after error")
			}
			return
		}
		for i, row := range rows {
			if row.Ecosystem != Maven || row.Evidence != Resolved || row.Name == "" || row.Version == "" {
				t.Fatalf("invalid accepted row: %+v", row)
			}
			if i > 0 && rows[i-1].Name >= row.Name {
				t.Fatalf("unsorted or duplicate accepted row: %+v", row)
			}
		}
	})
}
