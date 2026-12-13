# mlv-eval

[![ci](https://github.com/surajmandalcell/mlv-eval/actions/workflows/ci.yml/badge.svg)](https://github.com/surajmandalcell/mlv-eval/actions/workflows/ci.yml)
[![release](https://img.shields.io/github/v/release/surajmandalcell/mlv-eval?color=bc4c00)](https://github.com/surajmandalcell/mlv-eval/releases)
[![go reference](https://pkg.go.dev/badge/github.com/surajmandalcell/mlv-eval.svg)](https://pkg.go.dev/github.com/surajmandalcell/mlv-eval)
[![go report](https://goreportcard.com/badge/github.com/surajmandalcell/mlv-eval)](https://goreportcard.com/report/github.com/surajmandalcell/mlv-eval)
[![license](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

**CI-gated eval harness for any AI system.** Golden datasets in, pass or fail
out. Every call carries its case id (the `X-Mlv-Case` header, or `MLV_CASE`
for commands), so your own logs line up with the report. One Go binary, no SDK.

Your system is a black box behind an HTTP endpoint or a shell command. Write
your cases as JSONL, set a gate, and let CI hold the line.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/how-it-works-dark.svg">
  <img alt="cases.jsonl feeds mlv-eval run, which calls your system over http or stdin and turns the answers into a report and an exit code" src="assets/how-it-works-light.svg">
</picture>

## Install

```sh
go install github.com/surajmandalcell/mlv-eval/cmd/mlv-eval@latest
```

Or download a binary from [releases](https://github.com/surajmandalcell/mlv-eval/releases).

## Quickstart

```sh
mlv-eval init image2meta   # writes a runnable project, images and all
mlv-eval run               # scores it and sets the exit code
```

That runs green with no model and no network: the scaffold points at a bundled
mock. Swap the target for your own service when you are ready.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/demo-dark.svg">
  <img alt="terminal: mlv-eval init image2meta writes a project, then mlv-eval run scores it and prints GATE PASS" src="assets/demo-light.svg">
</picture>

## Configure

Everything is two files. A config:

```yaml
target: ${MLV_TARGET}          # or:  target: {command: ./my-agent}

suites:
  - name: search
    dataset: cases.jsonl
    scorers: [hit@5, mrr]
    gate: { hit@5: 0.85, mrr: 0.65 }
```

And a dataset, one case per line:

```jsonl
{"input": {"q": "oat milk"}, "expected": {"ids": ["p_101", "p_102"]}}
{"input": {"image": "imgs/shelf_01.png"}, "expected": {"items": [{"label": "cereal box", "bbox": [24, 40, 104, 190]}]}}
```

Every case needs a non-empty `expected`, unless the suite only runs scorers
that need none (`schema`, or your own executable scorer). A case with no
`expected` fails the load instead of scoring as a pass. In the scorers, an
empty `expected` only matches an empty output, and an empty list such as
`"items": []` is a value that must match.

`${MLV_TARGET}` is read from `.env`, which is gitignored. Endpoints and keys
stay out of the repo; `.env.example` shows what to set.

## Presets

A preset is bundled defaults: the case shape a task expects and the scorers that
suit it. Nothing is required to use one.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/presets-dark.svg">
  <img alt="the three presets side by side: image2meta turns an image into labelled items with boxes, query2rank turns a query into ranked ids, text2json turns loose text into structured fields, each with its own default scorers" src="assets/presets-light.svg">
</picture>

| Preset | Case shape | Default scorers |
| --- | --- | --- |
| `image2meta` | image in, labelled items with boxes out | `schema`, `fields`, `iou` |
| `query2rank` | query in, ranked ids out | `hit@5`, `mrr` |
| `text2json` | loose text in, structured fields out | `schema`, `fields`, `fuzzy` |

## Scorers

| Scorer | Scores |
| --- | --- |
| `exact` | every expected key deep-equals the output |
| `fuzzy` | string similarity, for wording that drifts |
| `fields` | share of expected leaf values the output got right; list items it adds count as misses |
| `schema` | output validates against a JSON Schema |
| `hit@k` | any expected id lands in the top k |
| `mrr` | reciprocal rank of the first correct result |
| `iou` | detection boxes, greedily matched, false positives counted |

`hit@k` and `mrr` read one list from `expected` and the same key from the
output. They use the suite's `rank_key` when set, else `ids`, else the first
list-valued key in alphabetical order.

## Bring your own scorer

Any executable is a scorer. It reads one case on stdin and prints a verdict on
stdout. That is the whole plugin API.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/scorer-contract-dark.svg">
  <img alt="mlv-eval writes one case as JSON on the scorer's stdin, the scorer prints one verdict JSON object with score, pass and reason on stdout, and that verdict goes back into the report" src="assets/scorer-contract-light.svg">
</picture>

```python
#!/usr/bin/env python3
import json, sys
case = json.load(sys.stdin)
ok = case["output"]["total"] == case["expected"]["total"]
print(json.dumps({"score": 1.0 if ok else 0.0, "pass": ok,
                  "reason": "" if ok else "total mismatch"}))
```

```yaml
scorers: [schema, ./scorers/total.py]
```

- A scorer entry that contains `/` or starts with `.` is a program, resolved
  relative to the config file. Make it executable.
- Stdin gets `{"input": ..., "expected": ..., "output": ...}` for one case.
- Stdout is a number in `[0,1]`, or `{"score": x, "reason": "..."}`. Any
  `pass` field is ignored: the gate decides what passes.
- Each run has a 30 second limit. On timeout the scorer and everything it
  started are killed. A timeout, a non-zero exit or an unreadable answer
  scores 0, with the problem as the reason.

## In CI

`run` exits `0` on a pass, `1` when a gate breaks, `2` on a config or runtime
error. A case the target could not answer (connection refused, a non-zero
exit, a timeout) is a runtime error, so it exits `2` whatever the gates say.
That is all a pipeline needs.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/gate-dark.svg">
  <img alt="each suite's scores are compared against the configured thresholds: every score at or above its gate exits 0, any score below its gate exits 1, and a config or runtime error exits 2" src="assets/gate-light.svg">
</picture>

```yaml
- run: mlv-eval run
```

Add `-json` to get the report as JSON for a PR comment or an archive.

## Keeping private data out

The harness is public. Your data does not have to be.

- `.env` holds targets and keys, and is gitignored. `.env.example` is committed.
- `data/private/` is gitignored. Point datasets there.
- `make hooks` installs a pre-commit hook that runs gitleaks and blocks any
  term listed in `.private-terms`, a file that is itself never committed.

## Commands

```
mlv-eval init [preset]   write a runnable example project here
mlv-eval run [flags]     score every suite and set the exit code
mlv-eval mock <preset>   stand in target used by the bundled examples
mlv-eval version
```

`run` flags: `-c` config path, `-suite` one suite, `-json` json report,
`-concurrency`, `-timeout` (per case, for HTTP and command targets alike),
`-retries` (0 or more).

A command target that starts with `mlv-eval` runs the binary you invoked, so
the scaffolds work from a downloaded binary that is not on your PATH.

## Compared to

| | mlv-eval | promptfoo | deepeval |
| --- | --- | --- | --- |
| Install | one binary | node | python |
| Your system | any http endpoint or command | js/python providers | python |
| Custom scorer | any executable | js/python | python class |
| Per-case tracing | case id on every call, no trace view yet | no | yes, hosted |
| LLM-as-judge | no | yes | yes |
| Prompt management | no | yes | no |

Reach for promptfoo or deepeval when you want a judge model and prompt
management inside one language. Reach for this when your system is not in that
language, or when you only want a gate in CI.

## Status

v0.1. Tracing (`mlv-eval ui`, per-case OTLP waterfall) and `mlv-eval diff` are
next. See the [milestones](https://github.com/surajmandalcell/mlv-eval/milestones).

## License

MIT
