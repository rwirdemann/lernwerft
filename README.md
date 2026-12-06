# Lernwerft

Flashcards as Markdown files, viewed and learned in the terminal, with simple
spaced repetition per topic.

- Every card is a `.md` file. Its title is the first H1 heading (the
  question); the answer goes under `## Answer` or `## Antwort`.
- Subdirectories of `cards/` are topics. The card list is grouped by topic.
- LaTeX in `$…$` and `$$…$$` is converted to Unicode for the preview
  (e.g. `\partial` → `∂`, `\rightarrow` → `→`).
- Changes in the cards directory are picked up automatically, including cards
  edited outside of Lernwerft.

## Installation

Requires Go (see `go.mod`).

```sh
make            # vet, test, build -> ./lernwerft
make install    # go install
```

## Usage

```sh
./lernwerft                 # cards from ./cards
./lernwerft -cards ~/cards  # different cards directory
```

The color scheme (light/dark) is detected automatically and can be overridden
with `GLAMOUR_STYLE`, e.g. `GLAMOUR_STYLE=dark`. Cards are edited with
`$VISUAL`, falling back to `$EDITOR`, then `nvim`.

## Keys

Lernwerft has two modes; `Tab` switches between them.

### Edit mode

Card list on the left, Markdown preview on the right.

| Key                    | Action                                  |
| ---------------------- | --------------------------------------- |
| `↑`/`↓`, `k`/`j`       | Select card                             |
| `e`                    | Open card in editor                     |
| `a`                    | New card in the current topic           |
| `d` `d`                | Delete card (second `d` confirms)       |
| `Tab`                  | Learn the topic of the selected card    |
| `PgUp`/`PgDn`, `←`/`→` | Scroll preview                          |
| `q`                    | Quit                                    |

### Learn mode

Shows a random due card of the topic with the answer hidden.

| Key          | Action                                          |
| ------------ | ----------------------------------------------- |
| `Space`      | Show/hide answer                                |
| `1`–`4`      | Next review in 10 min / 1 / 4 / 8 days          |
| `e`, `d` `d` | Edit or delete card                             |
| `Tab`        | Back to the list                                |

New cards are due immediately. Once all cards are learned, Lernwerft waits
until the next one becomes due.

## Card format

```markdown
# What is the chain rule?

## Answer

$$
\partial C / \partial A = \partial C / \partial B \cdot \partial B / \partial A
$$

### Example

H3 and deeper headings still belong to the answer.
```

The answer extends to the next H1/H2 heading or the end of the file. New cards
get a timestamp as file name, e.g. `cards/neural-networks/20261204-155218.md`.

## Learning progress

A topic's progress is stored in `<topic>/<topic>.json`, e.g.
`cards/neural-networks/neural-networks.json`, holding the last chosen interval
and the time of the last review for each card. These files are excluded from
version control via `.gitignore`.

## Development

```sh
make test   # go test ./...
make vet    # go vet ./...
```

| File       | Contents                                   |
| ---------- | ------------------------------------------ |
| `main.go`  | TUI (Bubble Tea), card list, key handling  |
| `learn.go` | Hiding the answer in learn mode            |
| `srs.go`   | Intervals, due dates, progress files       |
| `latex.go` | LaTeX → Unicode for the preview            |
