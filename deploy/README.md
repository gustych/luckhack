# VPS auto-deploy (no GitHub Actions)

Set up a bare repo on the VPS with a post-receive hook that checks out the code and runs `docker compose up -d` every time you push.

## 1) On the VPS (once)

```bash
sudo mkdir -p /opt/luckhack /opt/luckhack.git
sudo chown -R "$USER":"$USER" /opt/luckhack /opt/luckhack.git
git init --bare /opt/luckhack.git

# Install Docker + Compose if not already present
sudo apt-get update && sudo apt-get install -y docker.io docker-compose-plugin
sudo usermod -aG docker "$USER" && newgrp docker

# Install the deploy hook
cp /path/to/repo/deploy/post-receive.sample /opt/luckhack.git/hooks/post-receive
chmod +x /opt/luckhack.git/hooks/post-receive
```

## 2) From your local clone (push to both remotes in one command)

Add the VPS as an additional push target so `git push origin main` sends to GitHub **and** the VPS:

```bash
# Replace github URL with your actual origin URL
git remote set-url --push origin git@github.com:YOUR_ORG/luckhack.git
git remote set-url --add --push origin ubuntu@83.228.216.13:/opt/luckhack.git
```

Now `git push origin main` will:
1) Push to GitHub.
2) Push to the VPS bare repo, triggering the post-receive hook to check out into `/opt/luckhack` and run `docker compose up -d`.

## Notes

- The hook deploys only the `main` branch (adjust `BRANCH` in `deploy/post-receive.sample` if needed).
- The hook runs `docker compose build` and `docker compose up -d` on each push; add caching or `--pull` as you like.
- Ensure ports 80/443/22 are open and DNS for `demo.luckhack.ch` and `tui.demo.luckhack.ch` points to the VPS IPs.
