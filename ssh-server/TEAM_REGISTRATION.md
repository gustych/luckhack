# Team Registration and SSH Key Management

## Overview

LuckHack now requires team registration before you can connect to the SSH server. This document explains how to register your team and manage SSH keys.

## Security Implementation

Previously, the SSH server accepted ALL public keys (security vulnerability). Now:
- Only registered teams can connect
- SSH keys must be registered in advance
- Each team can have multiple SSH keys
- Team status is validated (must be "active")
- All authentication attempts are logged

## Registration Process

### Step 1: Register Your Team

Use the registration tool to create your team:

```bash
cd /Users/gusta/1_Projects/luckhack/ssh-server
go run cmd/register/main.go
```

You will be prompted for:
1. **Team Name**: Your team's name (e.g., "BayesBandits")
2. **Email**: Contact email for your team
3. **SSH Public Key**: Your public key (from `~/.ssh/id_ed25519.pub` or similar)

Example:
```
Team Name: MyAwesomeTeam
Email: team@example.com
SSH Public Key:
> ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIJQw... user@hostname
```

### Step 2: Save Your Team ID

After successful registration, you'll receive a Team ID like:
```
Team ID: team_a1b2c3d4e5f6...
```

**Keep this ID safe!** You'll need it to manage your team.

### Step 3: Connect via SSH

Connect to the server using the registered SSH key:
```bash
ssh -p 2222 username@server-host
```

Or use the no-registration entry point:
```bash
ssh alfred.escher@demo.luckhack.ch -p 2222
```

If your key is registered (or you use a seeded user), you'll be authenticated and enter the LuckHack game interface.

## Team Management Commands

Once connected, you can manage your team using these commands:

### View Team Info
```
team info
```
Shows:
- Team ID
- Team Name
- Email
- Status
- Creation date
- Number of registered SSH keys

### List Registered Keys
```
team list-keys
```
Displays all SSH public keys registered for your team.

### Add Additional SSH Keys
```
team add-key ssh-ed25519 AAAAC3NzaC1lZDI1NTE5... user@hostname
```
Allows you to register additional SSH keys for team members.

## Data Storage

Team data is stored in `teams.json` in the following format:
```json
[
  {
    "id": "team_a1b2c3d4e5f6...",
    "name": "MyAwesomeTeam",
    "email": "team@example.com",
    "ssh_public_keys": [
      "ssh-ed25519 AAAAC3Nza..."
    ],
    "created_at": "2026-01-04T10:00:00Z",
    "status": "active"
  }
]
```

**Important**: The `teams.json` file should be backed up regularly and kept secure.

## Authentication Flow

### SSH Key Auth (registered teams)
1. Client attempts SSH connection with public key
2. Server looks up team by SSH key fingerprint
3. If team found and status is "active", authentication succeeds
4. Team ID and name are attached to the session
5. User can now interact with the game and team management commands

### Password Auth (seeded users)
- `alfred.escher`: single-player entry point, no password required, seeded in DB on startup
- `demo`: creates an ephemeral team per connection, no password required
- Other users: matched by team ID, password must equal the team's `login_token`

## Error Messages

### "Authentication failed"
- Your SSH key is not registered
- Register using the registration tool first

### "Team not active"
- Your team has been suspended or banned
- Contact administrators

### "SSH key already registered"
- This key is already associated with a team
- Use a different SSH key or contact administrators

## Security Best Practices

1. **Keep your private key secure**: Never share your private SSH key
2. **Use strong keys**: Prefer Ed25519 or RSA 4096-bit keys
3. **One key per person**: Each team member should have their own SSH key
4. **Regular audits**: Use `team list-keys` to verify registered keys
5. **Remove unused keys**: Contact administrators to remove old keys

## Troubleshooting

### Can't find your public key?
```bash
cat ~/.ssh/id_ed25519.pub
# or
cat ~/.ssh/id_rsa.pub
```

### Generate a new SSH key?
```bash
ssh-keygen -t ed25519 -C "your.email@example.com"
```

### Test your connection?
```bash
ssh -v -p 2222 username@server-host
```
The `-v` flag shows verbose output for debugging.

## Migration from Old System

If you were using the old "accept all keys" system:
1. Teams must re-register using the registration tool
2. Old connections will be rejected
3. No data migration needed; game state is separate from authentication

## Support

For issues or questions:
- Check server logs for detailed error messages
- Verify your SSH key format is correct
- Ensure `teams.json` has proper permissions (0600)
