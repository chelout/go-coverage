# Migrate CLI from go-arg to cobra + viper

## Problem

`cmd/go-test-coverage/main_config.go` contains CLI argument parsing (`go-arg`), config file loading, and manual override logic (`overrideConfig`, `setValue[T]`). This code mixes CLI framework concerns with config domain logic, lives in `cmd/` instead of `internal/`, and produces boilerplate that grows linearly with each new flag.

Additionally, the tool lacks shell completions and environment variable support — features that cobra + viper provide out of the box.

## Scope

Replace `go-arg` with `cobra` + `viper`. Simplify output config (`formats[]` → single `format`). No behavioral changes to coverage checking logic.

### In scope

- Replace `go-arg` with cobra for CLI flag parsing, help, version, shell completions
- Replace manual YAML loading + override logic with viper (config file → env → flag merge)
- Simplify output config: `--output-formats` (plural, comma-separated) → `--output-format` (singular); collapse `--markdown-file-name` / `--json-file-name` into `--output-file-name`
- Update GitHub Action `action.yml` to match new flag names
- Update `.testcoverage.example.yml`
- Remove `go-arg` dependency

### Out of scope

- Changes to coverage analysis, report generation, or check logic (beyond adapting to simplified `OutputConfig`)
- Backwards compatibility with old YAML config format (clean break)
- Environment variable integration in GitHub Action (see Future Work)

## Architecture

### Current flow

```
main.go → readConfig()
             → arg.MustParse()          # CLI parsing (calls os.Exit on error)
             → config.FromFile()        # YAML loading
             → args.overrideConfig()    # manual merge: 13 setValue() calls
             → cfg.Validate()
         → check.Check()
```

### New flow

```
main.go → rootCmd.Execute()
             → PersistentPreRunE:
                  viper.ReadInConfig()   # YAML loading (if --config set)
             → RunE:
                  viper.Unmarshal(&cfg)  # auto-merge: config file → env → flags
                  cfg.Debug = viper.GetBool("debug")       # CLI-only fields
                  cfg.SourceDir = viper.GetString("source-dir")
                  cfg.Validate()
                  check.Check()
```

Viper handles the merge automatically. Priority: `explicit Set > CLI flag > env var > config file > default`. No `overrideConfig()`, no `setValue[T]()`.

### Dependency changes

```diff
- github.com/alexflint/go-arg v1.6.0
+ github.com/spf13/cobra v1.9.1
+ github.com/spf13/viper v1.20.1
```

## Flag mapping

All flags are simple String/Int/Bool — no StringSlice, no special parsing.

```
CLI flag                             viper key                        Config field
──────────────────────────────────────────────────────────────────────────────────────
-c, --config                         (not bound — controls viper)     —
-p, --profile                        profile                          Profile
-d, --debug                          debug                            Debug (yaml:"-")
-s, --source-dir                     source-dir                       SourceDir (yaml:"-")
-o, --github-action-output           github-action-output             GithubActionOutput
-f, --threshold-file                 threshold.file                   Threshold.File
-k, --threshold-package              threshold.package                Threshold.Package
-t, --threshold-total                threshold.total                  Threshold.Total
    --breakdown-file-name            breakdown-file-name              BreakdownFileName
    --diff-base-breakdown-file-name  diff.base-breakdown-file-name    Diff.BaseBreakdownFileName
    --output-format                  output.format                    Output.Format
    --output-file-name               output.file-name                 Output.FileName
```

### Key binding details

- **`--config`** is NOT bound to viper — it's a meta-parameter that tells viper which file to read. Stored in a plain `configPath` variable, used in `PersistentPreRunE`.
- **Nested keys** use explicit `viper.BindPFlag("threshold.file", flags.Lookup("threshold-file"))` because viper dot-notation doesn't match hyphenated flag names automatically.
- **`debug` and `source-dir`** are `yaml:"-"` (CLI-only, never in config file). After `viper.Unmarshal()` they are skipped, so we set them manually via `viper.GetBool` / `viper.GetString`.
- **Viper respects `Changed()`** — if a flag wasn't explicitly passed by the user, viper uses the config file value (not the flag default). No pointer types needed.
- **`yaml` struct tags** are reused via `viper.Unmarshal(&cfg, func(dc *mapstructure.DecoderConfig) { dc.TagName = "yaml" })` — no need to add `mapstructure` tags.

## Output config simplification

### Before

```go
type OutputConfig struct {
    Formats          []Format `yaml:"formats"`
    MarkdownFileName string   `yaml:"markdown-file-name"`
    JSONFileName     string   `yaml:"json-file-name"`
    // show-* fields...
}
```

```yaml
output:
  formats: [text, markdown]
  markdown-file-name: 'report.md'
  json-file-name: ''
```

### After

```go
type OutputConfig struct {
    Format   Format `yaml:"format"`
    FileName string `yaml:"file-name"`
    // show-* fields...
}
```

```yaml
output:
  format: text
  file-name: ''
```

Cascading changes in `report/` package:

- **`config.go:ApplyDefaults()`** — `if len(Formats) == 0` → `if Format == ""`, default to `FormatText`
- **`config.go:Validate()`** — `for _, f := range Formats` → single format validation
- **`deliver.go:Deliver()`** — remove `for _, format := range cfg.Formats` loop; route single `cfg.Format` to stdout or `cfg.FileName`
- **`deliver.go:PickBestReport()`** — simplify: only one format is generated, return that output
- **`deliver_test.go`** — update all test cases from `Formats: []Format{...}` to `Format: ...`

## File changes

| File | Action |
|---|---|
| `cmd/go-test-coverage/main.go` | Simplify to `rootCmd.Execute()` |
| `cmd/go-test-coverage/root.go` | **New** — cobra command, flag registration, viper binding |
| `cmd/go-test-coverage/root_test.go` | **New** — tests via `cmd.SetArgs()`, no `os.Args` manipulation |
| `cmd/go-test-coverage/main_config.go` | **Delete** |
| `cmd/go-test-coverage/main_config_test.go` | **Delete** |
| `internal/config/config.go` | Remove `FromFile()` (viper handles YAML reading) |
| `internal/config/config_test.go` | Remove `FromFile` tests |
| `internal/report/config.go` | `Formats[]` → `Format`, `*FileName` → `FileName` |
| `internal/report/*.go` | Cascading changes for single format |
| `internal/report/*_test.go` | Update tests for single format |
| `action/source/action.yml` | Update flag names, remove redundant inputs |
| `.testcoverage.example.yml` | Update output section |
| `go.mod` / `go.sum` | Remove `go-arg`, add `cobra` + `viper` |

## Testing

Cobra enables cleaner testing without `os.Args` manipulation:

```go
func TestRootCmd_ValidProfile(t *testing.T) {
    rootCmd.SetArgs([]string{"--profile", "cover.out"})
    err := rootCmd.Execute()
    assert.NoError(t, err)
}
```

All existing coverage/check/report tests remain unchanged (they don't depend on CLI layer). New `root_test.go` covers:

- Flag parsing and config override behavior
- Config file loading via `--config`
- Validation error propagation
- Version output

## GitHub Action

Update `action/source/action.yml`:

```diff
  inputs:
-   output-formats:
-     description: Comma-separated list of output formats (text, markdown, json)
-   markdown-file-name:
-     description: Save markdown report to this file
-   json-file-name:
-     description: Save JSON report to this file
+   output-format:
+     description: Output format (text, markdown, json)
+   output-file-name:
+     description: Save report to this file
```

```diff
  run: |
    go run .../cmd/go-test-coverage@${{ inputs.version }} \
-     ${{ inputs.output-formats && format('--output-formats={0}', inputs.output-formats) || '' }} \
-     ${{ inputs.markdown-file-name && format('--markdown-file-name={0}', inputs.markdown-file-name) || '' }} \
-     ${{ inputs.json-file-name && format('--json-file-name={0}', inputs.json-file-name) || '' }}
+     ${{ inputs.output-format && format('--output-format={0}', inputs.output-format) || '' }} \
+     ${{ inputs.output-file-name && format('--output-file-name={0}', inputs.output-file-name) || '' }}
```

## Future work

- **TODO: Refactor GitHub Action to use environment variables instead of CLI flags.** With `viper.AutomaticEnv()` and `viper.SetEnvPrefix(...)`, each config key automatically maps to an env var. The `action.yml` `run:` block could set env vars from inputs instead of building a long CLI flag string. This would eliminate the fragile shell templating and make the action definition significantly cleaner.
