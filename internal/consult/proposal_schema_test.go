// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import (
	"bytes"
	"encoding/json/v2"
	"reflect"
	"testing"
)

func TestProposalSchemaMatchesResponseFields(t *testing.T) {
	var out bytes.Buffer
	if err := WriteProposalSchema(&out); err != nil {
		t.Fatal(err)
	}
	var decoded proposalSchema
	if err := json.Unmarshal(out.Bytes(), &decoded, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	if decoded.Properties[proposalVersionField].Constant != float64(version) ||
		decoded.If.Properties[proposalAssessmentField].Constant != string(likelyIssue) {
		t.Fatal("schema version or conditional assessment differs from the wire protocol")
	}
	wire := reflect.TypeFor[response]()
	if len(decoded.Properties) != wire.NumField() {
		t.Fatal("the proposal schema and response have different field counts")
	}
	for slot := range wire.Fields() {
		if _, ok := decoded.Properties[slot.Tag.Get("json")]; !ok {
			t.Fatalf("schema lacks response field %v", slot.Name)
		}
	}
}
