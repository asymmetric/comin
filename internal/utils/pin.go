package utils

import (
	"fmt"
	"net"
	"net/url"
)

// CheckPinURL returns an error if a niks3 pin can't be securely fetched
// from this URL. A pin is not signed and decides what is deployed: plain
// HTTP is only accepted on the loopback interface.
func CheckPinURL(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return err
	}
	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("the URL '%s' has no host", u.Redacted())
	}
	if u.Scheme == "https" {
		return nil
	}
	if u.Scheme == "http" && (host == "localhost" || net.ParseIP(host).IsLoopback()) {
		return nil
	}
	return fmt.Errorf("the URL '%s' must use https", u.Redacted())
}
