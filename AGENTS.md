# Pipeline Sketchbook

A Go command and library that draws the experiments behind a mission. Other repositories use it to build their own sketchbooks. `README.md` says how to use it and how to write a board. The pages are generic, so the band is grey (`data-owner`, `--brand`).

| Folder | Holds |
| --- | --- |
| `pkg/sketchbook/` | The library other repositories import; keep it small |
| `internal/board/` | Reads boards, checks them against the mission's record, works out changes |
| `internal/site/` | Draws the pages; templates, style and page rules in `assets/` |
| `internal/cli/` | The commands |

Run `go tool task format`, `lint`, `vet`, `test` and `build` before you say a change is done.

## Rules

**CONSTRAINT:** This repository is public. Real boards, scores, evidence and the names of private repositories MUST NOT enter it, its commits or its pull requests.
- MUST use made-up data in tests, examples and docs.
- Enforcement: read the whole diff before each push; every board in it is under `internal/site/testdata/` and made up.
- Violation: STOP, do not push. If it was pushed, tell the user what was exposed.

**CONSTRAINT:** The tool MUST NOT share a sketchbook. `serve` MUST listen on `127.0.0.1` only, and pages MUST show only evidence that a board names.
- MUST NOT let a script from the record run. Evidence is served as plain text, and a benchmark table carries a policy that blocks scripts.
- Enforcement: `TestOnlyThisComputerAndOnlyNamedEvidence` and `TestDrawnPages` pass.
- Violation: STOP, restore the limit, run the test again.

**CONSTRAINT:** `build` MUST remove only files it wrote itself, and MUST write nothing while a board has a problem.
- Enforcement: `TestBuildClearsOnlyItsOwnFiles` and `TestBuildWritesWhatServeShows` pass.
- Violation: STOP, restore the manifest check, run the tests again.

**CONSTRAINT:** Every number on a page MUST be a count out of its total, and every share, miss and change MUST be worked out by code.
- MUST NOT compare two results with different setups.
- Enforcement: `TestLoadRefuses` and `TestChangesCompareOnlyTheSameTest` pass.
- Violation: STOP, put the counts in the board file and the sum in `internal/board/`.

**CONSTRAINT:** Every experiment MUST be dated from the mission's own log or runs when it has them.
- Enforcement: `go run ./cmd/pipeline-sketchbook check` reports no problem.
- Violation: STOP, name the log entry or run in the board file.

**CONSTRAINT:** A board MUST open with its answer, then its table, and hold nothing else above that table but its question, its tests and its pass mark. A board that names a `table` MUST show that table itself. MUST NOT add a chart, a colour key or a tally to a board. Each rule about how a page looks MUST be checked in `checkRules()` in `assets/page.js`.
- Enforcement: `TestDrawnPages` passes on good pages and fails a broken one. Open any page with `#check` to see its result.
- Violation: STOP, add the missing check in the same change as the rule.

**CONSTRAINT:** Every page except the front page MUST have a breadcrumb above its title, and every board MUST list the boards beside it, a benchmark table included. MUST NOT hand a reader the table's own file from the record, because it has no way back; give the board's address.
- Enforcement: `check` and `build` draw every page and refuse one with no way back; `TestCheckRefusesAPageWithNoWayBack` passes.
- Violation: STOP, restore the way back in `internal/site/table.go` or the page's template, run `check` again.
