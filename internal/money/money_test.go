package money

import "testing"

func TestFormatPaiseToRupees(t *testing.T) {
	testCases := []struct {
		paise int64
		want  string
	}{
		{100000, "1000.00"},
		{100050, "1000.50"},
		{50050, "500.50"},
		{505, "5.05"},
		{0, "0.00"},
	}

	for _, tc := range testCases {
		got := FormatPaiseToRupees(tc.paise)
		if got != tc.want {
			t.Fatalf("FormatPaiseToRupees(%d) = %q, want %q", tc.paise, got, tc.want)
		}
	}
}
