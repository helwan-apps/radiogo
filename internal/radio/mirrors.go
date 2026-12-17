package radio

import (
	"context"
	"math/rand"
	"net"
	"strings"
	"time"
)

const mirrorSuffix = ".api.radio-browser.info"

// Used when DNS discovery fails (offline resolver, firewall, ...).
var fallbackMirrors = []string{
	"de1.api.radio-browser.info",
	"de2.api.radio-browser.info",
	"fi1.api.radio-browser.info",
	"nl1.api.radio-browser.info",
}

// discoverMirrors resolves all.api.radio-browser.info and reverse-resolves
// every address to get the list of live API servers, as the project asks.
func discoverMirrors(ctx context.Context) []string {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	seen := map[string]bool{}
	var hosts []string

	ips, err := net.DefaultResolver.LookupIPAddr(ctx, "all"+mirrorSuffix)
	if err == nil {
		for _, ip := range ips {
			names, err := net.DefaultResolver.LookupAddr(ctx, ip.String())
			if err != nil {
				continue
			}
			for _, n := range names {
				n = strings.TrimSuffix(n, ".")
				if strings.HasSuffix(n, mirrorSuffix) && !seen[n] {
					seen[n] = true
					hosts = append(hosts, n)
				}
			}
		}
	}

	rand.Shuffle(len(hosts), func(i, j int) { hosts[i], hosts[j] = hosts[j], hosts[i] })

	for _, f := range fallbackMirrors {
		if !seen[f] {
			hosts = append(hosts, f)
		}
	}
	return hosts
}
