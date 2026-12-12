# Cobalt Telegram Bot: self-hosted video & photo downloader for Telegram

A **Telegram bot for [cobalt](https://github.com/imputnet/cobalt)**. Send it a link from YouTube, Instagram, TikTok, X (Twitter), Reddit and many other sites, and it sends the video or photos back in the chat.

You run it yourself (on your PC or a cheap VPS), so it is **private, free, and has no ads**. Written in Go, runs in Docker.

> Unofficial project. Not affiliated with cobalt or imputnet. Only download content you have the right to download.

## What you need

- A Telegram account
- A computer with [Docker](https://docs.docker.com/get-docker/) (your PC, or a VPS running Linux)
- About 10 minutes

## Setup, step by step

### 1. Create your bot and get its token

1. Open Telegram and talk to [@BotFather](https://t.me/BotFather).
2. Send `/newbot` and answer the two questions (a name, then a username ending in `bot`).
3. BotFather replies with a **token** that looks like `123456789:AAExampleExampleExample`. Copy it and keep it secret. Anyone with it controls your bot.

### 2. Find your Telegram chat ID

The bot only answers people you allow. Talk to [@userinfobot](https://t.me/userinfobot) and it replies with your **Id**, a number like `123456789`. Copy it.

### 3. Install Docker

- **Windows / Mac:** install [Docker Desktop](https://www.docker.com/products/docker-desktop/) and open it once.
- **Linux or a VPS:** run `curl -fsSL https://get.docker.com | sh`

You also need [git](https://git-scm.com/downloads) to download the code.

### 4. Download the bot

```
git clone https://github.com/YOUR-USERNAME/cobalt-telegram-bot.git
cd cobalt-telegram-bot
```

(Replace `YOUR-USERNAME` with the account that hosts this repository.)

### 5. Add your settings

Copy the example settings file:

```
cp .env.example .env
```

(On Windows PowerShell: `copy .env.example .env`.)

Open `.env` in any text editor and fill in:

```
TELEGRAM_TOKEN=the token from step 1
ALLOWED_CHAT_IDS=the number from step 2
```

To let friends use it, add their IDs separated by commas: `ALLOWED_CHAT_IDS=111,222,333`.

### 6. Start it

```
docker compose up -d --build
```

The first run takes a few minutes. It starts two things: cobalt (does the downloading) and the bot (talks to Telegram).

### 7. Try it

Open your bot in Telegram, press **Start**, and send a link such as a YouTube video. The file should arrive in a few seconds.

## Everyday commands

| What | Command |
| --- | --- |
| See what the bot is doing | `docker compose logs -f bot` |
| Stop it | `docker compose down` |
| Update to the newest version | `git pull` then `docker compose up -d --build` |

## Running on a VPS

Follow the exact same steps on your server (connect with SSH first). The bot keeps running after you close the terminal and restarts by itself after a reboot.

**YouTube says "couldn't download" on a VPS?** YouTube blocks most datacenter IP addresses. Other sites usually work fine. To fix YouTube, route cobalt through a residential proxy: buy one from a proxy provider and add this line to `.env`:

```
COBALT_PROXY=http://username:password@proxy-host:port
```

Then run `docker compose up -d --build` again. Residential proxies are billed per GB, so every video you download costs a little.

## Good to know

- **Size limit:** Telegram lets bots send files up to **50 MB**. Bigger videos fail.
- **Photo albums** arrive as separate photos, one message each.
- **Keep it private.** Never post your `.env` file or token. If a token leaks, send `/revoke` to BotFather.
- **Nothing happens when a stranger messages the bot.** It silently ignores every chat that is not in `ALLOWED_CHAT_IDS`.

## Auto-deploy with Coolify (optional, for developers)

The included GitHub Actions workflow runs the tests on every push. If you add the secrets `COOLIFY_WEBHOOK` and `COOLIFY_TOKEN` to your fork, it also tells [Coolify](https://coolify.io) to redeploy after tests pass. Without those secrets the deploy step is skipped.

## Development

The only thing you need is Docker. Run the tests with:

```
docker run --rm -v "$PWD:/app" -w /app golang:1.24-alpine go test ./...
```

## License

[MIT](LICENSE). cobalt itself is a separate project under its own license.

---

Keywords: cobalt telegram bot, telegram video downloader bot, self-hosted telegram downloader, cobalt.tools telegram, youtube instagram tiktok twitter downloader bot.
