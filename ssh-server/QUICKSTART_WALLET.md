# Wallet & Payment Quick Start

## For Teams

### 1. Register Your Team
```bash
ssh-keygen -t ed25519 -f ~/.ssh/luckhack
./register --name "YourTeamName" --email "team@example.com" --key "$(cat ~/.ssh/luckhack.pub)"
```

### 2. Connect to Server
```bash
ssh -i ~/.ssh/luckhack user@luckhack.example.com -p 2222
```

### 3. Bind Your Wallet
```bash
: wallet bind 0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb
```

**Requirements:**
- EVM wallet address (Ethereum, Polygon, Arbitrum, etc.)
- Must be 42 characters: `0x` + 40 hex characters
- Examples: MetaMask, Ledger, Trezor addresses

### 4. Check Payment Status
```bash
: wallet info
: wallet verify
```

### 5. Wait for Admin Verification
Contact tournament admin to verify your payment. You'll receive confirmation when verified.

### 6. Start Playing
Once verified, you can use all gameplay commands:
```bash
: forecast submit --protocol DriftSwap --ev 180 --sd 95
: market bid --item OracleQuerySlot --bid 18
: act --protocol DriftSwap --action swap --amount 100
: duels queue --entry 10
```

## For Admins

### Verify Team Payment
```bash
: payment verify team_abc123
```

### Check Pending Payments
```bash
: payment list-pending
```

### Generate Payment Report
```bash
: payment report
```

## Troubleshooting

### "Team not verified for payment"
1. Check if wallet is bound: `wallet info`
2. If not bound, bind wallet: `wallet bind <address>`
3. Contact admin for payment verification

### "Invalid wallet address format"
Ensure your address:
- Is exactly 42 characters
- Starts with `0x`
- Contains only 0-9 and a-f (case insensitive)

Example: `0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb`

### "Wallet already bound to another team"
Each wallet can only be used by one team. Use a different wallet address.

## Files

- **wallets.json**: Stores wallet bindings and payment status
- **WALLET_PAYMENT_SYSTEM.md**: Complete documentation
- **test_wallet_validation.sh**: Testing scenarios

## Security Notes

- Wallets stored with 0600 permissions (owner read/write only)
- All operations logged for audit trail
- Payment verification required before gameplay
- EVM address validation prevents invalid addresses
- Duplicate prevention across teams

## Support

For issues or questions:
1. Check wallet status: `wallet info`
2. View operation history: `wallet history`
3. Contact tournament admin
