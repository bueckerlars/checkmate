<div align="center">

<img src="web/public/icon.svg" width="88" alt="">

# checkmate

**Chess with your friends, on your own server.**<br>
Play in minutes or over days, then look at the game together with Stockfish.

[![Release](https://img.shields.io/github/v/release/bueckerlars/checkmate?sort=semver)](https://github.com/bueckerlars/checkmate/releases)
[![License](https://img.shields.io/badge/license-AGPL--3.0-1f5575)](LICENSE)
![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
![Vue](https://img.shields.io/badge/Vue-3-4FC08D?logo=vuedotjs&logoColor=white)

[Quick start](#quick-start) · [Configuration](#configuration) · [Running it](#running-it) · [Architecture](#architecture) · [Development](#development)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/analysis-dark.png">
  <img src="docs/images/analysis-light.png" alt="Analysis of a finished game with evaluation bar, best move and marked mistakes" width="840">
</picture>

</div>

## Features

**Playing**

- Challenge friends with 1+0 to 30+0, your own time and increment, or **no limit at all**: everyone moves when they have time, even if the game takes weeks
- Drag pieces or tap them, or type a move such as `Nf3`. Moves you enter during your opponent's turn are played as soon as it is yours.
- **Plan with arrows** that only you can see, with the right mouse button or the pen button on a phone. Only legal moves can be drawn, also those that follow from arrows already there. In games without a limit they are still there tomorrow.
- Chat about the game. Every message remembers the position it was written at, and a click takes you back there.
- Draw offers, rematches, threefold repetition, the 50-move rule and the rest of the rules

**Stockfish**

- **Play against it** at any strength from 400 to 3190 Elo
- **Trainer mode**: a badge on the piece judges every move at once, from `!!` to `??`. An evaluation bar shows who is better, arrows show what your opponent threatens, and you can take moves back or ask for a hint in three steps: an idea, the piece, the move. Choose what you want to see. These games are not rated.
- **Analysis without waiting**: the server analyses each game while it is still running and, outside trainer mode, shows nothing until it is over
- **Import a PGN**, a whole game or a position with a FEN tag: it is analysed, and you can play on from any position, against Stockfish or with the trainer. These games are not rated.
- Evaluation bar and graph, the best move as an arrow, inaccuracies, mistakes and blunders, and an accuracy for each side
- **Game review**: leads through your best moves and worst mistakes, which are also dots on the evaluation graph. Arrows show why a move was good, such as a fork. After a mistake you can play the best move and see how the game would have gone on.
- One Elo rating for games against people and against Stockfish, with a graph over time

**Self-hosted**

- One container with SQLite and Stockfish inside, about 106 MB to download, for amd64 and arm64
- Login with password or passkey. After the first account, new people need an **invite link**, unless you open the registration.
- You decide who may invite others, how long links last, and who gets blocked
- Notifications in the browser or through [ntfy](https://ntfy.sh), set up with one click
- English and German, light and dark, for phone and desktop, installable to the home screen

<div align="center">
  <img src="docs/images/mobile-play-light.png" alt="Running games and a challenge on a phone" width="230">
  <img src="docs/images/mobile-game-light.png" alt="A game with clocks on a phone" width="230">
  <img src="docs/images/mobile-games-dark.png" alt="Rating and finished games on a phone, in dark colors" width="230">
</div>

## Quick start

Download [`compose.yaml`](compose.yaml) and start it:

```sh
docker compose up -d
```

Or without Compose:

```sh
docker run -d --name checkmate -p 8080:8080 -v checkmate:/data ghcr.io/bueckerlars/checkmate:latest
```

Open http://localhost:8080 and create your account.

> [!IMPORTANT]
> The first account becomes admin. Create it before others can reach the app. Afterwards, people need an invite link from the settings.

## Configuration

Everything works without configuration. To change something, set environment variables, or copy [`.env.example`](.env.example) to `.env` next to `compose.yaml`.

| Variable                          | Default                                        | Description                                                                                              |
| --------------------------------- | ---------------------------------------------- | -------------------------------------------------------------------------------------------------------- |
| `CHECKMATE_LISTEN_ADDR`           | `:8080`                                        | Address to listen on, as `host:port`                                                                     |
| `CHECKMATE_DATABASE_PATH`         | `checkmate.db`, in Docker `/data/checkmate.db` | SQLite database file                                                                                     |
| `CHECKMATE_STOCKFISH_PATH`        | `stockfish`, included in Docker                | Program for analysis and computer games. Without it, both are missing.                                   |
| `CHECKMATE_TRUSTED_PROXIES`       | none                                           | IP addresses or networks of your reverse proxies, such as `172.16.0.0/12`                                |
| `CHECKMATE_URL`                   | none                                           | Address of the app, such as `https://chess.example.com`, so that a tap on an ntfy message opens the game |
| `CHECKMATE_NTFY_URL`              | `https://ntfy.sh`                              | ntfy server that sends the messages                                                                      |
| `CHECKMATE_NTFY_TOKEN`            | none                                           | Access token for that server                                                                             |
| `CHECKMATE_SESSION_LIFETIME`      | `720h`                                         | How long a login stays valid                                                                             |
| `CHECKMATE_SESSION_COOKIE_SECURE` | `auto`                                         | Send the session cookie over HTTPS only: `auto`, `always` or `never`                                     |
| `CHECKMATE_LOG_LEVEL`             | `info`                                         | `debug`, `info`, `warn` or `error`. `debug` also logs every API request.                                 |
| `CHECKMATE_LOG_FORMAT`            | `text`                                         | `text` or `json`                                                                                         |

The app refuses to start with an invalid value and names each one. Registration, invites and roles are in the settings of the app.

## Running it

### Resources

The app is made for a group of friends, up to about 50 people. Expect 300 MB of memory, nearly all of it for Stockfish. The analysis uses one CPU core while there is something to analyse; `cpus` in `compose.yaml` sets the limit for the container.

### Updates

```sh
docker compose pull && docker compose up -d
```

The database is migrated at startup.

### HTTPS

Put a reverse proxy in front of the app:

- Let it set `X-Forwarded-Proto: https`, so the session cookie is marked secure. If it cannot, use `CHECKMATE_SESSION_COOKIE_SECURE=always`.
- List it in `CHECKMATE_TRUSTED_PROXIES`. Otherwise all visitors look like the same client, and a stranger could use up the login attempts for your username.
- It must pass on `/api/events` without buffering. This connection stays open and tells the browser about new moves.

Passkeys and browser notifications need a domain with HTTPS, or `localhost`. On an iPhone, notifications also need the app on the home screen.

### Notifications through ntfy

“Turn on ntfy” in the settings creates a topic with a random name for you. Subscribe to it in the ntfy app with the QR code. The messages contain the username of your opponent and what happened, and they pass through ntfy.sh unless you name a server of your own.

### Backups

Stop the app and copy `checkmate.db`:

```sh
docker compose stop
docker compose cp checkmate:/data/checkmate.db ./checkmate-backup.db
docker compose start
```

The file contains password hashes and the key that signs sessions, so keep it private.

### Good to know

- Below 1320 Elo, Stockfish has no official setting. The app makes it weaker by mixing in random moves, so the number is an estimate and these games are never rated.
- A move entered in advance is played by your browser. It is lost if you close the page.

## Architecture

Hexagonal: dependencies only point inwards, and the core knows neither HTTP nor SQL.

```mermaid
flowchart LR
  browser([Browser]) --> httpapi
  subgraph adapters [internal/adapter]
    httpapi[httpapi<br/>driving]
    sqlite[sqlite<br/>driven]
    stockfish[stockfish<br/>driven]
    auth[bcrypt, webauthn<br/>driven]
    notes[webpush, ntfy<br/>driven]
  end
  subgraph core [Core]
    app[internal/app<br/>use cases and ports] --> domain[internal/domain<br/>rules of chess, clocks, rating]
  end
  httpapi --> app
  sqlite -. implements .-> app
  stockfish -. implements .-> app
  auth -. implements .-> app
  notes -. implements .-> app
```

- `internal/domain/`: games, clocks, ratings, invites and error codes. The rules of chess come from [corentings/chess](https://github.com/corentings/chess).
- `internal/app/`: one method per use case, including access checks. `ports.go` lists everything the core needs from outside.
- `internal/adapter/`: one package per technology. They never import each other.
- `cmd/checkmate/`: reads the configuration and connects the core with its adapters
- `web/src/`: the frontend in layers, `features/` → `components/` → `lib/` → `locales/`

The server is the only one that decides whether a move is legal and whose time is up. It tells open pages that something changed, and they load it again, so a lost connection does no harm.

`make lint` enforces the layers, see [`.golangci.yml`](.golangci.yml) and [`web/eslint.config.js`](web/eslint.config.js). For a schema change, add `0000N_name.sql` to `internal/adapter/sqlite/migrations/`; never edit a released file.

## Development

You need Go 1.27, Node 26, pnpm and [Stockfish](https://stockfishchess.org/download/) in your `PATH` or in `CHECKMATE_STOCKFISH_PATH`.

| Command       |                                                                            |
| ------------- | -------------------------------------------------------------------------- |
| `make dev`    | API on :8080 and the frontend with hot reload on :5173                     |
| `make lint`   | Code style, types and architecture rules                                   |
| `make format` | Format everything                                                          |
| `make test`   | Backend tests against a real SQLite database and Stockfish                 |
| `make e2e`    | Browser tests on desktop and mobile, each with its own server and database |
| `make build`  | Single binary with the frontend embedded                                   |

Run `pnpm exec playwright install chromium` in `web/` once before the first `make e2e`.

### Release

```sh
git tag v1.2.3 && git push origin v1.2.3
```

This runs all checks, publishes the image for amd64 and arm64 to the GitHub registry and creates a GitHub release with generated notes. A tag like `v1.2.3-rc.1` becomes a pre-release and leaves `latest` alone.

## License

[AGPL-3.0](LICENSE). You may use, change and share the app. If you let others use a changed version, also over a network, you must offer them its source code under the same license.

The image contains [Stockfish](https://github.com/official-stockfish/Stockfish) as a separate program under the GPL-3.0, with its license and the link to its source in `/usr/share/doc/stockfish/`. The board is [Chessground](https://github.com/lichess-org/chessground) by Lichess, also under the GPL-3.0.

The pieces in `web/src/assets/pieces/` come from the collection of Lichess:

| Pieces               | Author                                                            | License                                                  |
| -------------------- | ----------------------------------------------------------------- | -------------------------------------------------------- |
| Merida               | Armando Hernandez Marroquin                                       | GPL-2.0 or later                                         |
| Classic (`cburnett`) | [Colin M.L. Burnett](https://en.wikipedia.org/wiki/User:Cburnett) | GPL-2.0 or later                                         |
| Chessnut             | [Alexis Luengas](https://github.com/LexLuengas/chessnut-pieces)   | [Apache-2.0](web/src/assets/pieces/chessnut/LICENSE.txt) |
| MPChess              | [Maxime Chupin](https://github.com/chupinmaxime)                  | GPL-3.0 or later                                         |
| Celtic               | [Maurizio Monge](https://github.com/maurimo/chess-art)            | [MIT](web/src/assets/pieces/celtic/LICENSE)              |

The move sounds in `web/src/assets/` are cut from the recording [chess pieces.wav](https://freesound.org/people/simone_ds/sounds/366065/) by simone_ds on Freesound, released under [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/).
