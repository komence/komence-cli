// Package settings holds what a person sets: the address of the API and where the access is kept.
package settings

import (
	"errors"
	"net"
	"net/url"
	"strings"
)

// DefaultAddress is the address of production in the contract. It becomes
// `https://app.komence.io/api/v2` when the site moves; sign-ins stay good (see Place).
const DefaultAddress = "https://next.komence.io/api/v2"

// onePlace lists the hosts that are one Komence under two names. An access given under one is
// good under the other, and may be sent there: nothing else ever widens where it goes.
var onePlace = map[string]string{"app.komence.io": "next.komence.io"}

// ParseAddress accepts an API address: `https` only, but for a server of this computer.
func ParseAddress(written string) (*url.URL, error) {
	address, err := url.Parse(strings.TrimRight(strings.TrimSpace(written), "/"))
	if err != nil || address.Host == "" {
		return nil, errors.New("the API address is not a full address, like " + DefaultAddress)
	}
	if address.User != nil || address.RawQuery != "" || address.Fragment != "" {
		return nil, errors.New("the API address holds only a host and a path, like " + DefaultAddress)
	}
	if !IsSafe(address) {
		return nil, errors.New("the API address must start with https://")
	}
	address.Host = strings.ToLower(address.Host)
	return address, nil
}

// IsSafe tells whether an access may travel to this address.
func IsSafe(address *url.URL) bool {
	if address.Scheme == "https" {
		return true
	}
	ip := net.ParseIP(address.Hostname())
	return address.Scheme == "http" && (address.Hostname() == "localhost" || ip != nil && ip.IsLoopback())
}

// Place names the Komence an address belongs to. A sign-in is kept under it.
func Place(address *url.URL) string {
	host := strings.ToLower(address.Host)
	if first, ok := onePlace[host]; ok {
		return first
	}
	return host
}
