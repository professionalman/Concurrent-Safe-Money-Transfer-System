package money

import "fmt"

// FormatPaiseToRupees converts paise to a rupee string with exactly two decimals.
func FormatPaiseToRupees(paise int64) string {
	if paise < 0 {
		return "-" + FormatPaiseToRupees(-paise)
	}
	return fmt.Sprintf("%d.%02d", paise/100, paise%100)
}
