# VPS Auto-Deploy

Bare repo on VPS with post-receive hook. `git push origin main` deploys automatically.

## VPS Access

```bash
ssh -p 2200 ubuntu@83.228.216.13
```

System sshd runs on port 2200. Port 22 is reserved for the game SSH container.

## Setup (done once)

```bash
sudo mkdir -p /opt/luckhack /opt/luckhack.git
sudo chown -R "$USER":"$USER" /opt/luckhack /opt/luckhack.git
git init --bare /opt/luckhack.git
cp deploy/post-receive.sample /opt/luckhack.git/hooks/post-receive
chmod +x /opt/luckhack.git/hooks/post-receive
```

## Local Git Config

Push to GitHub + VPS simultaneously:

```bash
git remote set-url --push origin https://github.com/wgusta/luckhack.git
git remote set-url --add --push origin ubuntu@83.228.216.13:/opt/luckhack.git
```

Now `git push origin main` deploys to both.

## Port Layout

| Port | Service |
|---|---|
| 22 | Game SSH (docker → 2222) |
| 80/443 | Caddy (HTTP/HTTPS) |
| 2200 | System sshd (admin) |
| 3000 | Landing (internal) |
| 5432 | Postgres (internal) |

## Firewall (ufw)

Required open ports: 22, 80, 443, 2200.

## Manual Restart

```bash
ssh -p 2200 ubuntu@83.228.216.13
cd /opt/luckhack
docker compose up -d --build
```
