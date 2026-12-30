package microservices

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strings"
	"sync"
	"time"
)

// hostLookupLimit is how long a name lookup may take while another host is left to try. A
// container on the host network asks the DNS of the site for the Edgelet name, and a DNS that
// does not answer would otherwise use up the whole request timeout.
const hostLookupLimit = 2 * time.Second

// hostSelector decides in which order the EdgeletAPI hosts are tried. It remembers the host that
// EdgeletAPI answered on last. The HTTP and websocket clients of one EdgeletAPIClient share it.
type hostSelector struct {
	hosts       []string
	lookupLimit time.Duration
	lookup      func(ctx context.Context, host string) ([]string, error)

	mu      sync.Mutex
	working string
}

func newHostSelector(options ClientOptions) *hostSelector {
	return &hostSelector{
		hosts:       options.requestHosts(),
		lookupLimit: min(hostLookupLimit, options.RequestTimeout, options.WSHandshakeTimeout),
		lookup:      net.DefaultResolver.LookupHost,
	}
}

// try calls attempt for one host after the other until one answers. attempt returns whether
// EdgeletAPI answered, which includes an answer that is an error, such as 401.
func (selector *hostSelector) try(purpose string, attempt func(host string) (answered bool, err error)) error {
	selector.mu.Lock()
	working := selector.working
	selector.mu.Unlock()

	hosts := make([]string, 0, len(selector.hosts))
	if working != "" {
		hosts = append(hosts, working)
	}
	for _, host := range selector.hosts {
		if host != working {
			hosts = append(hosts, host)
		}
	}

	var lastErr error
	var slowLookups []string
	for idx, host := range hosts {
		hasNext := idx < len(hosts)-1
		if host != working && len(hosts) > 1 {
			if err := selector.checkLookup(host); err != nil {
				lastErr = err
				var dnsErr *net.DNSError
				if errors.As(err, &dnsErr) && dnsErr.IsTimeout {
					slowLookups = append(slowLookups, host)
				}
				if hasNext {
					logger.Println("WARN: failed to look up host", host, "for", purpose, "trying next host:", err)
				}
				continue
			}
		}
		answered, err := attempt(host)
		if answered {
			selector.remember(host)
			return err
		}
		lastErr = err
		if !isRetriableHostError(err) {
			return err
		}
		if hasNext {
			logger.Println("WARN: failed to reach host", host, "for", purpose, "trying next host:", err)
		}
	}

	// A name may be right and its DNS only slow, so try it again with the full timeout of the
	// request. This is pointless after an answer on 127.0.0.1: the Edgelet name leads to the same
	// Edgelet, which is not running at the moment.
	if working != FallbackHostLocal {
		for _, host := range slowLookups {
			answered, err := attempt(host)
			if answered {
				selector.remember(host)
				return err
			}
			lastErr = err
		}
	}
	return lastErr
}

func (selector *hostSelector) remember(host string) {
	selector.mu.Lock()
	defer selector.mu.Unlock()
	selector.working = host
}

// checkLookup returns an error when the name of host can't be looked up within the limit.
func (selector *hostSelector) checkLookup(host string) error {
	if _, err := netip.ParseAddr(strings.Trim(host, "[]")); err == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), selector.lookupLimit)
	defer cancel()
	if _, err := selector.lookup(ctx, host); err != nil {
		return fmt.Errorf("host lookup failed: %w", err)
	}
	return nil
}
