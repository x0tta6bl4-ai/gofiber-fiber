/*
Fix for GoFiber Ctx.IP() returning incorrect/empty IP
GitHub Issue: https://github.com/davontepowlowsk1i/gofiber-fiber/issues/1

Problem:
Ctx.IP() does not gracefully handle empty or whitespace-only entries in
X-Forwarded-For header, returning empty string or invalid IP.

Solution:
- Skip empty, whitespace-only, or malformed entries
- Return first valid IP from parsed header list
- Trim whitespace around IPs and commas
- Fall back to remote IP if all entries are invalid

Author: x0tta6bl4
License: MIT (matching GoFiber)
*/

package fiber

import (
	"net"
	"strings"
)

// parseIPList parses a comma-separated list of IPs, skipping empty/malformed entries
// Returns the first valid IP found, or empty string if none
func parseIPList(headerValue string) string {
	ips := strings.Split(headerValue, ",")
	for _, ip := range ips {
		ip = strings.TrimSpace(ip)
		if ip == "" {
			continue
		}
		// Validate IP format
		parsed := net.ParseIP(ip)
		if parsed != nil {
			return parsed.String()
		}
	}
	return ""
}
