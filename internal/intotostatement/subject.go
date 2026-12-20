// Project: Tribunal contributors
// Author: Indrit Zeqiri

package intotostatement

import (
	"encoding/json/jsontext"
	"regexp"

	"github.com/ilstarno/tribunal/internal/snapshotjson"
)

const (
	nameKey              = "name"
	uriKey               = "uri"
	digestKey            = "digest"
	contentKey           = "content"
	downloadLocationKey  = "downloadLocation"
	mediaTypeKey         = "mediaType"
	annotationsKey       = "annotations"
	algorithmKey         = "sha256"
	profileDigestPattern = "^[a-f0-9]{64}$"
	singleDigest         = 1
)

var digestPattern = regexp.MustCompile(profileDigestPattern)

func validSubject(raw jsontext.Value) bool {
	fields, ok := snapshotjson.Object(raw, nameKey, uriKey, digestKey, contentKey, downloadLocationKey, mediaTypeKey, annotationsKey)
	if !ok {
		return false
	}
	digest, ok := snapshotjson.Object(fields[digestKey], algorithmKey)
	if !ok || len(digest) != singleDigest {
		return false
	}
	value, _ := snapshotjson.String(digest[algorithmKey])
	return digestPattern.MatchString(value)
}
