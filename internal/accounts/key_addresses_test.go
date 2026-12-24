package accounts

import (
	"errors"
	"slices"
	"testing"
)

func TestAllowedFrom(t *testing.T) {
	office := []string{"203.0.113.7", "198.51.100.0/24", "2001:db8:1::/48", "2001:db8:2::1"}
	for _, tc := range []struct {
		name   string
		stored []string
		ip     string
		want   error
	}{
		{"no list", nil, "192.0.2.1", nil},
		{"no list, no address", nil, "", nil},
		{"the address", office, "203.0.113.7", nil},
		{"next to it", office, "203.0.113.8", ErrAddressNotAllowed},
		{"first of a range", office, "198.51.100.0", nil},
		{"last of a range", office, "198.51.100.255", nil},
		{"past a range", office, "198.51.101.0", ErrAddressNotAllowed},
		{"IPv4 written as IPv6", office, "::ffff:203.0.113.7", nil},
		{"another IPv4 written as IPv6", office, "::ffff:203.0.113.8", ErrAddressNotAllowed},
		{"an IPv6 range", office, "2001:db8:1:ffff::9", nil},
		{"past an IPv6 range", office, "2001:db8:3::1", ErrAddressNotAllowed},
		{"an IPv6 address", office, "2001:db8:2:0:0:0:0:1", nil},
		{"no address", office, "", ErrAddressNotAllowed},
		{"not an address", office, "203.0.113.7:443", ErrAddressNotAllowed},
		{"an empty list", []string{}, "203.0.113.7", ErrAddressNotAllowed},
	} {
		if err := allowedFrom(tc.stored, tc.ip); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, err, tc.want)
		}
	}
	if err := allowedFrom([]string{"broken"}, "203.0.113.7"); err == nil {
		t.Error("a list that can't be read lets the address in")
	}
}

func TestStoredAddresses(t *testing.T) {
	if got, err := storedAddresses([]string{"8.1.2.3/8", "2001:db8:1::/32", "127.0.0.1"}); err != nil || !slices.Equal(got, []string{"127.0.0.1", "2001:db8::/32", "8.0.0.0/8"}) {
		t.Errorf("the widest ranges: %v, %v", got, err)
	}
	got, err := storedAddresses([]string{"203.0.113.9/24", "2001:DB8::0001", "203.0.113.7", "203.0.113.7/32", "::ffff:192.0.2.1"})
	want := []string{"192.0.2.1", "2001:db8::1", "203.0.113.0/24", "203.0.113.7"}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("got %v, %v, want %v", got, err, want)
	}
	if got, err := storedAddresses(nil); got != nil || err != nil {
		t.Errorf("anywhere: %v, %v", got, err)
	}

	full := slices.Repeat([]string{"203.0.113.7"}, MaxAddresses)
	if _, err := storedAddresses(full); err != nil {
		t.Errorf("%d addresses: %v", MaxAddresses, err)
	}
	for _, tc := range []struct {
		list  []string
		entry string
	}{
		{[]string{}, ""},
		{append(full, "203.0.113.8"), ""},
		{[]string{"203.0.113.7", "example.com"}, "example.com"},
		{[]string{"203.0.113"}, "203.0.113"},
		{[]string{"203.0.113.7/33"}, "203.0.113.7/33"},
		{[]string{"203.0.113.*"}, "203.0.113.*"},
		// Almost everywhere isn't a limit, and most likely a typo.
		{[]string{"203.0.113.7/0"}, "203.0.113.7/0"},
		{[]string{"203.0.113.7/3"}, "203.0.113.7/3"},
		{[]string{"::/0"}, "::/0"},
		{[]string{"2000::/8"}, "2000::/8"},
		{[]string{"2001:db8::/31"}, "2001:db8::/31"},
		// We never see these, so the key would stop working.
		{[]string{"192.168.1.20"}, "192.168.1.20"},
		{[]string{"10.0.0.0/8"}, "10.0.0.0/8"},
		{[]string{"fd00::1"}, "fd00::1"},
		{[]string{"0.0.0.0"}, "0.0.0.0"},
		{[]string{"203.0.113.7:443"}, "203.0.113.7:443"},
		{[]string{"::ffff:203.0.113.0/120"}, "::ffff:203.0.113.0/120"},
		{[]string{"fe80::1%eth0"}, "fe80::1%eth0"},
	} {
		_, err := storedAddresses(tc.list)
		invalid, ok := errors.AsType[*AddressError](err)
		if !ok || invalid.Entry != tc.entry {
			t.Errorf("%v: %v, want an error about %q", tc.list, err, tc.entry)
		}
	}
}
