package patterns

import (
	zeroreg "github.com/zenweb3/zeroreg-go"
)

var Email = zeroreg.New(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

var URL = zeroreg.New(`^https?://(?:www\.)?[-a-zA-Z0-9@:%._\+~#=]{1,256}\.[a-zA-Z0-9()]{1,6}\b(?:[-a-zA-Z0-9()@:%_\+.~#?&/=]*)$`)

var Phone = zeroreg.New(`^\+?[1-9]?[0-9]{0,3}?[-. (]?[0-9]{1,4}[-. )]?[0-9]{1,4}[-. ]?[0-9]{1,9}$`)

var Date = zeroreg.New(`^\d{4}-(?:0[1-9]|1[0-2])-(?:0[1-9]|[12]\d|3[01])$`)

var Time = zeroreg.New(`^(?:[01]\d|2[0-3]):[0-5]\d(?::[0-5]\d)?$`)

var IPv4 = zeroreg.New(`^(?:(?:25[0-5]|2[0-4]\d|[01]?\d\d?)\.){3}(?:25[0-5]|2[0-4]\d|[01]?\d\d?)$`)

var IPv6 = zeroreg.New(`^(?:[0-9a-fA-F]{1,4}:){7}[0-9a-fA-F]{1,4}$`)

var HexColor = zeroreg.New(`^#(?:[0-9a-fA-F]{3}){1,2}$`)

var Hex = zeroreg.New(`^[0-9a-fA-F]+$`)

var UUID = zeroreg.New(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-5][0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$`)

var Slug = zeroreg.New(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

var Hashtag = zeroreg.New(`#[a-zA-Z0-9_]+`)

var Mention = zeroreg.New(`@[a-zA-Z0-9_]+`)

var CreditCard = zeroreg.New(`^(?:4[0-9]{12}(?:[0-9]{3})?|5[1-5][0-9]{14}|3[47][0-9]{13}|6(?:011|5[0-9]{2})[0-9]{12})$`)

var SSN = zeroreg.New(`^\d{3}-\d{2}-\d{4}$`)

var ZipCode = zeroreg.New(`^\d{5}(?:-\d{4})?$`)

var Username = zeroreg.New(`^[a-zA-Z0-9_]{3,16}$`)

var Semver = zeroreg.New(`^(?:0|[1-9]\d*)\.(?:0|[1-9]\d*)\.(?:0|[1-9]\d*)(?:-[a-zA-Z0-9]+)?$`)

var MACAddress = zeroreg.New(`^(?:[0-9A-Fa-f]{2}[:-]){5}[0-9A-Fa-f]{2}$`)

func StrongPassword(input string) bool {
	if len(input) < 8 {
		return false
	}
	hasLower := zeroreg.New(`[a-z]`).Test(input)
	hasUpper := zeroreg.New(`[A-Z]`).Test(input)
	hasDigit := zeroreg.New(`\d`).Test(input)
	hasSpecial := zeroreg.New(`[@$!%*?&]`).Test(input)
	return hasLower && hasUpper && hasDigit && hasSpecial
}

type PatternInfo struct {
	Name        string
	Description string
	Example     string
	Pattern     *zeroreg.Pattern
}

func All() []PatternInfo {
	return []PatternInfo{
		{"email", "Email address", "user@example.com", Email},
		{"url", "HTTP/HTTPS URL", "https://example.com", URL},
		{"phone", "Phone number", "+1-234-567-8900", Phone},
		{"date", "ISO date (YYYY-MM-DD)", "2024-03-15", Date},
		{"time", "24-hour time (HH:MM:SS)", "14:30", Time},
		{"ipv4", "IPv4 address", "192.168.1.1", IPv4},
		{"ipv6", "IPv6 address", "2001:0db8:85a3:0000:0000:8a2e:0370:7334", IPv6},
		{"hexcolor", "Hex color code", "#ff5733", HexColor},
		{"hex", "Hexadecimal string", "DEADBEEF", Hex},
		{"uuid", "UUID v1-v5", "550e8400-e29b-41d4-a716-446655440000", UUID},
		{"slug", "URL slug", "my-awesome-post", Slug},
		{"hashtag", "Hashtag", "#golang", Hashtag},
		{"mention", "@mention", "@username", Mention},
		{"creditcard", "Credit card number", "4111111111111111", CreditCard},
		{"ssn", "US Social Security Number", "123-45-6789", SSN},
		{"zipcode", "US ZIP code", "12345", ZipCode},
		{"username", "Username (3-16 chars)", "cool_user42", Username},
		{"semver", "Semantic version", "2.1.3", Semver},
		{"macaddress", "MAC address", "00:1A:2B:3C:4D:5E", MACAddress},
	}
}
