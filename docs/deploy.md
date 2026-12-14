# Deploying VighnaX

Production runs on one AWS Lightsail server (Ubuntu 24.04, 2 vCPU / 4 GB / 80 GB, Sydney, static IP
16.178.172.205) at **https://jobstride.in**, with four containers from `compose.yaml`:

| Service | What it does |
|---|---|
| `db` | Postgres 17 with pgvector. Data in the `pgdata` volume; reachable only from the other containers. |
| `caddy` | Public front door on ports 80/443: HTTPS certificate (Let's Encrypt, automatic), serves the web app, sends `/api` and `/health` to the appserver. Built by `deploy/web.Dockerfile`. |
| `appserver` | Runs migrations, then the API. Not exposed to the internet directly. |
| `worker` | Crawling, matching, form filling (dry run), alerts, cleanup. Runs Chrome. |

Settings live in `deploy/.env` on the server only (template: `deploy/env.prod.example`). Swagger is not routed
in production.

## One-time server setup

1. **Server**: Lightsail, Linux "OS only" Ubuntu 24.04, $24 plan (2 vCPU / 4 GB), dual-stack, a static IP attached,
   IPv4 and IPv6 firewall open for SSH 22, HTTP 80 and HTTPS 443. Log in with `ssh ubuntu@<ip>`.
2. **DNS** (at the domain registrar): A records for `@` and `www` → the static IP.
3. **Docker, swap and time zone** (on the server; Docker from its apt repository, see
   docs.docker.com/engine/install/ubuntu):
   ```sh
   sudo apt-get update && sudo apt-get -y upgrade
   # add Docker's apt repository, then:
   sudo apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
   sudo usermod -aG docker ubuntu             # log out and back in
   sudo fallocate -l 4G /swapfile && sudo chmod 600 /swapfile && sudo mkswap /swapfile && sudo swapon /swapfile
   echo '/swapfile none swap sw 0 0' | sudo tee -a /etc/fstab
   sudo timedatectl set-timezone Asia/Kolkata
   ```
4. **Code**: create a read-only deploy key and clone into `~/vighnax`:
   ```sh
   ssh-keygen -t ed25519 -f ~/.ssh/github_deploy -N ""
   cat ~/.ssh/github_deploy.pub     # GitHub repo → Settings → Deploy keys → Add (read only)
   printf 'Host github.com\n  IdentityFile ~/.ssh/github_deploy\n' >> ~/.ssh/config
   git clone git@github.com:sudarshanshetty2393/autoapply.git ~/vighnax
   ```
5. **Settings**: `cp ~/vighnax/deploy/env.prod.example ~/vighnax/deploy/.env`, fill in every `<...>`
   (`nano deploy/.env`), and `chmod 600 deploy/.env`. Generate the prod `CRYPTO_KEYS` after the first build:
   `docker compose run --rm appserver crypto genkey`.
6. **Google**: the OAuth client needs the origin `https://jobstride.in` and the redirect URI
   `https://jobstride.in/api/v1/auth/callback`. While the consent screen is in *Testing*, add every
   user's Gmail under Audience → Test users. To publish, fill Branding with the home page
   `https://jobstride.in`, privacy `https://jobstride.in/privacy` and terms
   `https://jobstride.in/terms`.

## First launch

```sh
cd ~/vighnax
./deploy/deploy.sh                                     # build and start db, caddy, appserver, worker; the db is created on first start
docker compose run --rm appserver seed companies       # once: the company directory
docker compose run --rm appserver seed salary-bands    # once
```

Then open https://jobstride.in, sign in with the Gmail in `AUTH_ADMINEMAILS` (you land as admin) and check:
resume upload is read within seconds, matches appear within minutes, a dry run gives a screenshot and nothing is
submitted, the Telegram test alert arrives.

## Every later deploy

Merge to `main` (CI green), then on the VM:

```sh
~/vighnax/deploy/deploy.sh
```

It pulls `main`, rebuilds, restarts with a few seconds of downtime, and the appserver runs any new migrations.

## Day to day

| Task | Command (in `~/vighnax`) |
|---|---|
| Status | `docker compose ps` |
| Logs | `docker compose logs -f worker` · `docker compose logs -f appserver` · `docker compose logs -f caddy` |
| Restart one service | `docker compose restart worker` |
| Database shell | `docker compose exec db sh -c 'psql -U "$DB_DBUSER" "$DB_DBNAME"'` |
| Change a setting | edit `deploy/.env`, then `docker compose up -d` |
| Stop everything | `docker compose down` (certificates are kept in the `caddy_data` volume) |
| Disk use | `docker system df` · free space: `docker system prune` |

## Safety

- `APPLY_SUBMITENABLED=false` is the main submit switch: while it is false nothing is submitted for anyone,
  whatever a user's dry-run setting says. `deploy.sh` warns if it is ever true.
- **Turning real submission on** (Greenhouse and Lever forms only): set `APPLY_SUBMITENABLED=true` in
  `deploy/.env`, run `docker compose up -d`. Then try one job first: open a complete dry run in History and press
  **Submit for real**. Users' Dry run setting decides whether their queue submits by itself. To stop everything at
  once, set it back to `false` and run `docker compose up -d`.
- Only one worker may poll a Telegram bot: don't run a local worker with the prod bot token.
- `deploy/.env` holds every secret. It is git-ignored and kept out of images (`.dockerignore`). Back it up in a
  password manager.
