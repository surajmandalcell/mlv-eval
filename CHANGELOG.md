# Changelog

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
