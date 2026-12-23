# Barehand

Local coding practice with no autocomplete and no AI. Pick an exercise, write the solution yourself, and run it against tests while the clock counts. Each level unlocks when you pass the one before, and an exercise can come in several languages.

![An exercise in Barehand: the statement on the left, the editor on the right and the test results below](docs/exercise.png)

Everything runs on your computer: no account, no cloud, no telemetry.

## Run it

You need Go 1.26 and Node 22 to build. It is developed and tested on Linux.

    make build
    ./bin/barehand      # http://127.0.0.1:8787

Run it from the repo root, or pass `-exercises`.

Your code runs with the tools installed on your computer, so you only need the languages you want to practice:

| Language | Needs |
|---|---|
| Go | Go 1.26, already needed to build |
| PHP | PHP 8.3 |

| Flag | Default |
|---|---|
| `-addr` | `127.0.0.1:8787` |
| `-exercises` | `./exercises` |
| `-db` | `$XDG_DATA_HOME/barehand/barehand.db`, or `~/.local/share/barehand/barehand.db` |

Code is saved as you type. **Reset** starts a new attempt and does not keep the old code.

## Safety

**Barehand runs the code in the editor as your user, without a sandbox.** That code can read and delete your files, like any program you start yourself, so don't paste in code you don't trust. The same goes for exercises from other people.

It refuses to listen on an address that other devices can reach, and other websites cannot make it run or change code.

## Exercises

| Exercise | Languages | Levels | Trains |
|---|---|---|---|
| Subscription renewals | Go, PHP | 2 | Dates and their edge cases |
| Iterators | Go | 4 | Interfaces and composition |
| Transaction search | Go | 3 | Filters, cursor pages, sliding window |
| Cursor pagination | Go | 4 | Fixing bugs in existing code |
| Rate limiter | Go | 3 | Token bucket, time, concurrency |
| Webhook receiver | Go | 3 | Signatures, replay protection, duplicates |
| Outbox worker | Go | 4 | Retries, backoff, shutdown |

The reference solutions are in `exercises/<name>/<language>/`, so don't open them before you try.

To write your own, or to add a language, see [docs/exercises.md](docs/exercises.md).

## Development

`make test` runs the tests and needs the tools of every language above. For UI work, run `make dev`, and in `web/` run `npm ci` once and then `npm run dev`: Vite serves on port 5173 and sends `/api` to the Go server.

## License

[MIT](LICENSE)
