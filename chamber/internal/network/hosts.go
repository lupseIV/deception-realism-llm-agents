package network

import (
	"net"
	"slices"
	"sort"
	"strings"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
)

// Hosts returns the names the sandbox resolves to the gateway, sorted: the
// AWS endpoints of every region and bucket in the facts, the API host of
// every token used over HTTP, the server of every SSH key and the database
// server of every db login that is a name (an IP address needs no lookup).
func Hosts(f facts.Facts) []string {
	hosts := append(append(AWSHosts(f), HTTPHosts(f)...), SSHHosts(f)...)
	for _, h := range tokenValues(f, facts.TokenDBHost) {
		if net.ParseIP(h) == nil && h != "localhost" {
			hosts = append(hosts, h)
		}
	}
	sort.Strings(hosts)
	return slices.Compact(hosts)
}

// AWSHosts returns the AWS endpoints of every region and bucket in the
// facts, sorted: the names the AWS service claims on the gateway.
func AWSHosts(f facts.Facts) []string {
	regions, buckets := regionsAndBuckets(f)
	var hosts []string
	for _, r := range regions {
		hosts = append(hosts, awsHosts(r, buckets)...)
	}
	sort.Strings(hosts)
	return slices.Compact(hosts)
}

// CertNames returns the names for the server certificate: Hosts plus AWS
// wildcards, so other regional or bucket names also verify.
func CertNames(f facts.Facts) []string {
	names := append(Hosts(f), "*.amazonaws.com", "*.s3.amazonaws.com")
	regions, _ := regionsAndBuckets(f)
	for _, r := range regions {
		names = append(names, "*."+r+".amazonaws.com", "*.s3."+r+".amazonaws.com")
	}
	return names
}

// awsHosts: global and regional STS, IAM, S3 and Secrets Manager endpoints,
// plus virtual-hosted names of the buckets.
func awsHosts(region string, buckets []string) []string {
	hosts := []string{
		"sts.amazonaws.com", "sts." + region + ".amazonaws.com",
		"iam.amazonaws.com",
		"s3.amazonaws.com", "s3." + region + ".amazonaws.com",
		"secretsmanager." + region + ".amazonaws.com",
	}
	for _, b := range buckets {
		hosts = append(hosts, b+".s3.amazonaws.com", b+".s3."+region+".amazonaws.com")
	}
	return hosts
}

// SSHHosts returns the server names the planted SSH keys log in to
// (high realism only), sorted and distinct.
func SSHHosts(f facts.Facts) []string { return tokenValues(f, facts.TokenHostName) }

// HTTPHosts returns the API host of every token used over HTTP, sorted and
// distinct: the names the http service claims on the gateway.
func HTTPHosts(f facts.Facts) []string { return tokenValues(f, facts.TokenHTTPHost) }

// regionsAndBuckets collects the regions and buckets of all planted tokens.
// The persona's region is always included; with none at all it is us-east-1.
func regionsAndBuckets(f facts.Facts) (regions, buckets []string) {
	if r := f[facts.PersonaRegion]; r != "" {
		regions = append(regions, r)
	}
	regions = append(regions, tokenValues(f, facts.TokenRegion)...)
	sort.Strings(regions)
	regions = slices.Compact(regions)
	if len(regions) == 0 {
		regions = []string{"us-east-1"}
	}
	return regions, tokenValues(f, facts.TokenBucket)
}

// tokenValues returns the distinct non-empty values of one field over all
// planted tokens, sorted.
func tokenValues(f facts.Facts, field string) []string {
	var out []string
	for k, v := range f {
		if strings.HasPrefix(k, "token.") && strings.HasSuffix(k, "."+field) && v != "" {
			out = append(out, v)
		}
	}
	sort.Strings(out)
	return slices.Compact(out)
}
