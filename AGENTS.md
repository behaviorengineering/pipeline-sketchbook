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

**CONSTRAINT:** A board MUST open with its answer, then its table, and hold nothing else above that table but why it was run, its question, its tests and its pass mark. A board that names a `table` MUST show that table itself. MUST NOT add a chart, a colour key or a tally to a board. Each rule about how a page looks MUST be checked in `checkRules()` in `assets/page.js`.
- Enforcement: `TestDrawnPages` passes on good pages and fails a broken one. Open any page with `#check` to see its result.
- Violation: STOP, add the missing check in the same change as the rule.

**CONSTRAINT:** Every page MUST have one order of importance that the eye follows without reading: the question, its answer, the explanation, the results, then how each version ran.
- Why a board was run comes before its question, in quiet type, so a reader knows what was going on. Each experiment shows what we expected, and says so when that was written down after the test.
- The code sets the order: size, weight, colour and space live in `assets/`. A page MUST use at most five text sizes, the ones named in `style.css`, and the answer MUST be at least twice the next one.
- A table MUST have its own order. In its body only the results and the row and group names that lead to them are bold, everything else is quiet, and every row has room. MUST NOT fade a whole table or pack its rows.
- Whoever writes a board file, a person or an AI, sets the words: `answer` in a word or a few, then a `lesson` that opens with the explanation. MUST NOT put an explanation in `answer`.
- MUST NOT show the same answer twice on a page.
- Enforcement: `TestDrawnPages`, `TestPageRulesCanFail` and `TestOneAnswerOnABoard` pass. Then shrink a screenshot until no word can be read: the answer is still seen first, and the results next.
- Violation: STOP, quieten what competes before you make the main thing louder, then draw the page again.

CORRECT: `answer: "Yes"`, then `lesson: A lid helps. It boiled fast 8 times in 10 with the lid on, and 3 in 10 without.`

PROHIBITED: a question, an answer and an explanation all in large bold type.

**CONSTRAINT:** Every word a page shows, in a board file or a template, MUST follow three writing skills, each time, without anyone asking: say it once, patient narrator voice, and skim-reading formatting. When one is not installed, MUST follow its rule here.
- Say it once: each fact has one home on a page. MUST NOT restate what a heading, column, number or picture beside the text already shows.
- Patient narrator: sentences are plain, at most 28 words, and name who did what. Each word makes sense to someone who has seen nothing else.
- Skim reading: `because` and `lesson` have their main idea in `**bold**`, in nine words or fewer. MUST NOT bold a whole sentence.
- `check` refuses what code can judge: a paragraph over ten words with no bold, a sentence in bold, a long sentence, an em dash, filler words, and a sentence that says again what another text on the board says. `build` and `serve` still draw such a board, so one written before this rule keeps working until somebody checks it.
- Enforcement: `go run ./cmd/pipeline-sketchbook check` reports no problem, and `TestCheckedWording` passes. Then read only the bold text on the drawn page: it tells the story. Then delete each sentence in turn: something new is lost.
- Violation: STOP, load the three skills, rewrite the text, run `check` and read the page again.

CORRECT: `because: The kettle **takes too long to boil**, and we had been boiling it with the lid off.`

PROHIBITED: a `because`, a `lesson` and a limit that each say the lid helps.

**CONSTRAINT:** A board's own table MUST show the newest version on the left, number every version from the oldest, and shade one version as the one to beat.
- MUST compare each result with the one to beat, and name the number it is compared with. A result from a different test is compared with the last earlier one that shares its test.
- MUST give each condition of a test, such as the model and the passes over each piece, its own row. A test that was run again MUST name the version it repeats, and MUST NOT read like a second pass over the same piece.
- MUST show what each version cost, or say why no price is shown.
- MUST draw a count as a tall upright bar as high as its share, with the count and the percentage under it, such as `9 of 12 (75%)`.
- MUST show the same kind of table on boards that sit together, so a benchmark table never sits beside a plain one.
- MUST NOT guess the version to beat from the scores. The board file names it in `beat`.
- Enforcement: `check` refuses a board with no `beat`, no conditions or no price, with a plain table beside a benchmark table, with a benchmark table that leaves out its model, passes, price or version to beat, with a condition a version leaves out, with a change that says nothing changed, with a repeat that ran differently, or with its experiments out of date order; `checkRules()` checks the numbers, the order, the shading, the named comparison, the prices and the height of each bar; `TestLoadRefuses` and `TestPageRulesCanFail` pass.
- Violation: STOP, name the version to beat in the board file, or fix `assets/board.html`, run `check` again.

**CONSTRAINT:** Every page except the front page MUST have a breadcrumb above its title, and every board MUST list the boards beside it, a benchmark table included. MUST NOT hand a reader the table's own file from the record, because it has no way back; give the board's address.
- Enforcement: `check` and `build` draw every page and refuse one with no way back; `TestCheckRefusesAPageWithNoWayBack` passes.
- Violation: STOP, restore the way back in `internal/site/table.go` or the page's template, run `check` again.

**CONSTRAINT:** The map MUST read as the train of thought: each branch keeps together, with air between branches, and the reader never loses the map.
- MUST place a board over the boards it led to, with a wider gap wherever boards from two branches meet.
- MUST let every page use the full width of the window, and run the map from one edge of it to the other with no margin. The first board sits in the middle when the page opens, and the branches spread left and right. A wider map scrolls sideways inside its own box. A map bigger than the window MUST show a mini map that frames the part on the screen and moves there on a click or a drag. MUST NOT put a `max-width` on `main`, on the map or on anything that holds the map.
- MUST title a tested card with its short name and its outcome, never a question, and MUST keep the title about as quiet as the line above it.
- MUST use the short name in every link to a board.
- MUST draw each arrow so its head points the way its line runs, open a board in a new tab, and light the route to a board, with its story beside it, when a reader points at it. The page MUST stay lit while the pointer moves from one board to the next, so nothing flashes, and the story MUST keep its side of the window unless it would cover the board.
- Enforcement: `TestTreeKeepsEachBranchTogether` and `TestDrawnPages` pass; `check` refuses a board with no `short` or no `outcome`; `checkRules()` checks the page width, the map from edge to edge, the first board in the middle, the mini map, the titles, the gaps, the tabs, the lit route, its story, and that neither flashes nor jumps.
- Violation: STOP, fix `internal/site/tree.go`, `assets/style.css`, `assets/page.js` or `assets/mission.html`, run the tests again.

CORRECT: `main{padding:24px 28px 80px}`, with the first board in the middle of the window.

PROHIBITED: `main{max-width:1520px;margin:0 auto}`, or a map that opens at its left edge with the first board to one side.
