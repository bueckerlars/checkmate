package main

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"checkmate/internal/adapter/httpapi"
	"checkmate/internal/adapter/ntfy"
)

// Every variable is documented in .env.example and in the README.
const envPrefix = "CHECKMATE_"

type config struct {
	listenAddr   string
	databasePath string
	stockfish    string // program to run
	ntfy         ntfy.Client
	logLevel     slog.Level
	logFormat    string
	http         httpapi.Config
}

// loadConfig reads the environment through getenv and reports all invalid
// values at once. An empty variable counts as not set.
func loadConfig(getenv func(string) string) (c config, err error) {
	get := func(name, fallback string) string { return cmp.Or(getenv(envPrefix+name), fallback) }
	invalid := func(name, want string) {
		err = errors.Join(err, fmt.Errorf("%s%s=%q is invalid: use %s", envPrefix, name, get(name, ""), want))
	}

	c.listenAddr = get("LISTEN_ADDR", ":8080")
	c.databasePath = get("DATABASE_PATH", "checkmate.db")

	c.stockfish = get("STOCKFISH_PATH", "stockfish")
	c.ntfy = ntfy.Client{Server: get("NTFY_URL", "https://ntfy.sh"), Token: get("NTFY_TOKEN", ""), App: get("URL", "")}
	if !isWebAddress(c.ntfy.Server) {
		invalid("NTFY_URL", "an address such as https://ntfy.sh")
	}
	if c.ntfy.App != "" && !isWebAddress(c.ntfy.App) {
		invalid("URL", "the address of this app, such as https://chess.example.com")
	}

	if c.logLevel.UnmarshalText([]byte(get("LOG_LEVEL", "info"))) != nil {
		invalid("LOG_LEVEL", "debug, info, warn or error")
	}
	c.logFormat = get("LOG_FORMAT", "text")
	if c.logFormat != "text" && c.logFormat != "json" {
		invalid("LOG_FORMAT", "text or json")
	}

	lifetime, parseErr := time.ParseDuration(get("SESSION_LIFETIME", "720h"))
	if parseErr != nil || lifetime < time.Minute {
		invalid("SESSION_LIFETIME", "a duration of at least 1m, such as 24h")
	}
	c.http.SessionLifetime = lifetime
	c.http.SecureCookie = httpapi.SecureCookie(get("SESSION_COOKIE_SECURE", string(httpapi.SecureAuto)))
	switch c.http.SecureCookie {
	case httpapi.SecureAuto, httpapi.SecureAlways, httpapi.SecureNever:
	default:
		invalid("SESSION_COOKIE_SECURE", "auto, always or never")
	}

	for _, value := range strings.FieldsFunc(get("TRUSTED_PROXIES", ""), func(r rune) bool { return r == ',' || r == ' ' }) {
		proxy, parseErr := parseNetwork(value)
		if parseErr != nil {
			invalid("TRUSTED_PROXIES", "IP addresses or networks separated by commas, such as 172.16.0.0/12")
			break
		}
		c.http.TrustedProxies = append(c.http.TrustedProxies, proxy)
	}
	return c, err
}

func isWebAddress(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// parseNetwork reads a network, or a single address as a network of its own.
func parseNetwork(s string) (netip.Prefix, error) {
	if ip, err := netip.ParseAddr(s); err == nil {
		return netip.PrefixFrom(ip, ip.BitLen()), nil
	}
	return netip.ParsePrefix(s)
}

func (c config) logger(w io.Writer) *slog.Logger {
	options := &slog.HandlerOptions{Level: c.logLevel}
	if c.logFormat == "json" {
		return slog.New(slog.NewJSONHandler(w, options))
	}
	return slog.New(slog.NewTextHandler(w, options))
}
