// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reviewpack

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"io"

	"github.com/ilstarno/tribunal/internal/document/xmltree"
	"github.com/ilstarno/tribunal/internal/reviewmeta"
)

func Inspect(ctx context.Context, expected string, in io.Reader, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(expected) != sha256.Size*2 {
		return ErrDigest
	}
	decoded, err := hex.DecodeString(expected)
	if err != nil || hex.EncodeToString(decoded) != expected {
		return ErrDigest
	}
	body, err := io.ReadAll(io.LimitReader(in, maxPackageBytes+1))
	if err != nil {
		return err
	}
	if len(body) > maxPackageBytes {
		return ErrPackage
	}
	actual := sha256.Sum256(body)
	if !bytes.Equal(decoded, actual[:]) {
		return ErrDigest
	}
	root, err := xmltree.Load(ctx, bytes.NewReader(body))
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		return ErrPackage
	}
	catalog, err := reviewmeta.Load()
	if err != nil {
		return err
	}
	pack, err := readManifest(ctx, root, catalog)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return json.MarshalWrite(out, report{
		Version: schemaVersion, PackageID: pack.ID, Revision: pack.Revision, Digest: expected,
		RuleReferences: pack.Rules, AdvisoryReferences: pack.Advisories, Activation: metadataOnly,
	})
}
