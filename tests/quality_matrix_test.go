// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"fmt"
	"testing"
)

type qualityLabel string

const (
	qualityViolation qualityLabel = "violation"
	qualitySatisfied qualityLabel = "satisfied-in-trace"
	qualityUncertain qualityLabel = "inconclusive"
	qualityAbsent    qualityLabel = "not-observed"
)

const (
	violationIndex = iota
	satisfiedIndex
	uncertainIndex
	absentIndex
	qualityOutcomeCount
)

type qualityMatrix [qualityOutcomeCount][qualityOutcomeCount]int

func qualityIndex(label qualityLabel) (int, bool) {
	switch label {
	case qualityViolation:
		return violationIndex, true
	case qualitySatisfied:
		return satisfiedIndex, true
	case qualityUncertain:
		return uncertainIndex, true
	case qualityAbsent:
		return absentIndex, true
	default:
		return 0, false
	}
}

func (m *qualityMatrix) record(expected, observed qualityLabel) bool {
	row, validExpected := qualityIndex(expected)
	column, validObserved := qualityIndex(observed)
	if !validExpected || !validObserved {
		return false
	}
	m[row][column]++
	return true
}

func (m qualityMatrix) expected(row int) int {
	total := 0
	for _, count := range m[row] {
		total += count
	}
	return total
}

func (m qualityMatrix) observed(column int) int {
	total := 0
	for _, row := range m {
		total += row[column]
	}
	return total
}

func (m *qualityMatrix) add(other qualityMatrix) {
	for row := range m {
		for column, count := range other[row] {
			m[row][column] += count
		}
	}
}

func (m qualityMatrix) counts() (matched, total int) {
	for row := range m {
		matched += m[row][row]
		total += m.expected(row)
	}
	return matched, total
}

func (m qualityMatrix) summary() string {
	tp := m[violationIndex][violationIndex]
	precision := qualityRatio(tp, m.observed(violationIndex))
	recall := qualityRatio(tp, m.expected(violationIndex))
	matched, total := m.counts()
	return fmt.Sprintf("exact=%d/%d precision=%s recall=%s missed=%d unexpected=%d matrix=%v", matched, total,
		precision, recall, m.expected(violationIndex)-tp, m.observed(violationIndex)-tp, m)
}

func qualityRatio(numerator, denominator int) string {
	if denominator == 0 {
		return "n/a"
	}
	return fmt.Sprintf("%d/%d (%.4f)", numerator, denominator, float64(numerator)/float64(denominator))
}

func TestQualityMatrixRejectsUnknownAndCountsDisagreement(t *testing.T) {
	var m qualityMatrix
	for _, pair := range [][2]qualityLabel{
		{qualityViolation, qualityViolation},
		{qualityViolation, qualityUncertain},
		{qualityUncertain, qualityViolation},
		{qualitySatisfied, qualitySatisfied},
		{qualityAbsent, qualityUncertain},
	} {
		if !m.record(pair[0], pair[1]) {
			t.Fatal("valid pair refused")
		}
	}
	before := m
	const invalid qualityLabel = "unknown"
	if m.record(invalid, qualityViolation) || m.record(qualityViolation, invalid) || m != before {
		t.Fatal("unknown labels changed the matrix")
	}
	matched, total := m.counts()
	if matched != 2 || total != 5 || m.expected(violationIndex) != 2 || m.observed(violationIndex) != 2 {
		t.Fatal(m.summary())
	}
	const expected = "1/2 (0.5000)"
	const unavailable = "n/a"
	if qualityRatio(1, 2) != expected || qualityRatio(0, 0) != unavailable {
		t.Fatal("invalid ratio or empty denominator")
	}
	var combined qualityMatrix
	combined.add(m)
	combined.add(m)
	if matched, total := combined.counts(); matched != 4 || total != 10 {
		t.Fatal(combined.summary())
	}
}
