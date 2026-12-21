package money

import (
	"errors"
	"math"
	"testing"
)

func TestParseAmount(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want Micro
	}{
		{"0", 0},
		{"0.01", 10_000},
		{"0.1", 100_000},
		{"25", 25_000_000},
		{"25.5", 25_500_000},
		{"25.50", 25_500_000},
		{"25.05", 25_050_000},
		{"007.10", 7_100_000},
		{"1000000.00", 1_000_000_000_000},
		{"9223372036853.99", 9_223_372_036_853_990_000},
	} {
		got, err := ParseAmount(tc.in)
		if err != nil || got != tc.want {
			t.Errorf("ParseAmount(%q) = %d, %v, want %d", tc.in, got, err, tc.want)
		}
	}

	for _, in := range []string{
		"", " ", ".", ".5", "5.", "25.505", "-1", "+1", "1e3", "1,50", "1,000", "$5", " 5", "5 ", "5\n", "٣", "0x10", "NaN",
		"9223372036854", "99999999999999999999",
	} {
		if got, err := ParseAmount(in); !errors.Is(err, ErrInvalidAmount) || got != 0 {
			t.Errorf("ParseAmount(%q) = %d, %v, want ErrInvalidAmount", in, got, err)
		}
	}
}

func TestDecimal(t *testing.T) {
	for _, tc := range []struct {
		in   Micro
		want string
	}{
		{0, "0.00"},
		{1, "0.000001"},
		{116, "0.000116"},
		{7_000, "0.007"},
		{10_000, "0.01"},
		{25_500_000, "25.50"},
		{1_000_000_000_000, "1000000.00"},
		{-1_250_000, "-1.25"},
		{math.MaxInt64, "9223372036854.775807"},
		{math.MinInt64, "-9223372036854.775808"},
	} {
		if got := tc.in.Decimal(); got != tc.want {
			t.Errorf("Micro(%d).Decimal() = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// Every amount a person can type comes back as the same amount.
func TestAmountRoundTrip(t *testing.T) {
	for cents := range Micro(100_000) {
		want := cents * 10_000
		got, err := ParseAmount(want.Decimal())
		if err != nil || got != want {
			t.Fatalf("round trip of %d = %d, %v", want, got, err)
		}
	}
}

func TestParseCurrency(t *testing.T) {
	for _, want := range []Currency{USD, EUR} {
		if got, err := ParseCurrency(string(want)); err != nil || got != want {
			t.Errorf("ParseCurrency(%q) = %q, %v", want, got, err)
		}
	}
	for _, in := range []string{"", "usd", "GBP", "USD "} {
		if got, err := ParseCurrency(in); !errors.Is(err, ErrInvalidCurrency) || got != "" {
			t.Errorf("ParseCurrency(%q) = %q, %v, want ErrInvalidCurrency", in, got, err)
		}
	}
}
