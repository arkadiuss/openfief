package main

import (
	"errors"
	"fmt"
	"regexp"
)

// errBadConfig reports a config the manifest's schema would refuse. It names the
// field and never a value.
var errBadConfig = errors.New("invalid config")

// rawConfig is the plugin's configuration as OPENFIEF_CONFIG holds it. Every
// field is optional, and a plugin with no config at all runs as it always did.
type rawConfig struct {
	// TurnstileSiteKey and TurnstileVerifyURL turn Cloudflare Turnstile on in
	// front of the Ask box's model (D-208): the public key of the widget made for
	// the Ask box's host, and Cloudflare's siteverify URL, whose host the grant
	// approves for egress (egressFromConfig, D-75). Both or neither; the secret
	// key is the instance's Secret ui--turnstile-secret, never config.
	TurnstileSiteKey   string `json:"turnstileSiteKey"`
	TurnstileVerifyURL string `json:"turnstileVerifyUrl"`
	// ClientEvents turns the pages' reports about themselves off when it is false
	// (D-227); unset is on.
	ClientEvents *bool `json:"clientEvents"`
}

// clientEventsOff reports whether the config turns the pages' reports off.
func (r *rawConfig) clientEventsOff() bool {
	return r.ClientEvents != nil && !*r.ClientEvents
}

// siteKeyPattern is what Cloudflare's site keys look like: a digit and an x, then
// letters, digits, underscores and dashes ("0x4AAAA..." for a real widget,
// "1x00000000000000000000AA" for the always-passing test key). A placeholder
// fails it, so an unset key never reaches a page.
var siteKeyPattern = regexp.MustCompile(`^[0-3]x[A-Za-z0-9_-]{8,64}$`)

// turnstileOn reports whether the config turns Turnstile on, and an error
// wrapping errBadConfig for one that sets only half of it or a site key that is
// not one.
func (r *rawConfig) turnstileOn() (bool, error) {
	switch {
	case r.TurnstileSiteKey == "" && r.TurnstileVerifyURL == "":
		return false, nil
	case r.TurnstileSiteKey == "" || r.TurnstileVerifyURL == "":
		return false, fmt.Errorf("%w: turnstileSiteKey and turnstileVerifyUrl are set together", errBadConfig)
	case !siteKeyPattern.MatchString(r.TurnstileSiteKey):
		return false, fmt.Errorf("%w: turnstileSiteKey is a Turnstile site key", errBadConfig)
	}
	return true, nil
}
