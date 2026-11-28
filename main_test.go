package main

import (
	"testing"
	"time"
)

func TestImageCacheHeaders(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	tests := []struct {
		name         string
		expires      string
		wantControl  string
		wantDeadline string
	}{
		{"long validity", "1700000900", "public, max-age=300", "@1700000899"},
		{"near expiry", "1700000010", "public, max-age=9", "@1700000009"},
		{"expired", "1700000000", "private, no-store", "0"},
		{"invalid", "invalid", "private, no-store", "0"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			control, deadline := imageCacheHeaders(test.expires, now)
			if control != test.wantControl || deadline != test.wantDeadline {
				t.Fatalf("got (%q, %q), want (%q, %q)", control, deadline, test.wantControl, test.wantDeadline)
			}
		})
	}
}
