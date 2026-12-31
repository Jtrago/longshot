# Longshot Shell

![Terminal capture of longshot-shell --demo --once with color: the gradient LONGSHOT banner above the sample market table with YES bars, spread, 24-hour volume and change columns, all fictional sample data](docs/images/demo-terminal.png)

`longshot-shell` is the public preview edition of **Longshot**, a terminal
watcher for Polymarket and Kalshi prediction markets. It showcases the look and
feel: the gradient ASCII banner, the compact layout for small screens, and the
market table, all rendered from built-in **sample data**.

> **This is a preview shell.** It does not fetch live market data, does not
> keep a watchlist, does not raise alerts, and makes no network requests. The
> live dual-venue engine is not part of this repository. All markets shown here
> are fictional.

Pure Go standard library, a single static binary for Linux `amd64` and `arm64`
(including small 80-column handheld screens).

## Install

```sh
./install.sh          # installs to ${PREFIX:-$HOME/.local/bin}/longshot-shell
```

The script picks the prebuilt binary in `bin/` for your CPU, or builds from
source if Go is installed, then verifies it with `--version`. Building from source requires
Go 1.27.5 or newer (`go.mod` pins `toolchain go1.27.5`). Manual build:

```sh
make test
make build-all        # bin/longshot-shell-linux-amd64, bin/longshot-shell-linux-arm64
```

## Usage

```sh
longshot-shell --demo --once                   # banner + sample table
longshot-shell --demo --once --compact         # compact banner, fits 80 columns
longshot-shell --json --venue poly --limit 3   # sample data as JSON
longshot-shell --no-color --no-banner          # plain output for scripts
```

| Flag | Description |
|------|-------------|
| `--demo`, `--once` | Accepted for compatibility; this edition always prints sample data once |
| `--json` | Print the sample markets as JSON |
| `--compact` | Compact two-row banner and an 80-column table |
| `--no-color` | Disable ANSI color (`NO_COLOR` is honoured too) |
| `--color` | Force color when output is not a terminal |
| `--no-banner` | Skip the banner |
| `--venue all\|poly\|kalshi` | Filter the sample rows |
| `--query "..."` | Filter sample rows by words in the title |
| `--limit N` | Show at most N rows |
| `--width N` | Override detected terminal width |
| `--version`, `--help` | Version / usage |

The banner uses a 24-bit cyan → indigo → magenta gradient when the output is a
terminal, and switches to the compact variant automatically below 76 columns.

## Preview

```text
██╗      ██████╗ ███╗   ██╗ ██████╗ ███████╗██╗  ██╗ ██████╗ ████████╗
██║     ██╔═══██╗████╗  ██║██╔════╝ ██╔════╝██║  ██║██╔═══██╗╚══██╔══╝
██║     ██║   ██║██╔██╗ ██║██║  ███╗███████╗███████║██║   ██║   ██║
██║     ██║   ██║██║╚██╗██║██║   ██║╚════██║██╔══██║██║   ██║   ██║
███████╗╚██████╔╝██║ ╚████║╚██████╔╝███████║██║  ██║╚██████╔╝   ██║
╚══════╝ ╚═════╝ ╚═╝  ╚═══╝ ╚═════╝ ╚══════╝╚═╝  ╚═╝ ╚═════╝    ╚═╝
Polymarket × Kalshi Terminal Watcher

 PREVIEW · sample data · venue: ALL · 10 rows
 VENUE  MARKET                                               YES               SPRD  VOL24H       Δ
 POLY   Will a Democrat win the 2028 US presidential electi… █████░░░░░ 53.1%  1.0¢  $5.62M  +2.1%
 KALSHI Democrat wins 2028 US presidential election?         █████░░░░░ 46.5%  1.0¢  $3.88M  +1.5%
 POLY   Bitcoin above $120,000 on December 31, 2026?         ████░░░░░░ 39.8%  1.0¢  $3.21M  -1.2%
 KALSHI Fed cuts rates at December 2026 meeting?             ██████░░░░ 58.1%  2.0¢  $2.10M  +3.1%
 POLY   Will the Fed cut rates in December 2026?             ███████░░░ 65.4%  1.0¢  $1.84M  +3.4%
 KALSHI Bitcoin above $120,000 by December 31, 2026?         ████░░░░░░ 40.4%  2.0¢  $1.46M  -3.6%
 POLY   Ethereum above $5,000 by June 30, 2027?              ███░░░░░░░ 27.4%  2.0¢   $924K  +0.4%
 KALSHI US CPI above 3.0% for December 2026?                 ███░░░░░░░ 33.7%  2.0¢   $615K  -0.3%
 POLY   Will humans land on the Moon before 2029?            ██░░░░░░░░ 17.4%  2.0¢   $412K  -0.6%
 KALSHI Lakers win the 2027 NBA Finals?                      █░░░░░░░░░  7.2%  1.0¢   $288K  +0.2%

 PREVIEW EDITION — fictional sample markets; live features are not included
```

## Trademarks

Polymarket and Kalshi are trademarks of their respective owners. This project is independent and is not affiliated with, endorsed by, or sponsored by either company. All market data shown is fictional sample data.

## License

MIT, see `LICENSE`.
