// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import "os"

type walkState struct {
	root     *os.Root
	files    int
	bytes    int
	entries  int
	findings []finding
}
