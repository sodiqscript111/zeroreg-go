package patterns

import (
	"testing"
)

func TestEmailPattern(t *testing.T) {
	valid := []string{"user@example.com", "test.user+tag@domain.co.uk", "hello@world.io"}
	invalid := []string{"@example.com", "user@", "user@@domain.com", "plaintext"}

	for _, v := range valid {
		if !Email.Test(v) {
			t.Errorf("expected Email to match %q", v)
		}
	}
	for _, v := range invalid {
		if Email.Test(v) {
			t.Errorf("expected Email to NOT match %q", v)
		}
	}
}

func TestURLPattern(t *testing.T) {
	valid := []string{"https://example.com", "http://sub.domain.com/path", "https://www.example.co.uk"}
	invalid := []string{"ftp://example.com", "example.com", "not a url"}

	for _, v := range valid {
		if !URL.Test(v) {
			t.Errorf("expected URL to match %q", v)
		}
	}
	for _, v := range invalid {
		if URL.Test(v) {
			t.Errorf("expected URL to NOT match %q", v)
		}
	}
}

func TestDatePattern(t *testing.T) {
	valid := []string{"2024-03-15", "2024-12-01", "2000-01-01"}
	invalid := []string{"2024-13-01", "2024-00-01", "15-03-2024", "not a date"}

	for _, v := range valid {
		if !Date.Test(v) {
			t.Errorf("expected Date to match %q", v)
		}
	}
	for _, v := range invalid {
		if Date.Test(v) {
			t.Errorf("expected Date to NOT match %q", v)
		}
	}
}

func TestTimePattern(t *testing.T) {
	valid := []string{"14:30", "23:59:59", "00:00"}
	invalid := []string{"25:00", "14:60", "2:30"}

	for _, v := range valid {
		if !Time.Test(v) {
			t.Errorf("expected Time to match %q", v)
		}
	}
	for _, v := range invalid {
		if Time.Test(v) {
			t.Errorf("expected Time to NOT match %q", v)
		}
	}
}

func TestIPv4Pattern(t *testing.T) {
	valid := []string{"192.168.1.1", "10.0.0.255", "0.0.0.0", "255.255.255.255"}
	invalid := []string{"256.1.1.1", "192.168.1", "abc.def.ghi.jkl"}

	for _, v := range valid {
		if !IPv4.Test(v) {
			t.Errorf("expected IPv4 to match %q", v)
		}
	}
	for _, v := range invalid {
		if IPv4.Test(v) {
			t.Errorf("expected IPv4 to NOT match %q", v)
		}
	}
}

func TestUUIDPattern(t *testing.T) {
	valid := []string{"550e8400-e29b-41d4-a716-446655440000", "123e4567-e89b-12d3-a456-426614174000"}
	invalid := []string{"not-a-uuid", "550e8400e29b41d4a716446655440000", "550e8400-e29b-61d4-a716-446655440000"}

	for _, v := range valid {
		if !UUID.Test(v) {
			t.Errorf("expected UUID to match %q", v)
		}
	}
	for _, v := range invalid {
		if UUID.Test(v) {
			t.Errorf("expected UUID to NOT match %q", v)
		}
	}
}

func TestSlugPattern(t *testing.T) {
	valid := []string{"my-awesome-post", "hello", "hello-world-123"}
	invalid := []string{"Hello-World", "my--post", "-leading", "trailing-"}

	for _, v := range valid {
		if !Slug.Test(v) {
			t.Errorf("expected Slug to match %q", v)
		}
	}
	for _, v := range invalid {
		if Slug.Test(v) {
			t.Errorf("expected Slug to NOT match %q", v)
		}
	}
}

func TestHexColorPattern(t *testing.T) {
	valid := []string{"#fff", "#ABCDEF", "#ff5733", "#000"}
	invalid := []string{"fff", "#ff", "#gggggg", "#12345"}

	for _, v := range valid {
		if !HexColor.Test(v) {
			t.Errorf("expected HexColor to match %q", v)
		}
	}
	for _, v := range invalid {
		if HexColor.Test(v) {
			t.Errorf("expected HexColor to NOT match %q", v)
		}
	}
}

func TestSSNPattern(t *testing.T) {
	if !SSN.Test("123-45-6789") {
		t.Error("expected SSN to match 123-45-6789")
	}
	if SSN.Test("123456789") {
		t.Error("expected SSN to NOT match 123456789")
	}
}

func TestZipCodePattern(t *testing.T) {
	if !ZipCode.Test("12345") {
		t.Error("expected ZipCode to match 12345")
	}
	if !ZipCode.Test("12345-6789") {
		t.Error("expected ZipCode to match 12345-6789")
	}
	if ZipCode.Test("1234") {
		t.Error("expected ZipCode to NOT match 1234")
	}
}

func TestUsernamePattern(t *testing.T) {
	if !Username.Test("cool_user42") {
		t.Error("expected Username to match cool_user42")
	}
	if Username.Test("ab") {
		t.Error("expected Username to NOT match 'ab' (too short)")
	}
	if Username.Test("this_is_way_too_long_username") {
		t.Error("expected Username to NOT match too-long username")
	}
}

func TestSemverPattern(t *testing.T) {
	valid := []string{"1.0.0", "2.1.3", "0.0.1-alpha", "10.20.30"}
	invalid := []string{"1.0", "v1.0.0", "1.0.0.0"}

	for _, v := range valid {
		if !Semver.Test(v) {
			t.Errorf("expected Semver to match %q", v)
		}
	}
	for _, v := range invalid {
		if Semver.Test(v) {
			t.Errorf("expected Semver to NOT match %q", v)
		}
	}
}

func TestMACAddressPattern(t *testing.T) {
	valid := []string{"00:1A:2B:3C:4D:5E", "00-1A-2B-3C-4D-5E"}
	invalid := []string{"00:1A:2B:3C:4D", "001A2B3C4D5E", "GG:HH:II:JJ:KK:LL"}

	for _, v := range valid {
		if !MACAddress.Test(v) {
			t.Errorf("expected MACAddress to match %q", v)
		}
	}
	for _, v := range invalid {
		if MACAddress.Test(v) {
			t.Errorf("expected MACAddress to NOT match %q", v)
		}
	}
}

func TestStrongPassword(t *testing.T) {
	valid := []string{"MyP@ss1!", "Str0ng!Pass", "H3llo&World"}
	invalid := []string{"short1!", "alllowercase1!", "ALLUPPERCASE1!", "NoSpecial1", "NoDigits!a"}

	for _, v := range valid {
		if !StrongPassword(v) {
			t.Errorf("expected StrongPassword to pass for %q", v)
		}
	}
	for _, v := range invalid {
		if StrongPassword(v) {
			t.Errorf("expected StrongPassword to fail for %q", v)
		}
	}
}

func TestAllPatterns(t *testing.T) {
	all := All()
	if len(all) != 19 {
		t.Errorf("expected 19 patterns (excluding StrongPassword function), got %d", len(all))
	}

	// Each pattern should match its own example
	for _, info := range all {
		if !info.Pattern.Test(info.Example) {
			t.Errorf("pattern %q failed to match its own example %q", info.Name, info.Example)
		}
	}
}
