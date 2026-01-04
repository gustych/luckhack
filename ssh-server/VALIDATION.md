# Input Validation and Command Sanitization

This document describes the comprehensive input validation and command sanitization system implemented in LuckHack SSH server.

## Overview

The validation system prevents injection attacks, malformed inputs, buffer overflows, and other security exploits by validating all user input before processing.

## Components

### 1. Validation Package (`pkg/validation/validation.go`)

Core validation library providing:
- Input length validation
- Numeric range validation
- Pattern matching and format validation
- Injection attack detection
- Rate limiting
- Security audit logging

### 2. Security Features

#### Input Length Limits

| Field Type | Maximum Length |
|-----------|---------------|
| Overall command | 5000 characters |
| Command name | 20 characters |
| Protocol name | 50 characters |
| Team name | 100 characters |
| Email address | 255 characters |
| General text | 500 characters |
| Flag value | 200 characters |
| Wallet address | 42 characters (exact) |

#### Numeric Constraints

| Field | Minimum | Maximum |
|-------|---------|---------|
| Expected Value (EV) | 0 | 10,000 |
| Standard Deviation (SD) | 0 | 5,000 |
| Bid Amount | 1 | 1,000,000 |
| Entry Fee | 1 | 10,000 |
| Action Amount | 1 | 1,000,000 |

#### Rate Limiting

| Command Type | Limit | Window |
|-------------|-------|--------|
| All commands | 100 | per minute |
| Forecast submissions | 10 | per minute |
| Market bids | 20 | per minute |
| Act commands | 30 | per minute |

### 3. Validation Rules

#### Command Names
- Alphanumeric characters only
- No special characters or spaces
- Maximum 20 characters
- Example: `forecast`, `market`, `act`

#### Protocol Names
- Alphanumeric characters and underscores
- No hyphens, spaces, or special characters
- Maximum 50 characters
- Example: `DriftSwap`, `Vault_Lend`

#### Team Names
- Letters, numbers, spaces, hyphens, and underscores
- No special characters
- 1-100 characters
- Example: `Team Alpha`, `Team-1`, `My_Team`

#### Email Addresses
- Standard email format: `user@domain.tld`
- Maximum 255 characters
- Must contain @ and valid domain

#### Wallet Addresses
- EVM format: `0x` + 40 hexadecimal characters
- Exactly 42 characters
- Case insensitive
- Example: `0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb0`

### 4. Security Detection

#### SQL Injection Prevention
Detects and blocks patterns like:
- `'; DROP TABLE`
- `' OR 1=1--`
- `UNION SELECT`
- `DELETE FROM`
- `INSERT INTO`

#### Command Injection Prevention
Detects and blocks patterns like:
- `$(command)`
- `` `command` ``
- `${variable}`
- Shell metacharacters

#### Path Traversal Prevention
Detects and blocks patterns like:
- `../`
- `..\\`
- Directory traversal attempts

#### XSS Prevention
Detects and blocks patterns like:
- `<script>...</script>`
- `<img src=x onerror=...>`
- HTML tags in input

#### Buffer Overflow Detection
- Excessive whitespace detection (>50% whitespace)
- Repeating character patterns (>50 consecutive)
- Abnormally long inputs

### 5. Error Handling

All validation failures return detailed error messages to the user:

```
validation error [field]: message (value: "input", rule: rule_name)
```

Examples:
- `validation error [ev]: must be between 0 and 10000 (value: "99999", rule: range)`
- `validation error [protocol]: contains invalid characters (value: "Drift-Swap", rule: format)`
- `validation error [command]: command exceeds maximum length of 20 (value: "verylongcommandname...", rule: max_length)`

### 6. Security Logging

All validation failures are logged to the security audit log with:
- Timestamp
- Team ID
- Session ID
- Command/input attempted
- Reason for failure
- Activity type

Suspicious activities are logged separately with higher severity:
- Rate limit exceeded
- Injection attempts detected
- Excessive whitespace/repeating patterns
- Invalid characters in sensitive fields

Log entries include context for security monitoring and incident response.

## Command-Specific Validation

### Forecast Submit
```bash
forecast submit --protocol <name> --ev <int> --sd <int>
```

Validations:
1. Protocol name: alphanumeric + underscore, max 50 chars
2. EV: integer 0-10,000
3. SD: integer 0-5,000
4. No injection patterns in any field
5. Rate limit: max 10 per minute

### Market Bid
```bash
market bid --item <name> --bid <int>
```

Validations:
1. Item name: alphanumeric + underscore, max 50 chars
2. Bid: integer 1-1,000,000
3. No injection patterns
4. Rate limit: max 20 per minute

### Act
```bash
act --protocol <name> --action <type> --amount <int>
```

Validations:
1. Protocol name: alphanumeric + underscore, max 50 chars
2. Action: alphanumeric + underscore, max 50 chars (optional)
3. Amount: integer 1-1,000,000
4. No injection patterns
5. Rate limit: max 30 per minute

### Duels Queue
```bash
duels queue --entry <int>
```

Validations:
1. Entry fee: integer 1-10,000
2. Rate limit: included in overall command limit

### Wallet Bind
```bash
wallet bind <evm_address>
```

Validations:
1. Address format: exactly 42 characters
2. Must start with `0x`
3. Remaining 40 characters must be hexadecimal
4. No rate limiting (one-time operation)

## Implementation Details

### Validation Flow

1. **Command Input**
   - User enters command
   - Check overall command length (max 5000 chars)

2. **Pattern Detection**
   - Detect excessive whitespace
   - Detect repeating patterns
   - Detect suspicious characters

3. **Command Validation**
   - Validate command name format
   - Check against allowed commands

4. **Rate Limiting**
   - Check session command rate
   - Check command-type specific rate
   - Record command if within limits

5. **Parameter Validation**
   - Validate each flag value
   - Check numeric ranges
   - Validate formats (email, wallet, etc.)
   - Detect injection patterns

6. **Business Logic**
   - Execute command if all validations pass
   - Log success or failure

### Integration Points

The validation system integrates at multiple levels:

1. **Global Command Handler** (`executeCommand`)
   - Overall command length validation
   - Pattern detection
   - Command name validation
   - Rate limiting

2. **Specific Command Handlers**
   - `handleForecast`: validates protocol, EV, SD
   - `handleMarket`: validates item, bid amount
   - `handleAct`: validates protocol, action, amount
   - `handleDuels`: validates entry fee
   - `handleWallet`: validates wallet address

3. **Security Logger**
   - Logs all validation failures
   - Tracks suspicious patterns
   - Provides audit trail

## Testing

### Manual Testing

Run the test script to see validation examples:
```bash
./test_validation.sh
```

### Automated Testing

Run the validation unit tests:
```bash
go test ./pkg/validation/... -v
```

Test cases cover:
- Valid inputs (should pass)
- Invalid numeric inputs
- Out-of-range values
- SQL injection attempts
- Command injection attempts
- Path traversal attempts
- XSS attempts
- Buffer overflow attempts
- Rate limiting
- Wallet address validation

### Live Testing

Connect to the SSH server and try various inputs:

Valid commands:
```bash
forecast submit --protocol DriftSwap --ev 180 --sd 95
market bid --item OracleQuerySlot --bid 18
act --protocol VaultLend --action lend --amount 1000
```

Invalid commands (should be rejected):
```bash
forecast submit --protocol "'; DROP TABLE teams;--" --ev 100 --sd 50
forecast submit --protocol DriftSwap --ev 99999 --sd 50
market bid --item "$(rm -rf /)" --bid 10
```

## Security Best Practices

### What's Protected

✓ SQL injection attacks
✓ Command injection attacks
✓ Path traversal attacks
✓ XSS attacks
✓ Buffer overflow attempts
✓ Rate limit abuse
✓ Invalid numeric inputs
✓ Malformed wallet addresses
✓ Excessive input length

### What's Logged

- All validation failures
- Suspicious input patterns
- Rate limit violations
- Injection attempt patterns
- Timestamp and session context

### Monitoring Recommendations

1. **Review security logs regularly**
   - Check for repeated validation failures from same team/session
   - Look for patterns indicating automated attacks
   - Investigate suspicious activity

2. **Set up alerts**
   - Multiple rate limit violations
   - Repeated injection attempts
   - Unusual patterns of failures

3. **Periodic audits**
   - Review validation rules
   - Update suspicious pattern detection
   - Adjust rate limits if needed

## Future Enhancements

Potential improvements:

1. **Database Integration**
   - Prepared statements for all queries
   - Parameterized queries
   - ORM-based validation

2. **Advanced Rate Limiting**
   - Per-team limits across sessions
   - Adaptive rate limiting based on behavior
   - Temporary bans for abuse

3. **Machine Learning**
   - Anomaly detection for unusual patterns
   - Behavioral analysis
   - Automated threat response

4. **Enhanced Logging**
   - Structured logging to database
   - Real-time monitoring dashboard
   - Automated alerts and notifications

5. **Additional Validations**
   - CAPTCHA for suspicious activity
   - Two-factor authentication for sensitive operations
   - IP-based rate limiting

## Conclusion

This validation system provides comprehensive protection against common attack vectors while maintaining usability. All user inputs are validated, sanitized, and monitored to ensure the security and integrity of the LuckHack platform.

For questions or security concerns, contact the development team.
