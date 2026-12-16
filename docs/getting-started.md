# Getting started

This guide takes you from nothing to a running Daraja Local with a project and credentials. To send your first STK Push straight away, use the [Quickstart](../README.md#quickstart).

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/knnedy/daraja-local/main/install.sh | sh
```

This works on Linux and macOS and installs to `/usr/local/bin`. For manual downloads, Windows, or building from source, see [Installation](../README.md#installation).

## Run it

```bash
daraja-local
```

Or open **Daraja Local** from your apps menu: on Linux the install script adds it there. The dashboard opens in your browser, and the terminal shows a banner that ends with:

```
  v0.4.0   local M-Pesa Daraja API emulator
  running at  http://127.0.0.1:7060/
  database        /home/you/.daraja-local/daraja.db
```

That address serves the dashboard and is also the base URL your app talks to. Stop Daraja Local with `Ctrl+C`, with `daraja-local quit` from another terminal, or with **Quit Daraja Local** in the dashboard's status menu (bottom of the sidebar).

Running `daraja-local` again while it's running opens the running copy in your browser instead of starting a second one.

## The dashboard's access token

The dashboard can see and change your projects and keys, so it only answers a browser that has Daraja Local's access token. You rarely notice: the browser Daraja Local opens gets the token through its link and keeps it as a cookie. A different browser shows a page explaining how to get in. Run `daraja-local` again to open the dashboard with the token, or add the token kept in `~/.daraja-local/token` to the address as `?token=...`.

The token covers only the dashboard and its own API under `/api`. Your app calls Daraja's API (`/oauth/...` and `/mpesa/...`) with its consumer key and secret, as it would on Safaricom, and never needs it.

## Create a project

Everything in Daraja Local belongs to a project: its credentials, settings and request history are kept separate from every other project. Create one from the dashboard, usually one per app you're integrating.

Daraja Local generates a consumer key, consumer secret, shortcode and passkey for each project.

## Find your credentials

The Settings page has an Environment card with every value your app needs, ready to copy or download as a `.env` file:

```
DARAJA_BASE_URL
DARAJA_SHORTCODE
DARAJA_CONSUMER_KEY
DARAJA_CONSUMER_SECRET
DARAJA_PASSKEY
DARAJA_CALLBACK_URL
DARAJA_INITIATOR_NAME
DARAJA_INITIATOR_PASSWORD
DARAJA_CERT_PATH
```

To rotate credentials, use the Credentials page. Rotating issues a new consumer key, secret and passkey. The shortcode stays the same, and anything still using the old values will fail authentication.

## Configuration

Run `daraja-local -help` for every flag and command; the [README](../README.md#usage) explains them with examples. Two of the flags also have an environment variable, and a flag wins over its variable:

| Flag        | Variable                | Default                   | What it does                                                                                     |
| ----------- | ----------------------- | ------------------------- | ------------------------------------------------------------------------------------------------ |
| `-port`     | `DARAJA_LOCAL_PORT`     | `7060`, moving up if busy | Pins the port (1–65535). If it's already in use, Daraja Local exits instead of picking another. |
| `-data-dir` | `DARAJA_LOCAL_DATA_DIR` | `~/.daraja-local`         | Where `daraja.db`, the access token and update settings are kept.                                |

`DARAJA_LOCAL_ENV=development` is only for working on the dashboard itself: it allows the Next.js dev server on `http://localhost:3000` and turns the access token off.

## The port

Daraja Local prefers port `7060`. If it's taken by another program, it tries `7061`, `7062` and so on up to `7109`, and uses the first free one. The banner always shows the port it actually chose, so the address can change between runs.

If your app's configuration needs a fixed address, such as a `.env` file, pin the port with `-port`.

To run two copies side by side, give each its own `-port` and `-data-dir` so they don't share a database. Stop one with `daraja-local quit -port <port> -data-dir <dir>`.

## Reaching it from Docker, a VM or another device

By default Daraja Local listens on `127.0.0.1`, so only this machine can reach it. An app in a Docker container or a VM on default networking, or a phone on your Wi-Fi, can't.

To let them, listen on another interface and confirm it with `-expose`:

```bash
daraja-local -host 0.0.0.0 -expose
```

Exposed, anyone on the network can reach it, so Daraja Local changes how it answers:

- **Apps can use plain HTTP or HTTPS.** Daraja's API (`/oauth/...` and `/mpesa/...`) answers both on the same port, and is protected by each project's consumer key and secret as on Safaricom. The banner's `apps use` line is the HTTP address.
- **The dashboard is HTTPS only.** Daraja Local makes a certificate for `localhost`, this machine's name and its IP addresses, and keeps it in the data folder. The banner prints its fingerprint, so you can check it when your browser warns about it the first time. A dashboard page opened over HTTP is sent to HTTPS.
- **The dashboard link changes each run.** The banner prints a link with a new access token, and the token kept for local use doesn't work. A link shared once stops working when you restart.

From a Docker container, point your app at this machine over HTTP:

```bash
DARAJA_BASE_URL=http://host.docker.internal:7060
```

`host.docker.internal` works on Docker Desktop. On Linux, add `--add-host=host.docker.internal:host-gateway` to `docker run`, or `extra_hosts: ["host.docker.internal:host-gateway"]` in Compose.

To serve HTTPS with a certificate your browser and apps already trust, pass it with `-tls-cert` and `-tls-key`, for example one made with [mkcert](https://github.com/FiloSottile/mkcert).

## Where your data lives

`daraja.db` is a SQLite file in the data directory. It holds your projects, settings and request log.

Pending STK Push requests are held in memory, not in the database. A request still waiting on the Virtual Phone when you stop the server is dropped, and no callback is ever sent for it. Its log entries remain. A callback that is already being delivered when you stop the server gets up to 10 seconds to finish. If it is still retrying after that, it is abandoned and its log entry is never written.

To start fresh, stop the server and delete the data directory.

## Next steps

- [Using it with your app](using-with-your-app.md): point your backend at Daraja Local
- [STK Push](stk-push.md)
- [C2B](c2b.md)
- [Request log](request-log.md): see what your app sent and what Daraja Local sent back
- [Troubleshooting](troubleshooting.md): common problems and their fixes
- [Fidelity](fidelity.md): how Daraja Local differs from Safaricom's Daraja
