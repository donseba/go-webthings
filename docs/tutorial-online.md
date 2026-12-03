# Put it online

Put the bakery's site on a server of its own, with its own domain and HTTPS, and keep backups of it. The site runs in Docker behind Caddy, which gets the certificate by itself. It builds on the tutorial [A module of your own](tutorial-own-module.md) and takes about an hour, most of it waiting for the server and the domain.

![The first administrator account, created on the site online](https://docs.gowebthings.com/assets/tutorials/online/setup.png)

## Before you start

You need the site of the tutorial [A module of your own](tutorial-own-module.md), in its folder `corner-bakery`, and:

- **A server.** A small Linux server is enough for a site like the bakery's: one processor and 1 GB of memory, with Ubuntu 24.04. Any provider of virtual servers will do; the [public demo](https://demo.gowebthings.com) runs on one like it. Choose that you sign in with an SSH key, and note the server's IP address.
- **A domain.** At the company where you registered it, point the name the site gets to the server: an `A` record with the server's IPv4 address, and an `AAAA` record with its IPv6 address if it has one. This tutorial uses `bakery.example.com`; use your own name everywhere it says that.
- **Open ports.** If the provider has a firewall for the server, let in ports 22 (SSH), 80 and 443.

DNS takes a while to reach everyone, from minutes to hours. Check with `ping bakery.example.com` on your own computer that the name leads to the server before you start the site.

## Docker on the server

Sign in to the server and install Docker, its Compose plugin and `sqlite3`, for the backups:

```sh
ssh bakery.example.com
sudo apt update
sudo apt install -y docker.io docker-compose-v2 sqlite3
sudo usermod -aG docker $USER
```

`usermod` lets you use Docker without `sudo` from your next sign-in on. Sign out with `exit` and sign in again.

## The image and the proxy

Two containers will run on the server: the site, and [Caddy](https://caddyserver.com) in front of it, which answers on ports 80 and 443, gets a certificate for the domain from Let's Encrypt and renews it, and passes the requests on to the site. Three files in the site's folder describe them.

Create `Dockerfile`, the site's image:

```dockerfile
FROM alpine:3.24

RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -H -u 10001 website \
    && mkdir /data \
    && chown website /data

WORKDIR /app
COPY bin/website /app/website
COPY templates /app/templates
COPY translations /app/translations

ENV WEBTHINGS_LISTEN=:8092 \
    WEBTHINGS_STATE_DIR=/data

USER website
EXPOSE 8092
STOPSIGNAL SIGTERM
ENTRYPOINT ["/app/website"]
```

The image holds the site's program, built on your computer below, and the folders it reads: the themes and the translations. `ca-certificates` lets the site send e-mail over TLS, and `tzdata` knows the timezones. The site runs as a user of its own, `website`, and keeps its state in `/data`: the database and the uploads.

Create `compose.yaml`, which runs both containers:

```yaml
services:
  site:
    build: .
    restart: unless-stopped
    env_file: .env
    volumes:
      - ./state:/data
    stop_grace_period: 15s

  caddy:
    image: caddy:2-alpine
    restart: unless-stopped
    ports:
      - "80:80"
      - "443:443"
      - "443:443/udp"
    volumes:
      - ./Caddyfile:/etc/caddy/Caddyfile:ro
      - caddy-data:/data
      - caddy-config:/config

volumes:
  caddy-data:
  caddy-config:
```

Only Caddy opens ports to the internet; the site is reachable from Caddy only, by its name `site`. The site's state goes in the folder `state` next to the file, where the backups below find it. `restart: unless-stopped` starts both again after a reboot of the server, and `stop_grace_period` gives the site the time to finish what it was doing when it stops.

Create `Caddyfile`, with your domain:

```text
bakery.example.com {
    reverse_proxy site:8092
}
```

That is all Caddy needs: the certificate, the redirect from HTTP to HTTPS and the headers that tell the site who the visitor is come on their own.

## Build and copy

The server runs Linux, most likely on an Intel or AMD processor. Build the site's program for it, in `corner-bakery` on your own computer:

```sh
GOOS=linux GOARCH=amd64 task build
```

`task build` writes a program without any outside dependency to `bin/website`; `GOOS` and `GOARCH` make it one for Linux. For a server with an ARM processor, use `GOARCH=arm64`. Then copy the program and the files the image needs to a folder `corner-bakery` on the server:

```sh
rsync -av --delete bin templates translations Dockerfile compose.yaml Caddyfile bakery.example.com:corner-bakery/
```

Your content stays on your computer: the site online starts empty, with an account of its own. [Backups](#backups) shows how to bring a site's content along.

## The settings

The settings of the site online, and its secrets, such as the password of the mail server, live on the server only. Sign in to the server and go to the folder:

```sh
ssh bakery.example.com
cd corner-bakery
```

Create `.env` there:

```text
WEBTHINGS_NAME=Corner Bakery
WEBTHINGS_BASE_URL=https://bakery.example.com
WEBTHINGS_TRUSTED_PROXIES=172.16.0.0/12
WEBTHINGS_SMTP_HOST=smtp.example.com
WEBTHINGS_SMTP_USERNAME=website@bakery.example.com
WEBTHINGS_SMTP_PASSWORD=the-password-of-your-mail-account
WEBTHINGS_SMTP_FROM=Corner Bakery <hello@bakery.example.com>
```

- `WEBTHINGS_NAME` is the name the admin shows.
- `WEBTHINGS_BASE_URL` is the site's public address, for the links in e-mail, the sitemap and the password reset.
- `WEBTHINGS_TRUSTED_PROXIES` are the addresses Docker gives its containers. The site believes what Caddy says about the visitor, such as the visitor's address, from these addresses only; nothing but Caddy reaches the site there.
- The `WEBTHINGS_SMTP_` lines are the mail server, as in [Visitors and e-mail](tutorial-visitors.md), now of your mail provider. Your provider gives the server, the user name and the password.

`.env` has no `WEBTHINGS_DEVELOPMENT` and no `WEBTHINGS_INSECURE_HTTP`: online the site keeps its page cache, shows visitors no details of an error, and sends the admin's cookie over HTTPS only. Make the file readable for you only, and make the folder for the state, owned by the user of the image:

```sh
chmod 600 .env
mkdir state
sudo chown 10001 state
```

## Start

Still on the server, in `corner-bakery`, build the image and start both containers:

```sh
docker compose up -d --build
```

The first start creates the database, and logs a link to create the first administrator account, because the site has none yet:

```sh
docker compose logs site
```

```text
INFO no account exists yet: open this link to create the first administrator account setup="https://bakery.example.com/admin/setup?token=…"
```

Open the link; Caddy got the certificate for the domain as it started. Enter your e-mail address, your name and a password of at least 12 characters, and choose **Create account**.

The admin then leads you through the setup guide, as in [Your first site](tutorial-first-site.md). This time choose the bakery's own theme under **Theme**, **Corner Bakery**, and under **E-mail** send the test e-mail: it now arrives in your own inbox. Under **Security**, set **Content-Security-Policy** to **Enforce**: the bakery's theme has no inline scripts or styles, so browsers may refuse everything else.

The site is online at https://bakery.example.com. Write its pages, the news and the breads of the week as you did on your own computer.

## Updates

When you change the site on your computer, such as a template or the bread module, build it, copy it and start it again:

```sh
GOOS=linux GOARCH=amd64 task build
rsync -av --delete bin templates translations Dockerfile compose.yaml Caddyfile bakery.example.com:corner-bakery/
ssh bakery.example.com "cd corner-bakery && docker compose up -d --build"
```

`rsync` leaves `.env` and `state` on the server alone. The site stops for a few seconds while the new image starts; a new table of a module is created at that start.

## Backups

A backup holds the database and the uploads, and is only worth something somewhere else than the server.

In the admin online, open **Backup**, under **System**, and choose **Download backup**. Your browser saves a zip file with the database, `site.sqlite`, and the uploads, `media/`, at that moment.

![Downloading a backup in the admin](https://docs.gowebthings.com/assets/tutorials/online/backup.png)

For a backup every night without you, let the server make one. In `corner-bakery` on the server, try the commands first:

```sh
mkdir -p backups
sqlite3 state/site.sqlite ".backup 'backups/site.sqlite'"
tar -czf backups/media.tar.gz -C state media
```

`sqlite3` copies the database while the site runs, and `tar` packs the uploads. Then add them to the server's schedule with `crontab -e`, here at 3:15 every night, each day of the week in files of its own, so you keep the last seven:

```text
15 3 * * * cd ~/corner-bakery && sqlite3 state/site.sqlite ".backup 'backups/site-$(date +\%a).sqlite'" && tar -czf backups/media-$(date +\%a).tar.gz -C state media
```

Copy `backups/` to another computer now and then, such as with `rsync -av bakery.example.com:corner-bakery/backups/ bakery-backups/` on yours: a server that is gone takes its backups with it.

To restore a backup from the admin, copy its zip to the server, here as `backup.zip` in `corner-bakery`:

```sh
scp corner-bakery-backup-20261204-0915.zip bakery.example.com:corner-bakery/backup.zip
```

Then, on the server in `corner-bakery`, stop the site, put the old state aside and unpack the backup in its place:

```sh
docker compose stop site
mv state state-before-restore
mkdir state
unzip backup.zip -x manifest.json -d state
sudo chown -R 10001 state
docker compose start site
```

The site starts with the content of the backup. Keep `state-before-restore` until you have checked it. The same steps bring the content of your own computer online: download a backup in the admin on your computer and restore it on the server. The accounts come along with it, so first give `admin@example.test` your own e-mail address and a new password under **Your account**, and delete the account of Sam.

## What you built

- A program for Linux, built on your computer, in a small image with the themes and the translations.
- Caddy in front of the site, with HTTPS and a certificate that renews itself.
- The site's settings and secrets in `.env`, on the server only.
- Updates with one build, one copy and one command.
- Backups by hand and every night, and the way back from a backup.

## Next steps

- [Deployment](deployment.md) covers what this tutorial leaves out, such as health checks, metrics and logs, a site behind nginx, and systemd instead of Docker.
- [Databases](databases.md) explains backups in full, and PostgreSQL and MySQL for larger sites.
- [Configuration](configuration.md#the-starters-environment-variables) lists every variable the starter reads.
