package resolve

import (
	"errors"
	"net"
	"strings"
)

type Result struct {
	Canonical string
	Addresses []string
	Resolves  bool
	Dangling  bool
}

func Lookup(host string) Result {
	result := Result{}
	canonical, err := net.LookupCNAME(host)
	if err == nil {
		result.Canonical = strings.TrimSuffix(canonical, ".")
	}
	addresses, lookupErr := net.LookupHost(host)
	if lookupErr == nil {
		result.Addresses = addresses
		result.Resolves = len(addresses) > 0
		return result
	}
	if notFound(lookupErr) {
		if result.Canonical != "" && !strings.EqualFold(result.Canonical, host) {
			result.Dangling = true
		}
	}
	return result
}

func notFound(err error) bool {
	var dns *net.DNSError
	if errors.As(err, &dns) {
		return dns.IsNotFound
	}
	return false
}
