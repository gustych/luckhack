# LuckHack Security Quick Start

## What Changed?

The SSH server now requires team registration. The previous "accept all SSH keys" vulnerability has been replaced with proper authentication.

## For Tournament Participants

### 1. Get Your SSH Public Key

```bash
# View your public key
cat ~/.ssh/id_ed25519.pub

# Don't have one? Generate it:
ssh-keygen -t ed25519 -C "your.email@example.com"
```

### 2. Register Your Team

```bash
cd ssh-server
go run cmd/register/main.go
```

Provide:
- **Team Name**: Your team name (e.g., "BayesBandits")
- **Email**: Contact email
- **SSH Public Key**: Paste your public key from step 1

You'll receive a Team ID. **Save this!**

### 3. Connect to the Server

```bash
ssh -p 2222 yourteam@server-host
```

Your registered SSH key will be authenticated automatically.

### 4. Manage Your Team (Once Connected)

```bash
# View team details
team info

# List registered SSH keys
team list-keys

# Add another team member's SSH key
team add-key ssh-ed25519 AAAAC3NzaC1... member@host
```

## For Server Administrators

### Starting the Server

```bash
cd ssh-server
go run cmd/server/main.go
```

The server will:
- Load existing teams from `teams.json`
- Validate all SSH connections against registered teams
- Log all authentication attempts
- Reject unregistered keys

### Managing Teams

Teams are stored in `teams.json`:
```json
[
  {
    "id": "team_a1b2c3d4...",
    "name": "TeamName",
    "email": "team@example.com",
    "ssh_public_keys": ["ssh-ed25519 AAAA..."],
    "created_at": "2026-01-04T10:00:00Z",
    "status": "active"
  }
]
```

#### Suspend a Team
Edit `teams.json` and change `"status": "active"` to `"status": "suspended"`.
Restart the server.

#### Ban a Team
Change status to `"banned"` in `teams.json`. Restart the server.

#### Reactivate a Team
Change status back to `"active"`. Restart the server.

### Security Best Practices

1. **Backup teams.json regularly**
   ```bash
   cp teams.json teams.json.backup.$(date +%Y%m%d)
   ```

2. **Set proper permissions**
   ```bash
   chmod 600 teams.json
   ```

3. **Monitor authentication logs**
   - Check server logs for failed auth attempts
   - Look for suspicious patterns

4. **Review registered teams periodically**
   ```bash
   cat teams.json | jq '.[] | {name, email, key_count: (.ssh_public_keys | length)}'
   ```

## Testing

Run the test suite:
```bash
./test_registration.sh
```

This verifies:
- Team registration works
- Duplicate keys are rejected
- teams.json is created properly
- Multiple teams can register

## Troubleshooting

### "Authentication failed"
Your SSH key is not registered. Register using `cmd/register/main.go`.

### "Team not active"
Your team has been suspended or banned. Contact administrators.

### "SSH key already registered"
This key is already associated with another team. Use a different key.

### Can't connect to server
1. Verify server is running: `ssh -v -p 2222 server-host`
2. Check your SSH key is loaded: `ssh-add -l`
3. Verify server logs for authentication errors

## Migration Notes

If you were testing the old "accept all" version:
1. All teams must re-register
2. No game data is lost (authentication is separate from game state)
3. Remove old SSH keys from `~/.ssh/known_hosts` if needed

## Security Features

- SSH key-based authentication only (no passwords)
- Team status enforcement (active/suspended/banned)
- Multiple keys per team
- Cryptographic team ID generation
- Comprehensive authentication logging
- Protected data storage

## Support

For detailed documentation, see:
- [TEAM_REGISTRATION.md](TEAM_REGISTRATION.md) - Full registration guide
- [README.md](README.md) - General project documentation
