// Project: Tribunal contributors
// Author: Indrit Zeqiri

package gcsconfig

import (
	"net"
	"regexp"
	"strings"
)

const (
	minBucketBytes    = 3
	maxBucketBytes    = 222
	maxBucketLabel    = 63
	bucketNamePattern = `^[a-z0-9][a-z0-9_.-]*[a-z0-9]$`
)

var bucketPattern = regexp.MustCompile(bucketNamePattern)

func validBucket(name string) bool {
	if len(name) < minBucketBytes || len(name) > maxBucketBytes || !bucketPattern.MatchString(name) || net.ParseIP(name) != nil {
		return false
	}
	for label := range strings.SplitSeq(name, ".") {
		if len(label) == 0 || len(label) > maxBucketLabel {
			return false
		}
	}
	return true
}
