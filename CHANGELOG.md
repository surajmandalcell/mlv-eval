# Changelog

## Unreleased

Added

- `run -trials` records repeated observations. `diff` compares matched
  checks, median scores, ranges, pass@k and pass^k across two versions.

- Executable scorers. A scorer entry that contains `/` or starts with `.`
  runs that program with `{input, expected, output}` on stdin and reads a
  number in `[0,1]` or `{"score": x}` from stdout. 30 second limit.
- `rank_key` on a suite picks the list `hit@k` and `mrr` read.

Fixed

- A case the target could not answer now exits 2, whatever the gates say.
  Before, it scored 0 and could still pass a loose or ungated suite.
- A case with no `expected` is rejected at load, unless the suite only runs
  scorers that need none, such as `schema`.
- `exact`, `fuzzy` and `fields` no longer score 1.0 when `expected` is empty
  and the output is not. An empty list in `expected` must match.
- `iou` scores 0 with a reason when `expected` has no `items` list or an
  item has no `bbox`, instead of 1.0.
- `fields` counts list items the output adds as misses, so it measures
  precision as well as recall.
- The `image2meta` scaffold gates on `iou`, not on position-based `fields`.
- Without `ids`, `hit@k` and `mrr` pick the first list key in sorted order,
  not in random map order.
- A timed out command target or scorer has its whole process group killed,
  and Wait is bounded, so a child holding stdout cannot hang the run.
- HTTP calls follow `-timeout`, with no hidden 2 minute cap.
- An HTTP 200 or command answer of `null` is an error.
- HTTP errors no longer show the URL's userinfo or query string.
- The scaffolds' `mlv-eval mock` command works when the binary is not on
  PATH.
- `fuzzy` compares characters, not bytes.
- `-retries` below 0 and gates outside `[0,1]` are rejected.
- An apostrophe in a config value no longer hides a comment from the
  `${VAR}` expander.
- `init <preset> -force` works with flags after the preset.

## v0.1.0

First release.

- `run` scores every suite and sets the exit code: 0 pass, 1 gate broken,
  2 config or runtime error.
- Targets: any HTTP endpoint or any shell command. No SDK.
- Datasets: JSONL, one case per line, with content hashed case ids.
- Scorers: `exact`, `fuzzy`, `fields`, `schema`, `hit@k`, `mrr`, `iou`.
- Presets: `image2meta`, `query2rank`, `text2json`, each with a runnable
  scaffold and an offline mock, so `init` then `run` passes with no model.
- Image inputs, base64 for HTTP targets and a path for command targets.
- `-json` report for CI.
- Secret hygiene: `.env` for targets and keys, gitleaks in CI, and a
  pre-commit hook that blocks terms from an uncommitted word list.

Next: `mlv-eval ui` with per-case OTLP traces, and `mlv-eval diff` against a
baseline run.
