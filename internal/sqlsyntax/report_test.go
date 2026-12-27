// Project: Tribunal contributors
// Author: Indrit Zeqiri

package sqlsyntax

import (
	"encoding/hex"
	"testing"

	"github.com/odvcencio/gotreesitter/grammars/sql"
)

func TestGrammarIdentity(t *testing.T) {
	digest, ok := sql.Language().GrammarBlobSHA256()
	if !ok || hex.EncodeToString(digest[:]) != sql.BlobSHA256 {
		t.Fatal("grammar identity does not match the linked blob")
	}
}
