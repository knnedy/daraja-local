# Daraja Local

[![Release](https://img.shields.io/github/v/release/knnedy/daraja-local)](https://github.com/knnedy/daraja-local/releases)
[![CI](https://github.com/knnedy/daraja-local/actions/workflows/ci.yaml/badge.svg?branch=main)](https://github.com/knnedy/daraja-local/actions/workflows/ci.yaml)
[![License: MIT](https://img.shields.io/github/license/knnedy/daraja-local)](LICENSE)

Daraja Local is Safaricom's M-Pesa Daraja API, running on your machine. Point your app at it instead of the sandbox and test STK Push, C2B, B2C, B2B, Account Balance, Transaction Status and Reversal, offline.

Safaricom's sandbox needs a public callback URL and a sign-up, and it can't make a payment fail when you want it to. Daraja Local needs neither, and you decide every outcome: approve a payment, fail it with a wrong PIN, let it time out, run an account dry, or reject a C2B payment from your own validation endpoint. Callbacks go straight to `localhost`, so you don't need a tunnel.

It's a single binary with a dashboard built in. It listens on `127.0.0.1` only and keeps its data in `~/.daraja-local`.

## Install

On Linux or macOS:

```bash
curl -fsSL https://raw.githubusercontent.com/knnedy/daraja-local/main/install.sh | sh
```

This installs to `/usr/local/bin` and, on a Linux desktop, adds Daraja Local to your apps menu. On Windows, download the `.zip` from [Releases](https://github.com/knnedy/daraja-local/releases) and run `daraja-local.exe` from a terminal. [Other ways to install](#other-ways-to-install) are below.

## Quickstart

**1. Start it** with `daraja-local`, or from your apps menu. The dashboard opens in your browser, at `http://127.0.0.1:7060` by default.

**2. Create a project.** Each project gets its own consumer key, consumer secret, shortcode, passkey and B2C initiator.

**3. Point your app at it.** Settings has a `.env` file to download with every value your app needs:

```
DARAJA_BASE_URL=http://127.0.0.1:7060
DARAJA_CONSUMER_KEY=...
DARAJA_CONSUMER_SECRET=...
DARAJA_SHORTCODE=...
DARAJA_PASSKEY=...
```

Use `DARAJA_BASE_URL` wherever your code calls `https://sandbox.safaricom.co.ke`. If that URL is hardcoded, make it configurable first. Moving to the real API later means changing these values, not your code.

**4. Send an STK Push** from your app, or with these variables exported:

```bash
TOKEN=$(curl -s -u "$DARAJA_CONSUMER_KEY:$DARAJA_CONSUMER_SECRET" \
  "$DARAJA_BASE_URL/oauth/v1/generate?grant_type=client_credentials" \
  | grep -o '"access_token":"[^"]*"' | cut -d'"' -f4)

TIMESTAMP=$(date +%Y%m%d%H%M%S)
PASSWORD=$(printf '%s%s%s' "$DARAJA_SHORTCODE" "$DARAJA_PASSKEY" "$TIMESTAMP" | base64 | tr -d '\n')

curl -X POST "$DARAJA_BASE_URL/mpesa/stkpush/v1/processrequest" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d "{
    \"BusinessShortCode\": \"$DARAJA_SHORTCODE\",
    \"Password\": \"$PASSWORD\",
    \"Timestamp\": \"$TIMESTAMP\",
    \"TransactionType\": \"CustomerPayBillOnline\",
    \"Amount\": \"100\",
    \"PartyA\": \"254712345678\",
    \"PartyB\": \"$DARAJA_SHORTCODE\",
    \"PhoneNumber\": \"254712345678\",
    \"CallBackURL\": \"http://localhost:4000/payments/callback\",
    \"AccountReference\": \"Order-1\",
    \"TransactionDesc\": \"Test payment\"
  }"
```

**5. Choose what happens.** The M-Pesa prompt appears on the phone on the STK Push page. Approve it, enter a wrong PIN, report insufficient funds, cancel, or leave it to time out. Daraja Local then posts the callback to your `CallBackURL`, and the Request log shows every step.

Every API page shows its request as runnable code in cURL, Node, Python, PHP and Go.

## What you can test

| API                | Routes                                                                   | What you control                                                         |
| ------------------ | ------------------------------------------------------------------------ | ------------------------------------------------------------------------ |
| OAuth              | `GET /oauth/v1/generate`                                                 | Rotate a project's keys from Credentials                                 |
| STK Push           | `POST /mpesa/stkpush/v1/processrequest`                                  | Each outcome, on a simulated phone; resend any callback                  |
| STK Push Query     | `POST /mpesa/stkpushquery/v1/query`                                      | Answers for pending, finished and unknown requests                       |
| C2B                | `POST /mpesa/c2b/v1/registerurl`, `/v2/registerurl`, `/v1/simulate`, `/v2/simulate` | Pay from a customer's phone; your `ValidationURL` accepts or rejects it |
| B2C                | `POST /mpesa/b2c/v1/paymentrequest`, `/v3/paymentrequest`                | The account balance, and a forced failure for the next payout            |
| B2B                | `POST /mpesa/b2b/v1/paymentrequest`                                      | Pay Bill and Buy Goods payments from accounts you fund                   |
| Account Balance    | `POST /mpesa/accountbalance/v1/query`                                    | The balance of each account                                              |
| Transaction Status | `POST /mpesa/transactionstatus/v1/query`                                 | Look up any receipt Daraja Local issued                                  |
| Reversal           | `POST /mpesa/reversal/v1/request`                                        | Reverse a customer payment                                               |

Not implemented: B2C Account Top Up, Business to Pochi, Tax Remittance, Dynamic QR, Bill Manager and Ratiba.

Requests are checked as Daraja checks them. The password, phone and amount rules, error codes, HTTP statuses and ID formats follow what the live sandbox returns, so a malformed request fails the same way. B2C, B2B, balance, status and reversal requests need a real `SecurityCredential`, built from your project's initiator and certificate. Callbacks are real HTTP requests to your URLs, retried when your server is down.

## Usage

```
Usage: daraja-local [flags]      start the emulator
       daraja-local quit        stop the one that is running
       daraja-local update      replace this binary with the latest release
       daraja-local uninstall   remove Daraja Local, and your projects if you say so

Flags:
  -browser
    	open the dashboard in your browser when it starts (default true)
  -data-dir string
    	where projects and the request log are kept; overrides DARAJA_LOCAL_DATA_DIR (default ~/.daraja-local)
  -expose
    	allow -host to be reachable from other machines: apps use HTTP or HTTPS, the dashboard HTTPS with a new link each run
  -host string
    	interface to listen on; anything but loopback needs -expose (default 127.0.0.1)
  -port string
    	port to listen on; overrides DARAJA_LOCAL_PORT (default: first free from 7060)
  -tls-cert string
    	serve HTTPS with this certificate (PEM) instead of one made for -expose
  -tls-key string
    	the private key (PEM) for -tls-cert
  -version
    	print the version and exit
```

```bash
# start, and open the dashboard
daraja-local

# a fixed port, without opening the browser (for scripts, CI or Docker)
daraja-local -port 9000 -browser=false

# a separate set of projects, e.g. one per client or per test run
daraja-local -data-dir ./daraja-data -port 7070

# reachable from Docker, a VM or a phone on your Wi-Fi: apps use HTTP or HTTPS,
# the dashboard HTTPS with a new link each run
daraja-local -host 0.0.0.0 -expose

# stop the copy started from the apps menu, or in another terminal
daraja-local quit
```

Running `daraja-local` again while it's already running opens the running copy instead of starting a second one on the same data. To run two side by side, give each its own `-port` and `-data-dir`. Without `-port`, the first free port from 7060 is used; with it, Daraja Local refuses to start if that port is taken.

`-port` and `-data-dir` also have environment variables, `DARAJA_LOCAL_PORT` and `DARAJA_LOCAL_DATA_DIR`. A flag wins over its variable.

The dashboard only answers the browser Daraja Local opened, which it gives an access token. Your app's calls to Daraja's API use its consumer key and secret as usual and don't need the token. See [the access token](docs/getting-started.md#the-dashboards-access-token) and [reaching it from Docker or another device](docs/getting-started.md#reaching-it-from-docker-a-vm-or-another-device).

## Documentation

| Guide                                                   | What's in it                                                        |
| ------------------------------------------------------- | ------------------------------------------------------------------- |
| [Getting started](docs/getting-started.md)              | Install, first run, creating a project, finding your credentials    |
| [Using it with your app](docs/using-with-your-app.md)   | Pointing your backend at Daraja Local, callback URLs, code examples |
| [STK Push](docs/stk-push.md)                            | Request shape, outcomes and ResultCodes, callbacks, timeouts        |
| [C2B](docs/c2b.md)                                      | Registering URLs, simulating payments, validation and confirmation  |
| [B2C](docs/b2c.md)                                      | Initiator and SecurityCredential, payouts, results and failures     |
| [B2B and Account Balance](docs/b2b.md)                  | Paying other businesses, your simulated accounts, balance results   |
| [Transaction Status and Reversal](docs/transactions.md) | Looking receipts up, reversing payments, result codes               |
| [Request log](docs/request-log.md)                      | Searching, filtering and reading the log                            |
| [Fidelity](docs/fidelity.md)                            | What matches Daraja, with sources and confidence, and what doesn't  |
| [Troubleshooting](docs/troubleshooting.md)              | The errors you'll actually hit and what they mean                   |

## Before you go live

Daraja Local is for building and testing. Run your integration against Safaricom's own sandbox before going live.

Its behaviour follows Daraja's documentation and what the live sandbox returns. Where the two disagree, or a detail couldn't be checked, [Fidelity](docs/fidelity.md) says so and gives a confidence level. A few details are Daraja Local's own choices, such as callback retry timing and refusing `simulate` before `registerurl`.

C2B payloads carry no customer details. Name fields arrive blank, and `MSISDN` hides the number: masked after a v2 registration, SHA-256 hashed after v1.

## Updating and uninstalling

When a new release is out, the sidebar shows **Update to x.y.z**. Choose **Update and restart** and the page comes back on the new version, with your projects and logs kept. To do it from a terminal instead, run `daraja-local update`, with `sudo` if it's in `/usr/local/bin`. `daraja-local --version` shows what you have.

Versions before 0.3.0 can't update themselves. Update those with the install script:

```bash
curl -fsSL https://raw.githubusercontent.com/knnedy/daraja-local/main/install.sh | sh -s -- update
```

To uninstall, run `daraja-local uninstall`. It stops a running copy, asks whether to delete your projects and request log too, and removes the apps menu entry and the binary. If the binary is in a system folder, it tells you the `sudo rm` to finish with. On versions before 0.4.0, use the install script:

```bash
curl -fsSL https://raw.githubusercontent.com/knnedy/daraja-local/main/install.sh | sh -s -- uninstall
```

## Other ways to install

**Another folder, or a specific version:**

```bash
curl -fsSL https://raw.githubusercontent.com/knnedy/daraja-local/main/install.sh | INSTALL_DIR=~/.local/bin sh
curl -fsSL https://raw.githubusercontent.com/knnedy/daraja-local/main/install.sh | VERSION=v0.3.0 sh
```

**By hand.** Download the archive for your platform from [Releases](https://github.com/knnedy/daraja-local/releases) and check it against `checksums.txt`:

```bash
VERSION=0.3.0
curl -fsSLO https://github.com/knnedy/daraja-local/releases/download/v${VERSION}/daraja-local_${VERSION}_linux_amd64.tar.gz
curl -fsSLO https://github.com/knnedy/daraja-local/releases/download/v${VERSION}/checksums.txt
grep "daraja-local_${VERSION}_linux_amd64.tar.gz" checksums.txt | sha256sum -c -
tar -xzf daraja-local_${VERSION}_linux_amd64.tar.gz && sudo mv daraja-local /usr/local/bin/
```

Builds exist for `linux_amd64`, `linux_arm64`, `darwin_amd64`, `darwin_arm64` and `windows_amd64`. On macOS, use `shasum -a 256 -c -` instead of `sha256sum -c -`.

## Building from source

You need Go 1.27.1+, Node.js 24 and pnpm 12.

```bash
git clone https://github.com/knnedy/daraja-local.git
cd daraja-local
make build
./bin/daraja-local
```

`make build` exports the dashboard as static files and embeds them in the Go binary at `bin/daraja-local`. For hot reload while developing, run `make dev`. [CONTRIBUTING.md](CONTRIBUTING.md) covers the full workflow.

The backend is Go with chi, and SQLite through `modernc.org/sqlite` (pure Go, no cgo), with goose and sqlc. The dashboard is a static Next.js export with React, TypeScript, Tailwind CSS, Base UI and TanStack Query. Releases are cross-compiled with GoReleaser.

## Contributing

Contributions are welcome. Read [CONTRIBUTING.md](CONTRIBUTING.md) first, and open an issue before starting anything large.

## License

MIT © 2026 [knnedy](https://github.com/knnedy). See [LICENSE](LICENSE).

Daraja Local is an independent open-source project. It is not affiliated with, endorsed by or sponsored by Safaricom. M-Pesa and Daraja are trademarks of their respective owners.
