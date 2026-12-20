// Project: Tribunal contributors
// Author: Indrit Zeqiri

package report

import (
	"encoding/xml"
	"io"
)

const (
	junitAssertions = 1
	junitFailed     = 1
)

type junitSuite struct {
	XMLName  xml.Name  `xml:"testsuite"`
	Name     string    `xml:"name,attr"`
	Tests    int       `xml:"tests,attr"`
	Failures int       `xml:"failures,attr"`
	Case     junitCase `xml:"testcase"`
}

type junitCase struct {
	Name    string        `xml:"name,attr"`
	Class   string        `xml:"classname,attr"`
	Failure *junitFailure `xml:"failure,omitempty"`
}

type junitFailure struct {
	Message string `xml:"message,attr"`
}

func WriteJUnit(out io.Writer, assertion CandidateAssertion) error {
	suite := junitSuite{Name: candidateSuite, Tests: junitAssertions, Case: junitCase{Name: candidateAssertionName, Class: candidateClass}}
	if assertion.exceeded() {
		suite.Failures = junitFailed
		suite.Case.Failure = &junitFailure{Message: candidateFailureMessage}
	}
	return xml.NewEncoder(out).Encode(suite)
}
