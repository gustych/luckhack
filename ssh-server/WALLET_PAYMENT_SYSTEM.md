# Wallet Binding and Payment Verification System

## Overview

The wallet binding and payment verification system ensures that teams are verified as paid before they can participate in LuckHack gameplay. This is critical for a tournament with a $50k prize pool, as it prevents unauthorized access and enables prize distribution tracking.

## Architecture

### Components

1. **Wallet Registry** (`pkg/wallets/wallets.go`)
   - Manages wallet bindings and payment status
   - Validates EVM wallet addresses
   - Maintains audit log of wallet operations
   - Persists data to `wallets.json`

2. **Payment Enforcement**
   - Middleware checks payment status before gameplay commands
   - Blocks: `forecast`, `market`, `act`, `duels`
   - Allows: `help`, `status`, `view`, `team`, `session`, `wallet`, `payment`

3. **Admin Commands**
   - Manual payment verification
   - Payment status reporting
   - Pending payments list

### Data Structures

#### WalletBinding
```go
{
  "team_id": "team_abc123",
  "team_name": "BayesBandits",
  "wallet_address": "0x742d35cc6634c0532925a3b844bc9e7595f0beb",
  "payment_status": "verified|pending|unpaid",
  "payment_method": "crypto|manual",
  "bound_at": "2026-01-04T10:30:00Z",
  "payment_verified_at": "2026-01-04T11:00:00Z",
  "verified_by": "admin_team_name"
}
```

#### WalletOperation (Audit Log)
```go
{
  "id": "op_1704367800000000000",
  "team_id": "team_abc123",
  "operation": "bind|verify|check|unbind",
  "wallet_address": "0x742d35cc6634c0532925a3b844bc9e7595f0beb",
  "status": "success|failed",
  "message": "wallet bound successfully",
  "timestamp": "2026-01-04T10:30:00Z",
  "ip_address": "192.168.1.100"
}
```

## User Workflows

### Team Registration and Payment

1. **Team registers** (existing flow)
   ```bash
   ssh-keygen -t ed25519 -f ~/.ssh/luckhack
   ./register --name "BayesBandits" --email "team@example.com" --key "$(cat ~/.ssh/luckhack.pub)"
   ```

2. **Team binds wallet**
   ```bash
   ssh -i ~/.ssh/luckhack user@luckhack.example.com
   : wallet bind 0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb
   ```
   - Validates EVM address format (0x + 40 hex chars)
   - Checks for duplicate bindings
   - Sets status to "unpaid"
   - Logs operation

3. **Team checks status**
   ```bash
   : wallet info
   : wallet verify
   ```

4. **Admin verifies payment** (after receiving payment)
   ```bash
   : payment verify team_abc123
   ```
   - Updates status to "verified"
   - Logs verification with admin name
   - Team can now use gameplay commands

### Gameplay Access Control

**Blocked until payment verified:**
- `forecast submit ...` - Submit predictions
- `market bid ...` - Bid on items
- `act ...` - Execute actions
- `duels queue ...` - Enter duels

**Always allowed:**
- `wallet info` - Check wallet status
- `wallet bind <address>` - Bind wallet
- `wallet verify` - Check payment status
- `wallet history` - View operations
- `team info` - View team info
- `session info` - View session info
- `help`, `status`, `view`, `clear` - General commands

**Error message when blocked:**
```
[err] Team not verified for payment. Please bind wallet and verify payment.
[sys] Use: wallet bind <address> to bind your wallet
```

## Commands Reference

### Wallet Commands (Team)

#### `wallet info`
Display current wallet binding and payment status.

**Output:**
```
[sys] Wallet Address: 0x742d35cc6634c0532925a3b844bc9e7595f0beb
[sys] Payment Status: verified
[sys] Bound At: 2026-01-04 10:30:00
[sys] Verified At: 2026-01-04 11:00:00
[sys] Verified By: admin_team
[sys] Payment Method: manual
```

#### `wallet bind <evm_address>`
Bind an EVM wallet address to your team.

**Example:**
```bash
: wallet bind 0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb
```

**Validation:**
- Address must be 42 characters
- Must start with "0x"
- Must contain only hexadecimal characters (0-9, a-f, A-F)
- Address normalized to lowercase

**Success:**
```
[ok] Wallet bound successfully: 0x742d35cc6634c0532925a3b844bc9e7595f0beb
[sys] Payment Status: unpaid
[sys] Contact tournament admin to verify your payment.
```

**Errors:**
- Invalid format: "invalid wallet address format: address must be 42 characters (0x + 40 hex)"
- Already bound to another team: "wallet address already bound to another team"
- Already bound to this team: "wallet already bound to this team"

#### `wallet verify`
Check current payment verification status.

**Output:**
```
[sys] Payment Status: verified
[ok] Your team is verified for gameplay!
```

or

```
[sys] Payment Status: unpaid
[warn] Payment not verified. Contact tournament admin.
```

#### `wallet history`
View recent wallet operations (last 10).

**Output:**
```
[sys] Recent wallet operations for BayesBandits:
[sys] 1. [10:30:00] bind: wallet bound successfully
[sys] 2. [11:00:00] verify: payment verified by admin_team via manual
[sys] 3. [11:15:00] check: payment status: verified
```

### Payment Commands (Admin)

#### `payment verify <team_id>`
Manually verify a team's payment.

**Example:**
```bash
: payment verify team_abc123
```

**Success:**
```
[ok] Payment verified for team: BayesBandits (team_abc123)
[sys] Team can now access gameplay commands
```

**Errors:**
- Team not found: "Team not found: team_xyz"
- No wallet bound: "wallet not found"

#### `payment list-pending`
List all teams with unpaid or pending payment status.

**Output:**
```
[sys] Teams with pending payments: 3
[sys] 1. BayesBandits (team_abc123)
[sys]    Wallet: 0x742d35cc6634c0532925a3b844bc9e7595f0beb | Status: unpaid
[sys] 2. QuantGarden (team_def456)
[sys]    Wallet: 0x1234567890abcdef1234567890abcdef12345678 | Status: pending
```

#### `payment report`
Generate payment summary statistics.

**Output:**
```
[sys] === PAYMENT REPORT ===
[sys] Total Teams: 10
[sys] Verified: 7
[sys] Pending: 2
[sys] Unpaid: 1
[sys] Verification Rate: 70.0%
```

## Security Features

### Address Validation
- EVM address format: `0x` + 40 hexadecimal characters
- Case-insensitive (normalized to lowercase)
- Regex validation: `^0x[0-9a-fA-F]{40}$`

### Duplicate Prevention
- Each wallet can only be bound to one team
- Teams can rebind to a different wallet (old binding removed)
- Address index prevents duplicate bindings

### Audit Trail
- All wallet operations logged with timestamp
- Operation types: bind, verify, check, unbind
- Includes team ID, wallet address, status, message
- Limited to last 1000 operations in memory
- Persisted to `wallets.json`

### Payment Status Flow
```
unpaid → (admin verify) → verified
unpaid → (set pending) → pending → (admin verify) → verified
```

### Access Control
- Gameplay commands require `payment_status == "verified"`
- Read-only commands always allowed
- Admin commands available to all teams (trust-based for now)

## File Storage

### wallets.json
Located at: `/ssh-server/wallets.json`

**Structure:**
```json
{
  "bindings": [
    {
      "team_id": "team_abc123",
      "team_name": "BayesBandits",
      "wallet_address": "0x742d35cc6634c0532925a3b844bc9e7595f0beb",
      "payment_status": "verified",
      "payment_method": "manual",
      "bound_at": "2026-01-04T10:30:00Z",
      "payment_verified_at": "2026-01-04T11:00:00Z",
      "verified_by": "admin_team"
    }
  ],
  "operations": [
    {
      "id": "op_1704367800000000000",
      "team_id": "team_abc123",
      "operation": "bind",
      "wallet_address": "0x742d35cc6634c0532925a3b844bc9e7595f0beb",
      "status": "success",
      "message": "wallet bound successfully",
      "timestamp": "2026-01-04T10:30:00Z"
    }
  ]
}
```

**Permissions:** `0600` (read/write for owner only)

## Integration Points

### Server Initialization
```go
// main.go
walletRegistry, err := wallets.NewRegistry(walletsFile)
if err != nil {
    log.Error("Could not initialize wallet registry", "error", err)
    os.Exit(1)
}
```

### Payment Enforcement
```go
// Before gameplay commands
func (m *model) handleForecast(parts []string) {
    if !m.requirePayment() {
        return  // Blocks execution if not verified
    }
    // ... rest of command logic
}
```

### Command Routing
```go
// executeCommand
case "wallet":
    m.handleWallet(parts)
case "payment":
    m.handlePayment(parts)
```

## Testing Checklist

- [ ] Bind valid EVM address (0x + 40 hex)
- [ ] Reject invalid addresses (wrong length, invalid chars, missing 0x)
- [ ] Prevent duplicate address bindings
- [ ] Allow wallet rebinding for same team
- [ ] Block gameplay commands when unpaid
- [ ] Allow gameplay commands when verified
- [ ] Admin can verify payments
- [ ] Payment status transitions work
- [ ] Audit log captures all operations
- [ ] Data persists to wallets.json
- [ ] Data loads correctly on restart
- [ ] Wallet info displays correctly
- [ ] Wallet history shows operations
- [ ] Payment report shows statistics

## Future Enhancements

1. **Automatic Payment Detection**
   - Monitor blockchain for payments
   - Auto-verify when payment received
   - Set status to "pending" during confirmation

2. **Checksum Validation**
   - Validate EIP-55 checksummed addresses
   - Warn on invalid checksums

3. **Multi-Chain Support**
   - Support Solana, Bitcoin addresses
   - Store chain type with binding

4. **Payment Amounts**
   - Track expected vs actual payment amount
   - Support partial payments
   - Grace period for underpayments

5. **Role-Based Access**
   - Restrict admin commands to specific teams
   - Admin authentication/authorization
   - Audit admin actions separately

6. **Refund Tracking**
   - Record refunds
   - Update payment status on refund

## Troubleshooting

### "Team not verified for payment"
**Cause:** Payment status is not "verified"
**Solution:**
1. Check wallet binding: `wallet info`
2. If no wallet: `wallet bind <address>`
3. Contact admin for payment verification

### "Wallet address already bound to another team"
**Cause:** Another team already bound this address
**Solution:** Use a different wallet address

### "Invalid wallet address format"
**Cause:** Address doesn't match EVM format
**Solution:** Ensure address is 0x + 40 hex characters
**Example:** `0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb`

### Payment verified but still blocked
**Cause:** Registry not loaded or corrupted
**Solution:**
1. Restart SSH server
2. Check `wallets.json` for team binding
3. Re-verify payment if needed

## License and Attribution

Part of the LuckHack tournament infrastructure.
Implements secure payment verification for competitive gameplay.
