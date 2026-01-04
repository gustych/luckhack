package validation

import (
	"strings"
	"testing"
	"time"
)

func TestValidateCommand(t *testing.T) {
	tests := []struct {
		name    string
		cmd     string
		wantErr bool
	}{
		{"valid command", "forecast", false},
		{"valid command 2", "market", false},
		{"empty command", "", true},
		{"too long", strings.Repeat("a", MaxCommandNameLength+1), true},
		{"special chars", "fore$cast", true},
		{"spaces", "fore cast", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCommand(tt.cmd)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateCommand() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateProtocol(t *testing.T) {
	tests := []struct {
		name     string
		protocol string
		wantErr  bool
	}{
		{"valid protocol", "DriftSwap", false},
		{"valid with underscore", "Vault_Lend", false},
		{"empty", "", true},
		{"too long", strings.Repeat("a", MaxProtocolNameLength+1), true},
		{"special chars", "Drift-Swap", true},
		{"spaces", "Drift Swap", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateProtocol(tt.protocol)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateProtocol() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateInteger(t *testing.T) {
	tests := []struct {
		name    string
		field   string
		value   string
		min     int
		max     int
		want    int
		wantErr bool
	}{
		{"valid", "ev", "100", 0, 10000, 100, false},
		{"at min", "ev", "0", 0, 10000, 0, false},
		{"at max", "ev", "10000", 0, 10000, 10000, false},
		{"below min", "ev", "-1", 0, 10000, 0, true},
		{"above max", "ev", "10001", 0, 10000, 0, true},
		{"not a number", "ev", "abc", 0, 10000, 0, true},
		{"empty", "ev", "", 0, 10000, 0, true},
		{"sql injection", "ev", "'; DROP TABLE", 0, 10000, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ValidateInteger(tt.field, tt.value, tt.min, tt.max)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateInteger() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("ValidateInteger() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidateEmail(t *testing.T) {
	tests := []struct {
		name    string
		email   string
		wantErr bool
	}{
		{"valid", "team@example.com", false},
		{"valid with plus", "team+test@example.com", false},
		{"empty", "", true},
		{"no @", "teamexample.com", true},
		{"no domain", "team@", true},
		{"no tld", "team@example", true},
		{"too long", strings.Repeat("a", 250) + "@test.com", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateEmail(tt.email)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateEmail() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateTeamName(t *testing.T) {
	tests := []struct {
		name    string
		team    string
		wantErr bool
	}{
		{"valid", "TeamAlpha", false},
		{"valid with spaces", "Team Alpha", false},
		{"valid with underscore", "Team_Alpha", false},
		{"valid with hyphen", "Team-Alpha", false},
		{"empty", "", true},
		{"too long", strings.Repeat("a", MaxTeamNameLength+1), true},
		{"special chars", "Team@Alpha", true},
		{"sql injection", "'; DROP TABLE teams;--", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateTeamName(tt.team)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateTeamName() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSanitizeText(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		maxLen  int
		want    string
		wantErr bool
	}{
		{"valid", "Hello World", 100, "Hello World", false},
		{"too long", "Hello World", 5, "", true},
		{"with newline", "Hello\nWorld", 100, "Hello\nWorld", false},
		{"with tab", "Hello\tWorld", 100, "Hello\tWorld", false},
		{"with control char", "Hello\x00World", 100, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SanitizeText(tt.text, tt.maxLen)
			if (err != nil) != tt.wantErr {
				t.Errorf("SanitizeText() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("SanitizeText() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidateFlagValue(t *testing.T) {
	tests := []struct {
		name    string
		flag    string
		value   string
		wantErr bool
	}{
		{"valid", "protocol", "DriftSwap", false},
		{"path traversal", "file", "../../../etc/passwd", true},
		{"command injection", "cmd", "$(rm -rf /)", true},
		{"sql injection", "query", "' OR 1=1--", true},
		{"xss", "text", "<script>alert('xss')</script>", true},
		{"too long", "value", strings.Repeat("a", MaxFlagValueLength+1), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateFlagValue(tt.flag, tt.value)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateFlagValue() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDetectExcessiveWhitespace(t *testing.T) {
	tests := []struct {
		name    string
		cmd     string
		wantErr bool
	}{
		{"normal", "forecast submit --protocol DriftSwap", false},
		{"some spaces", "forecast   submit", false},
		{"excessive", "   " + strings.Repeat(" ", 100) + "   ", true},
		{"mostly spaces", "a" + strings.Repeat(" ", 100) + "b", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := DetectExcessiveWhitespace(tt.cmd)
			if (err != nil) != tt.wantErr {
				t.Errorf("DetectExcessiveWhitespace() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDetectRepeatingPatterns(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"normal", "DriftSwap", false},
		{"some repeat", "aabbcc", false},
		{"excessive repeat", strings.Repeat("a", 100), true},
		{"pattern repeat", "123" + strings.Repeat("x", 60) + "456", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := DetectRepeatingPatterns(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("DetectRepeatingPatterns() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateWalletAddress(t *testing.T) {
	tests := []struct {
		name    string
		address string
		wantErr bool
	}{
		{"valid", "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb0", false},
		{"valid lowercase", "0x742d35cc6634c0532925a3b844bc9e7595f0beb0", false},
		{"too short", "0x742d35Cc", true},
		{"too long", "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb000", true},
		{"no 0x prefix", "742d35Cc6634C0532925a3b844Bc9e7595f0bEb0", true},
		{"invalid chars", "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEbZ", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateWalletAddress(tt.address)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateWalletAddress() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCommandRateLimiter(t *testing.T) {
	rl := NewCommandRateLimiter()
	sessionID := "test_session"

	// Should allow first command
	err := rl.CheckRateLimit(sessionID, "forecast")
	if err != nil {
		t.Errorf("First command should be allowed: %v", err)
	}

	// Record many commands rapidly
	for i := 0; i < MaxCommandsPerMinute; i++ {
		rl.RecordCommand(sessionID, "forecast")
	}

	// Should now exceed rate limit
	err = rl.CheckRateLimit(sessionID, "forecast")
	if err == nil {
		t.Error("Should exceed rate limit after max commands")
	}

	// Wait for window to pass
	time.Sleep(100 * time.Millisecond)

	// Test forecast-specific rate limit
	rl2 := NewCommandRateLimiter()
	for i := 0; i < MaxForecastsPerMinute; i++ {
		rl2.RecordCommand(sessionID, "forecast")
	}

	err = rl2.CheckRateLimit(sessionID, "forecast")
	if err == nil {
		t.Error("Should exceed forecast rate limit")
	}
}

func TestValidateCommandLength(t *testing.T) {
	tests := []struct {
		name    string
		cmd     string
		wantErr bool
	}{
		{"normal", "forecast submit --protocol DriftSwap --ev 100 --sd 50", false},
		{"long but valid", strings.Repeat("a", 1000), false},
		{"too long", strings.Repeat("a", MaxCommandLength+1), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCommandLength(tt.cmd)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateCommandLength() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
