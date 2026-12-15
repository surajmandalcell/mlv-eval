# mlv-eval

[![ci](https://github.com/surajmandalcell/mlv-eval/actions/workflows/ci.yml/badge.svg)](https://github.com/surajmandalcell/mlv-eval/actions/workflows/ci.yml)
[![release](https://img.shields.io/github/v/release/surajmandalcell/mlv-eval?color=bc4c00)](https://github.com/surajmandalcell/mlv-eval/releases)
[![go reference](https://pkg.go.dev/badge/github.com/surajmandalcell/mlv-eval.svg)](https://pkg.go.dev/github.com/surajmandalcell/mlv-eval)
[![go report](https://goreportcard.com/badge/github.com/surajmandalcell/mlv-eval)](https://goreportcard.com/report/github.com/surajmandalcell/mlv-eval)
[![license](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

**mlv-eval tests the quality of an AI system and gives a pass or fail result
that a CI pipeline can act on.**

An evaluation ("eval") measures how often an AI system gives the right answer.
mlv-eval runs this measurement as a test step in CI (continuous integration,
the automated checks that run on every code change). You give it a golden
dataset: a list of test cases, where each case has an input and the answer
that you know is correct. mlv-eval sends each input to your system, compares
each answer with the correct one, and calculates scores. If a score is below
the minimum that you set, the run fails, so the change cannot pass CI.

mlv-eval does not need to know how your system works inside. Your system only
has to accept a request over HTTP, or as a shell command that reads from
standard input (stdin). You do not need to add a library (SDK) to your system.
mlv-eval is one Go binary.

Each call to your system carries the id of the test case. An HTTP request gets
it in the `X-Mlv-Case` header, and a command gets it in the `MLV_CASE`
environment variable. Your system can write this id in its own logs, so you can
find the log lines that belong to a failed case in the report.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/how-it-works-dark.svg">
  <img alt="mlv-eval reads the test cases from cases.jsonl, sends each input to your system over HTTP or on stdin, scores the answers, and writes a report and an exit code" src="assets/how-it-works-light.svg">
</picture>

## See a regression in 30 seconds

From the repository root, use Go 1.24 or newer. Once the Go dependencies
are cached, the demo runs offline.

```sh
go run ./cmd/mlv-eval diff demo/baseline.json demo/candidate.json
```

The synthetic support assistant passes a median of 75% of checks, up from
50%. But it handles duplicate charges correctly only once in three attempts.
The baseline got all three right. The two JSON files contain every observation
so you can verify the result without an API key. These are illustrative
fixtures, not measurements of a live model.

## Install

For trials and comparisons, build the current checkout with
`go install ./cmd/mlv-eval`. The v0.1.0 release predates these commands.

For the latest tagged release, run

```sh
go install github.com/surajmandalcell/mlv-eval/cmd/mlv-eval@latest
```

You can also download a ready-made binary from the
[releases](https://github.com/surajmandalcell/mlv-eval/releases) page.

## Quickstart

```sh
mlv-eval init image2meta   # writes a runnable project, images and all
mlv-eval run               # scores it and sets the exit code
```

The first command creates a complete example project in the current folder,
including its test images. The second command runs the tests and reports the
scores.

This example passes without a model and without a network connection, because
the project points at a mock: a small fake system, built into mlv-eval, that
returns fixed answers. When you want to test your own service, change the
`target` in the config file to point at it.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/demo-dark.svg">
  <img alt="terminal session: mlv-eval init image2meta writes an example project, then mlv-eval run scores it and prints GATE PASS" src="assets/demo-light.svg">
</picture>

## Configure

A project needs two files: a config file and a dataset.

The config file (YAML) says which system to test and how to score it:

```yaml
target: ${MLV_TARGET}          # or:  target: {command: ./my-agent}

suites:
  - name: search
    dataset: cases.jsonl
    scorers: [hit@5, mrr]
    gate: { hit@5: 0.85, mrr: 0.65 }
```

- `target` is the system under test: an HTTP endpoint, or a command that
  mlv-eval runs once for each case.
- A suite is a named group of tests. It has one dataset and a list of
  scorers. A scorer is a rule that compares the answer with the correct answer
  and gives a score from 0 to 1. The available scorers are listed in
  [Scorers](#scorers).
- `gate` sets the minimum average score for each scorer. In this example,
  the suite fails when the average `hit@5` score is below 0.85 or the average
  `mrr` score is below 0.65.

The dataset is a JSONL file (JSON Lines): a text file with one JSON object on
each line. Each line is one test case:

```jsonl
{"input": {"q": "oat milk"}, "expected": {"ids": ["p_101", "p_102"]}}
{"input": {"image": "imgs/shelf_01.png"}, "expected": {"items": [{"label": "cereal box", "bbox": [24, 40, 104, 190]}]}}
```

`input` is what mlv-eval sends to your system. `expected` is the correct
answer.

Rules for `expected`:

- Every case must have a non-empty `expected`. The only exception is a suite
  that uses only scorers that do not need a correct answer: `schema`, or your
  own executable scorer.
- If a case has no `expected` and the suite needs one, mlv-eval stops with a
  load error. It does not silently score the case as a pass.
- The scorers treat an empty value as a real value. An empty `expected`
  matches only an empty output. An empty list, such as `"items": []`, means
  "the correct answer is no items", and the output must also have no items.

`${MLV_TARGET}` is a variable. mlv-eval reads its value from the `.env` file.
Git ignores `.env`, so endpoint addresses and API keys do not get committed to
the repository. The committed file `.env.example` shows which variables to
set.

## Presets

A preset is a set of defaults for one common type of task: the shape of the
input and the correct answer, and the scorers that suit that task. You do not
have to use a preset.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/presets-dark.svg">
  <img alt="the three presets side by side: image2meta takes an image and returns labelled items with bounding boxes, query2rank takes a search query and returns ids in ranked order, text2json takes free text and returns structured fields, and each preset has its own default scorers" src="assets/presets-light.svg">
</picture>

| Preset | What the system does | Default scorers |
| --- | --- | --- |
| `image2meta` | takes an image, returns labelled items with bounding boxes | `schema`, `fields`, `iou` |
| `query2rank` | takes a search query, returns ids in ranked order | `hit@5`, `mrr` |
| `text2json` | takes free text, returns structured fields | `schema`, `fields`, `fuzzy` |

## Scorers

Each scorer gives each case a score from 0 to 1. The gate compares the
average score across all cases in the suite with the minimum you set.

| Scorer | What it measures |
| --- | --- |
| `exact` | 1 only if every expected key is in the output with exactly the same value. Extra keys in the output are ignored. |
| `fuzzy` | How similar the strings are, for answers where the wording can change but the meaning does not. |
| `fields` | The share of expected values (the leaf values in the JSON) that the output got right. If the output adds items to a list beyond the expected items, every value inside those extra items counts as a miss. |
| `schema` | 1 if the output is valid against a JSON Schema (a file that describes the required structure and types), else 0. |
| `hit@k` | 1 if any correct id is in the first k results, else 0. For example, `hit@5` checks the top 5. |
| `mrr` | Mean reciprocal rank: 1 divided by the position of the first correct result. A correct first result scores 1, a correct second result scores 0.5, a correct third result scores 0.33. |
| `iou` | Intersection over union: how much the predicted boxes overlap the expected boxes. Boxes are matched greedily (best overlap first), and extra predicted boxes (false positives) lower the score. |

`hit@k` and `mrr` read one list from `expected` and the list with the same key
from the output. They choose the key in this order:

1. the suite's `rank_key`, if it is set;
2. else `ids`;
3. else the first key, in alphabetical order, whose value is a list.

## Bring your own scorer

You can use any executable program as a scorer. mlv-eval writes one case to
the program's stdin, and the program prints its result (a verdict) to stdout.
That is the complete plugin interface.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/scorer-contract-dark.svg">
  <img alt="mlv-eval writes one case as JSON to the scorer's stdin, the scorer prints one JSON result with score, pass and reason to stdout, and mlv-eval adds that result to the report" src="assets/scorer-contract-light.svg">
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

- mlv-eval treats a scorer entry as a program if it contains `/` or starts
  with `.`. The path is relative to the folder of the config file. The file
  must be executable.
- stdin receives `{"input": ..., "expected": ..., "output": ...}` for one case.
- stdout must contain a number from 0 to 1, or `{"score": x, "reason": "..."}`.
  mlv-eval ignores any `pass` field, because the gate decides what passes.
- Each run of the scorer has a limit of 30 seconds. On a timeout, mlv-eval
  stops the scorer and, on Linux and macOS, every process that it started.
  On Windows, only the scorer process itself is stopped. A timeout, a non-zero
  exit code, or output that mlv-eval cannot read gives a score of 0, and the
  problem is shown as the reason.

## In CI

The exit code of `run` tells the CI pipeline the result:

| Exit code | Meaning |
| --- | --- |
| `0` | every gate passed |
| `1` | at least one average score is below its gate |
| `2` | a config error or a runtime error |

If the target cannot answer a case (for example, the connection is refused,
the command exits with a non-zero code, or the call times out), mlv-eval
treats it as a runtime error. The run exits with `2`, even if the scores pass
their gates. This is because a missing answer is a fault in the setup, not a
low score. A CI pipeline needs only this exit code.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/gate-dark.svg">
  <img alt="each suite's average scores are compared with the minimum scores in the config: if every score is at or above its gate the run exits 0, if any score is below its gate the run exits 1, and a config or runtime error exits 2" src="assets/gate-light.svg">
</picture>

```yaml
- run: mlv-eval run
```

Add `-json` to get the report as JSON, for example to post it as a comment on
a pull request or to keep it as a record.

## Keeping private data out

The tool is public, but your data can stay private.

- `.env` holds targets and keys. Git ignores it. `.env.example` is committed.
- Git ignores `data/private/`. Put your datasets there.
- `make hooks` installs a pre-commit hook (a check that runs before each
  commit). The hook runs gitleaks, a scanner for secrets such as API keys. It
  also blocks every term that is listed in `.private-terms`. That file itself
  is never committed.

## Commands

```
mlv-eval init [preset]   write a runnable example project here
mlv-eval run [flags]     score every suite and set the exit code
mlv-eval mock <preset>   stand in target used by the bundled examples
mlv-eval version
```

Flags for `run`:

| Flag | What it does |
| --- | --- |
| `-c` | path of the config file |
| `-suite` | run only the suite with this name |
| `-json` | write the report as JSON |
| `-concurrency` | how many cases to send at the same time |
| `-timeout` | time limit for each case, for HTTP and command targets |
| `-retries` | how many times to repeat a call to the target that fails with an error (0 or more) |

If a command target starts with `mlv-eval`, mlv-eval runs the same binary that
you started. Because of this, the example projects work with a downloaded
binary that is not on your `PATH`.

## Compared to

| | mlv-eval | promptfoo | deepeval |
| --- | --- | --- | --- |
| Install | one binary | node | python |
| Your system | any http endpoint or command | js/python providers | python |
| Custom scorer | any executable | js/python | python class |
| Per-case tracing | case id on every call, no trace view yet | no | yes, hosted |
| LLM-as-judge | no | yes | yes |
| Prompt management | no | yes | no |

LLM-as-judge means that a second language model grades the answers.

Use promptfoo or deepeval if you want a judge model and prompt management,
and your system is written in the language that the tool supports. Use
mlv-eval if your system is written in a different language, or if you only
need a pass or fail gate in CI.

## Compare versions

Run each target against the same inputs, expected outputs and scorer settings.
For example, from a configured project, run this once per version, changing
the target, version label and output filename together.

```sh
mlv-eval run -trials 3 -name baseline -dataset tickets-v1 -split regression > baseline.json
# Switch the configured target before the next command.
mlv-eval run -trials 3 -name candidate -dataset tickets-v1 -split regression > candidate.json
mlv-eval diff baseline.json candidate.json
```

Each trial calls the target again. Reset state between calls and disable
caching for independent observations. Retries are disabled in trial mode.
A gate miss in any trial exits 1 and preserves the series. A target error
invalidates the series and exits 2. The existing single-run JSON is unchanged.

Each native check is one case and scorer pair. Full credit (1) passes.
Fractional scores still contribute to the scorer mean. The report shows
the median and range across trials. Pass@k is the fraction of checks passing
at least once in k trials. Pass^k is the fraction passing every time.
These are observed frequencies. Three trials give limited evidence about
future reliability. A change in pass count is descriptive, not a significance test.

External graders can emit the [same format](demo/baseline.json). Use a stable
check name, a unique ID per trial, optional numeric `metrics` and optional
string array `notes`. Leave unknown checks out of both reports. Keep sensitive
data out of names and notes. Use `-mode replay` for a single deterministic run,
`fixture` for examples or `independent` for fresh trials. Choose `tuning`,
`regression`, `validation` or `demo` as the split. The caller owns provenance.
Diff requires matching datasets, splits, modes, counts, checks and metric keys.
It exits 0 for a valid comparison even when a check regresses.

## Status

The next planned feature is tracing (`mlv-eval ui`, which will
show the steps of each case as a timeline from OTLP data, the OpenTelemetry
trace format). See the
[milestones](https://github.com/surajmandalcell/mlv-eval/milestones).

## License

MIT
