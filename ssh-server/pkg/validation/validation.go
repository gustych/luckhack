package validation

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/charmbracelet/log"
)

// Input length limits
const (
	MaxCommandLength      = 5000  // Overall command length
	MaxCommandNameLength  = 20    // Command names (forecast, market, etc.)
	MaxProtocolNameLength = 50    // Protocol names
	MaxTeamNameLength     = 100   // Team names
	MaxEmailLength        = 255   // Email addresses
	MaxTextInputLength    = 500   // General text input
	MaxFlagValueLength    = 200   // Individual flag values
	MaxWalletLength       = 42    // EVM wallet addresses
	MinTeamNameLength     = 1     // Minimum team name length
)

// Numeric constraints
const (
	MinEV          = 0      // Minimum expected value
	MaxEV          = 10000  // Maximum expected value
	MinSD          = 0      // Minimum standard deviation
	MaxSD          = 5000   // Maximum standard deviation
	MinBidAmount   = 1      // Minimum bid amount
	MaxBidAmount   = 1000000 // Maximum bid amount
	MinEntryFee    = 1      // Minimum duel entry fee
	MaxEntryFee    = 10000  // Maximum duel entry fee
	MinActAmount   = 1      // Minimum action amount
	MaxActAmount   = 1000000 // Maximum action amount
)

// Rate limiting constraints
const (
	MaxCommandsPerMinute  = 100 // Max total commands per session per minute
	MaxForecastsPerMinute = 10  // Max forecast submissions per minute
	MaxBidsPerMinute      = 20  // Max market bids per minute
	MaxActionsPerMinute   = 30  // Max act commands per minute
)

var (
	ErrInputTooLong         = errors.New("input exceeds maximum length")
	ErrInputTooShort        = errors.New("input is too short")
	ErrInvalidFormat        = errors.New("invalid input format")
	ErrInvalidNumeric       = errors.New("invalid numeric value")
	ErrOutOfRange           = errors.New("value out of allowed range")
	ErrInvalidCharacters    = errors.New("input contains invalid characters")
	ErrInvalidEmail         = errors.New("invalid email format")
	ErrRateLimitExceeded    = errors.New("rate limit exceeded")
	ErrSuspiciousInput      = errors.New("suspicious input detected")
	ErrCommandNotAllowed    = errors.New("command not allowed")
	ErrMissingRequiredField = errors.New("missing required field")
)

// Validation patterns
var (
	alphanumericRegex      = regexp.MustCompile(`^[a-zA-Z0-9]+$`)
	alphanumericUnderRegex = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)
	teamNameRegex          = regexp.MustCompile(`^[a-zA-Z0-9\s\-_]+$`)
	emailRegex             = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	safeTextRegex          = regexp.MustCompile(`^[a-zA-Z0-9\s\-_.,!?@#()]+$`)
)

// ValidationError provides detailed error context
type ValidationError struct {
	Field   string
	Value   string
	Rule    string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error [%s]: %s (value: %q, rule: %s)", e.Field, e.Message, e.Value, e.Rule)
}

// NewValidationError creates a new validation error
func NewValidationError(field, value, rule, message string) *ValidationError {
	return &ValidationError{
		Field:   field,
		Value:   value,
		Rule:    rule,
		Message: message,
	}
}

// CommandRateLimiter tracks command rates per session
type CommandRateLimiter struct {
	mu              sync.RWMutex
	commandCounts   map[string]*commandWindow // session ID -> command window
	forecastCounts  map[string]*commandWindow
	bidCounts       map[string]*commandWindow
	actionCounts    map[string]*commandWindow
	cleanupInterval time.Duration
}

type commandWindow struct {
	timestamps []time.Time
	windowSize time.Duration
}

// NewCommandRateLimiter creates a new rate limiter
func NewCommandRateLimiter() *CommandRateLimiter {
	rl := &CommandRateLimiter{
		commandCounts:   make(map[string]*commandWindow),
		forecastCounts:  make(map[string]*commandWindow),
		bidCounts:       make(map[string]*commandWindow),
		actionCounts:    make(map[string]*commandWindow),
		cleanupInterval: 5 * time.Minute,
	}

	// Start cleanup goroutine
	go rl.cleanup()

	return rl
}

// CheckRateLimit checks if a command is within rate limits
func (rl *CommandRateLimiter) CheckRateLimit(sessionID, commandType string) error {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	window := 1 * time.Minute

	// Check overall command rate
	if err := rl.checkWindow(rl.commandCounts, sessionID, now, window, MaxCommandsPerMinute); err != nil {
		return fmt.Errorf("overall command rate limit: %w", err)
	}

	// Check specific command type rates
	switch commandType {
	case "forecast":
		if err := rl.checkWindow(rl.forecastCounts, sessionID, now, window, MaxForecastsPerMinute); err != nil {
			return fmt.Errorf("forecast rate limit: %w", err)
		}
	case "market":
		if err := rl.checkWindow(rl.bidCounts, sessionID, now, window, MaxBidsPerMinute); err != nil {
			return fmt.Errorf("market bid rate limit: %w", err)
		}
	case "act":
		if err := rl.checkWindow(rl.actionCounts, sessionID, now, window, MaxActionsPerMinute); err != nil {
			return fmt.Errorf("action rate limit: %w", err)
		}
	}

	return nil
}

// RecordCommand records a command execution
func (rl *CommandRateLimiter) RecordCommand(sessionID, commandType string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	window := 1 * time.Minute

	rl.recordInWindow(rl.commandCounts, sessionID, now, window)

	switch commandType {
	case "forecast":
		rl.recordInWindow(rl.forecastCounts, sessionID, now, window)
	case "market":
		rl.recordInWindow(rl.bidCounts, sessionID, now, window)
	case "act":
		rl.recordInWindow(rl.actionCounts, sessionID, now, window)
	}
}

// checkWindow checks if adding a new command would exceed the limit
func (rl *CommandRateLimiter) checkWindow(counts map[string]*commandWindow, sessionID string, now time.Time, window time.Duration, limit int) error {
	cw, exists := counts[sessionID]
	if !exists {
		return nil // No history, allow
	}

	// Count commands in current window
	cutoff := now.Add(-window)
	count := 0
	for _, ts := range cw.timestamps {
		if ts.After(cutoff) {
			count++
		}
	}

	if count >= limit {
		return ErrRateLimitExceeded
	}

	return nil
}

// recordInWindow records a command in the window
func (rl *CommandRateLimiter) recordInWindow(counts map[string]*commandWindow, sessionID string, now time.Time, window time.Duration) {
	cw, exists := counts[sessionID]
	if !exists {
		cw = &commandWindow{
			timestamps: make([]time.Time, 0),
			windowSize: window,
		}
		counts[sessionID] = cw
	}

	// Add new timestamp
	cw.timestamps = append(cw.timestamps, now)

	// Clean old timestamps
	cutoff := now.Add(-window)
	newTimestamps := make([]time.Time, 0)
	for _, ts := range cw.timestamps {
		if ts.After(cutoff) {
			newTimestamps = append(newTimestamps, ts)
		}
	}
	cw.timestamps = newTimestamps
}

// cleanup periodically removes old session data
func (rl *CommandRateLimiter) cleanup() {
	ticker := time.NewTicker(rl.cleanupInterval)
	defer ticker.Stop()

	for range ticker.C {
		rl.mu.Lock()
		now := time.Now()
		cutoff := now.Add(-2 * time.Hour) // Remove sessions older than 2 hours

		// Clean all maps
		for sessionID, cw := range rl.commandCounts {
			if len(cw.timestamps) > 0 && cw.timestamps[len(cw.timestamps)-1].Before(cutoff) {
				delete(rl.commandCounts, sessionID)
			}
		}
		for sessionID, cw := range rl.forecastCounts {
			if len(cw.timestamps) > 0 && cw.timestamps[len(cw.timestamps)-1].Before(cutoff) {
				delete(rl.forecastCounts, sessionID)
			}
		}
		for sessionID, cw := range rl.bidCounts {
			if len(cw.timestamps) > 0 && cw.timestamps[len(cw.timestamps)-1].Before(cutoff) {
				delete(rl.bidCounts, sessionID)
			}
		}
		for sessionID, cw := range rl.actionCounts {
			if len(cw.timestamps) > 0 && cw.timestamps[len(cw.timestamps)-1].Before(cutoff) {
				delete(rl.actionCounts, sessionID)
			}
		}
		rl.mu.Unlock()
	}
}

// ValidateCommand validates a command name
func ValidateCommand(cmd string) error {
	if len(cmd) == 0 {
		return NewValidationError("command", cmd, "required", "command cannot be empty")
	}

	if len(cmd) > MaxCommandNameLength {
		return NewValidationError("command", cmd, "max_length", fmt.Sprintf("command exceeds maximum length of %d", MaxCommandNameLength))
	}

	if !alphanumericRegex.MatchString(cmd) {
		return NewValidationError("command", cmd, "format", "command must contain only alphanumeric characters")
	}

	return nil
}

// ValidateProtocol validates a protocol name
func ValidateProtocol(protocol string) error {
	if len(protocol) == 0 {
		return NewValidationError("protocol", protocol, "required", "protocol cannot be empty")
	}

	if len(protocol) > MaxProtocolNameLength {
		return NewValidationError("protocol", protocol, "max_length", fmt.Sprintf("protocol exceeds maximum length of %d", MaxProtocolNameLength))
	}

	if !alphanumericUnderRegex.MatchString(protocol) {
		return NewValidationError("protocol", protocol, "format", "protocol must contain only alphanumeric characters and underscores")
	}

	return nil
}

// ValidateNumeric validates and parses a numeric value within range
func ValidateNumeric(field, value string, min, max float64) (float64, error) {
	if len(value) == 0 {
		return 0, NewValidationError(field, value, "required", fmt.Sprintf("%s cannot be empty", field))
	}

	if len(value) > MaxFlagValueLength {
		return 0, NewValidationError(field, value, "max_length", fmt.Sprintf("%s exceeds maximum length", field))
	}

	// Check for suspicious patterns (SQL injection attempts, etc.)
	if strings.ContainsAny(value, "';\"\\<>") {
		return 0, NewValidationError(field, value, "format", "contains invalid characters")
	}

	num, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, NewValidationError(field, value, "numeric", "must be a valid number")
	}

	if num < min || num > max {
		return 0, NewValidationError(field, value, "range", fmt.Sprintf("must be between %.0f and %.0f", min, max))
	}

	return num, nil
}

// ValidateInteger validates and parses an integer value within range
func ValidateInteger(field, value string, min, max int) (int, error) {
	num, err := ValidateNumeric(field, value, float64(min), float64(max))
	if err != nil {
		return 0, err
	}
	return int(num), nil
}

// ValidateEmail validates an email address
func ValidateEmail(email string) error {
	if len(email) == 0 {
		return NewValidationError("email", email, "required", "email cannot be empty")
	}

	if len(email) > MaxEmailLength {
		return NewValidationError("email", email, "max_length", fmt.Sprintf("email exceeds maximum length of %d", MaxEmailLength))
	}

	if !emailRegex.MatchString(email) {
		return NewValidationError("email", email, "format", "invalid email format")
	}

	return nil
}

// ValidateTeamName validates a team name
func ValidateTeamName(name string) error {
	if len(name) < MinTeamNameLength {
		return NewValidationError("team_name", name, "min_length", fmt.Sprintf("team name must be at least %d character", MinTeamNameLength))
	}

	if len(name) > MaxTeamNameLength {
		return NewValidationError("team_name", name, "max_length", fmt.Sprintf("team name exceeds maximum length of %d", MaxTeamNameLength))
	}

	if !teamNameRegex.MatchString(name) {
		return NewValidationError("team_name", name, "format", "team name can only contain letters, numbers, spaces, hyphens, and underscores")
	}

	// Check for suspicious patterns
	nameLower := strings.ToLower(name)
	suspiciousPatterns := []string{"admin", "root", "system", "moderator", "null", "undefined"}
	for _, pattern := range suspiciousPatterns {
		if strings.Contains(nameLower, pattern) {
			log.Warn("Suspicious team name attempted", "name", name, "pattern", pattern)
		}
	}

	return nil
}

// SanitizeText sanitizes general text input
func SanitizeText(text string, maxLen int) (string, error) {
	// Null byte or control chars trigger error before cleaning
	if strings.ContainsRune(text, 0) {
		return "", NewValidationError("text", text, "format", "text contains null bytes")
	}

	if len(text) > maxLen {
		end := len(text)
		if end > 50 {
			end = 50
		}
		return "", NewValidationError("text", text[:end]+"...", "max_length", fmt.Sprintf("text exceeds maximum length of %d", maxLen))
	}

	// Remove control characters
	cleaned := strings.Map(func(r rune) rune {
		if r < 32 && r != '\n' && r != '\r' && r != '\t' {
			return -1 // Remove control chars
		}
		return r
	}, text)

	// Check for null bytes
	if strings.ContainsRune(cleaned, 0) {
		return "", NewValidationError("text", text, "format", "text contains null bytes")
	}

	return cleaned, nil
}

// ValidateCommandLength validates the overall command length
func ValidateCommandLength(cmd string) error {
	if len(cmd) > MaxCommandLength {
		return NewValidationError("command", cmd[:50]+"...", "max_length", fmt.Sprintf("command exceeds maximum length of %d", MaxCommandLength))
	}
	return nil
}

// ValidateFlagValue validates a generic flag value
func ValidateFlagValue(flag, value string) error {
	if len(value) > MaxFlagValueLength {
		return NewValidationError(flag, value, "max_length", fmt.Sprintf("flag value exceeds maximum length of %d", MaxFlagValueLength))
	}

	// Check for injection patterns
	suspicious := []string{
		"../", "..\\", // Path traversal
		"$(", "`", "${", // Command injection
		"<script", "</script>", // XSS
		"DROP TABLE", "DELETE FROM", "INSERT INTO", "UPDATE ", // SQL injection
		"UNION SELECT", "OR 1=1", "' OR '", // SQL injection
	}

	valueLower := strings.ToLower(value)
	for _, pattern := range suspicious {
		if strings.Contains(valueLower, strings.ToLower(pattern)) {
			log.Warn("Suspicious input detected", "flag", flag, "value", value, "pattern", pattern)
			return NewValidationError(flag, value, "security", "suspicious pattern detected")
		}
	}

	return nil
}

// DetectExcessiveWhitespace detects commands with excessive whitespace (potential buffer overflow attempts)
func DetectExcessiveWhitespace(cmd string) error {
	whitespaceCount := 0
	for _, r := range cmd {
		if unicode.IsSpace(r) {
			whitespaceCount++
		}
	}

	// If more than 50% is whitespace, flag as suspicious
	if len(cmd) > 0 && float64(whitespaceCount)/float64(len(cmd)) > 0.5 {
		log.Warn("Excessive whitespace in command", "command", cmd[:min(len(cmd), 100)])
		return NewValidationError("command", cmd, "format", "excessive whitespace detected")
	}

	return nil
}

// DetectRepeatingPatterns detects repeating patterns that might indicate attack attempts
func DetectRepeatingPatterns(input string) error {
	if len(input) < 10 {
		return nil
	}

	// Check for same character repeated too many times
	maxRepeat := 0
	currentRepeat := 1
	var lastChar rune

	for _, r := range input {
		if r == lastChar {
			currentRepeat++
			if currentRepeat > maxRepeat {
				maxRepeat = currentRepeat
			}
		} else {
			currentRepeat = 1
			lastChar = r
		}
	}

	if maxRepeat > 50 {
		log.Warn("Repeating pattern detected", "input", input[:min(len(input), 100)], "max_repeat", maxRepeat)
		return NewValidationError("input", input, "pattern", "excessive character repetition detected")
	}

	return nil
}

// ValidateWalletAddress validates an EVM wallet address
func ValidateWalletAddress(address string) error {
	if len(address) != MaxWalletLength {
		return NewValidationError("wallet", address, "length", fmt.Sprintf("wallet address must be exactly %d characters", MaxWalletLength))
	}

	if !strings.HasPrefix(address, "0x") {
		return NewValidationError("wallet", address, "format", "wallet address must start with 0x")
	}

	hexPart := address[2:]
	matched, err := regexp.MatchString("^[0-9a-fA-F]{40}$", hexPart)
	if err != nil || !matched {
		return NewValidationError("wallet", address, "format", "wallet address must contain only hexadecimal characters")
	}

	return nil
}

// Helper function
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// SecurityLogger logs validation failures for security monitoring
type SecurityLogger struct {
	mu      sync.Mutex
	logFile string
}

// NewSecurityLogger creates a new security logger
func NewSecurityLogger(logFile string) *SecurityLogger {
	return &SecurityLogger{
		logFile: logFile,
	}
}

// LogValidationFailure logs a validation failure
func (sl *SecurityLogger) LogValidationFailure(teamID, sessionID, command, reason string) {
	sl.mu.Lock()
	defer sl.mu.Unlock()

	log.Warn("Validation failure",
		"team_id", teamID,
		"session_id", sessionID,
		"command", command[:min(len(command), 200)],
		"reason", reason,
		"timestamp", time.Now().Format(time.RFC3339),
	)
}

// LogSuspiciousActivity logs suspicious activity
func (sl *SecurityLogger) LogSuspiciousActivity(teamID, sessionID, activityType, details string) {
	sl.mu.Lock()
	defer sl.mu.Unlock()

	log.Error("Suspicious activity detected",
		"team_id", teamID,
		"session_id", sessionID,
		"activity_type", activityType,
		"details", details,
		"timestamp", time.Now().Format(time.RFC3339),
	)
}
