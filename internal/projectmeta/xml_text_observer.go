// Project: Tribunal contributors
// Author: Indrit Zeqiri

package projectmeta

type xmlTextObserver struct {
	selectPath func(xmlPath) bool
	observe    func(string)
}
