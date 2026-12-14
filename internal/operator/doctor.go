// Project: Tribunal contributors
// Author: Indrit Zeqiri

package operator

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
)

const (
	diagnosticVersion = 1
	checkoutDirectory = "."
	checkoutReady     = "checkout-readable"
)

func Doctor(ctx context.Context, checkout string, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	root, err := os.OpenRoot(checkout)
	if err != nil {
		return fmt.Errorf("doctor: open checkout: %w", err)
	}
	defer root.Close()
	dir, err := root.Open(checkoutDirectory)
	if err != nil {
		return fmt.Errorf("doctor: read checkout: %w", err)
	}
	defer dir.Close()
	_, err = dir.ReadDir(1)
	if err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("doctor: list checkout: %w", err)
	}
	digest, err := executableDigest()
	if err != nil {
		return fmt.Errorf("doctor: identify installed executable: %w", err)
	}
	return json.MarshalWrite(out, diagnostic{Version: diagnosticVersion, Checkout: checkout, Status: checkoutReady, ExecutableSHA256: digest})
}
