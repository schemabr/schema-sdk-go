package schemabr

import "strings"

// CleanCNPJ upper-cases and keeps what a CNPJ may hold: A-Z only in the first 12 places.
func CleanCNPJ(value string) string {
	out := make([]byte, 0, 14)
	for _, r := range strings.ToUpper(value) {
		if len(out) == 14 {
			break
		}
		if r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' && len(out) < 12 {
			out = append(out, byte(r))
		}
	}
	return string(out)
}

// MaskCNPJ formats as 00.000.000/0000-00, as far as the value goes.
func MaskCNPJ(value string) string {
	var out strings.Builder
	for i, r := range CleanCNPJ(value) {
		switch i {
		case 2, 5:
			out.WriteByte('.')
		case 8:
			out.WriteByte('/')
		case 12:
			out.WriteByte('-')
		}
		out.WriteRune(r)
	}
	return out.String()
}

// IsValidCNPJ tells whether the check digits are right, for the numeric CNPJ and the
// alphanumeric one (since July 2026). It doesn't tell whether the company exists: ask the API.
func IsValidCNPJ(value string) bool {
	v := CleanCNPJ(value)
	if len(v) != 14 || v == strings.Repeat(v[:1], 14) {
		return false
	}
	for _, c := range v[12:] {
		if c < '0' || c > '9' {
			return false
		}
	}
	return checkDigit(v[:12]) == v[12] && checkDigit(v[:13]) == v[13]
}

// A character counts as its ASCII code minus 48.
func checkDigit(body string) byte {
	sum, weight := 0, 2
	for i := len(body) - 1; i >= 0; i-- {
		sum += int(body[i]-'0') * weight
		if weight++; weight > 9 {
			weight = 2
		}
	}
	if r := sum % 11; r >= 2 {
		return byte('0' + 11 - r)
	}
	return '0'
}
