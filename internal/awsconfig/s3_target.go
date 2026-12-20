// Project: Tribunal contributors
// Author: Indrit Zeqiri

package awsconfig

import (
	"net"
	"regexp"
	"strings"
)

const (
	commercialScheme   = "https"
	s3HostPrefix       = "s3."
	commercialSuffix   = ".amazonaws.com"
	s3PathPrefix       = "/"
	validRegion        = `^(af|ap|ca|eu|il|me|mx|sa|us)-[a-z]+-[1-9][0-9]?$`
	validBucketLabel   = `^[a-z0-9](?:[a-z0-9-]*[a-z0-9])?$`
	ownerDigits        = 12
	minBucketBytes     = 3
	maxBucketBytes     = 63
	maxRegionBytes     = 24
	digits             = "0123456789"
	labelSeparator     = "."
	bucketIDNPrefix    = "xn--"
	bucketOldPrefix    = "sthree-"
	bucketDemoPrefix   = "amzn-s3-demo-"
	accessPointSuffix  = "-s3alias"
	objectLambdaSuffix = "--ol-s3"
	multiRegionSuffix  = ".mrap"
	directorySuffix    = "--x-s3"
	tableSuffix        = "--table-s3"
)

var (
	regionPattern = regexp.MustCompile(validRegion)
	labelPattern  = regexp.MustCompile(validBucketLabel)
)

type s3Target struct {
	region string
	bucket string
	owner  string
}

func parseS3Target(region, bucket, owner string) (s3Target, bool) {
	if len(region) > maxRegionBytes || !regionPattern.MatchString(region) ||
		len(owner) != ownerDigits || strings.Trim(owner, digits) != "" || !supportedBucket(bucket) {
		return s3Target{}, false
	}
	return s3Target{region: region, bucket: bucket, owner: owner}, true
}

func supportedBucket(bucket string) bool {
	if len(bucket) < minBucketBytes || len(bucket) > maxBucketBytes || net.ParseIP(bucket) != nil ||
		strings.HasPrefix(bucket, bucketIDNPrefix) || strings.HasPrefix(bucket, bucketOldPrefix) ||
		strings.HasPrefix(bucket, bucketDemoPrefix) || strings.HasSuffix(bucket, accessPointSuffix) ||
		strings.HasSuffix(bucket, objectLambdaSuffix) || strings.HasSuffix(bucket, multiRegionSuffix) ||
		strings.HasSuffix(bucket, directorySuffix) || strings.HasSuffix(bucket, tableSuffix) {
		return false
	}
	for label := range strings.SplitSeq(bucket, labelSeparator) {
		if !labelPattern.MatchString(label) {
			return false
		}
	}
	return true
}

func (t s3Target) host() string {
	return s3HostPrefix + t.region + commercialSuffix
}
