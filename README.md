# Pipeline Sketchbook

Pipeline Sketchbook draws the experiments behind a mission: what we thought, what we changed, what happened, and where it led. It is a Go command and library that other repositories use to build their own sketchbooks.

A **mission** has one goal and a map of its boards. A **board** asks one question. Its **experiments** are the columns of a table, numbered, with the newest on the left. Each result is a count out of a total, compared with the version to beat. Under them sits the dated record they came from.

## Use it in your repository

Your boards stay in your repository, and so do the pages. This repository holds only the tool.

```sh
go get -tool github.com/behaviorengineering/pipeline-sketchbook/cmd/pipeline-sketchbook@main
go tool pipeline-sketchbook check --source my-mission/boards
go tool pipeline-sketchbook build --source my-mission/boards --out sketchbook
```

`check` draws every page and lists every problem at once, including a page with no breadcrumb back to the front page. `build` writes plain web pages that open from disk, and writes nothing while a board has a problem. Repeat `--source` for more missions.

**The built folder is as private as your boards.** It holds your results and a copy of every evidence file the boards name. Keep it out of git, or publish it only where the people allowed to see the boards can see it.

To put the pages inside a Go program of your own, use the library:

```go
book, err := sketchbook.New(sketchbook.Config{Sources: []string{"my-mission/boards"}})
if err != nil {
	return err
}
_, err = book.Build("sketchbook", false)
```

`book.Handler()` serves the same pages. It does not check who is asking, so put your own sign-in in front of it.

## Preview while you write

```sh
go tool pipeline-sketchbook serve --source my-mission/boards
```

Open http://127.0.0.1:8097, and reload after you save a board file. The preview answers only on your own computer.

## Keep one homepage for all your sketchbooks

List every folder of boards on your computer in `~/.config/pipeline-sketchbook/config.yaml`, or in the file `PIPELINE_SKETCHBOOK_CONFIG` names:

```yaml
sources:
  - ~/work/my-mission/boards
  - ~/work/another-repository/missions/its-mission/boards
```

While you work, run the live view. It opens on a homepage for every sketchbook in the list. Each reload reads the boards and the list again, so changes and new sketchbooks appear without a restart.

```sh
go tool pipeline-sketchbook serve
```

To keep or share a copy, build it. Without flags, `build` writes the same homepage into the `site` folder beside the config file. To share one mission, name its boards and a folder. The pages open from disk or from any static web host, and stay as they were when you built them.

```sh
go tool pipeline-sketchbook build
go tool pipeline-sketchbook build --source my-mission/boards --out my-mission-pages
```

## Write a board

Each mission keeps a `boards/` folder beside its own record, with a `mission.yaml` and one file for each board, in order. `internal/site/testdata/kettle/` is a small made-up mission to copy.

- Results are written `[right, total]`. The tool works out the shares, the misses and the changes.
- List experiments oldest first in the file. The page numbers them from the oldest and shows the newest first.
- `beat` is the id of the version the next one has to beat: the best one so far on the current test. The page shades it and compares the others with it. A board with two or more experiments needs one, unless it has a `table`.
- `conditions` names what every version has to say about how it ran, such as the model and the passes over each piece. Each experiment answers each one, and the page gives each its own row. A board with two or more experiments needs some, unless it has a `table`. One that names `Model` also needs `Passes over each piece`.
- `repeats` is the id of an earlier experiment that this one runs again, in place of `changed`. The page then names the version. `check` refuses a `changed` that says nothing changed, and a repeat with another setup or other conditions.
- `price` names what is priced, such as `Price per call`, and each experiment then gives its own `price`. A board with nothing to show says why in `no_price`. A board with two or more experiments needs one of the two, unless it has a `table`.
- `setup` says what an experiment was tested on. Two results are compared only when their setups match.
- Dates come from the log entries and runs an experiment names. Use `when` only if it has neither.
- `table` names a web page in the record that holds the full benchmark table, and the board shows it. The page needs a `<head>`, an `<h1>` and a `<main>`, and its scripts never run. When it compares versions it has to say which one to beat, the `Model tested`, the `Passes over each piece`, and the price or `No price is shown`.
- Boards that sit together show the same kind of table. When a board, or the one above it, has a `table`, `check` refuses a plain table beside it.
- `short` is the board's name in at most 28 characters. The breadcrumb, the list of boards and the map use it.
- `outcome` is what the tests showed, in at most 80 characters, and never a question: `A lid boils it faster`. A card on the map is titled with the short name and the outcome.
- `because` says why the board was run: what was going on, and what it made you ask. The page shows it above the question. Without it, the page uses the finding in the `why` on the arrow that leads to the board, and leaves out the arrow's question, because the board asks that itself. The first board has no arrow, so it needs a `because`.
- Write `because`, `lesson` and the limits for a skim, in plain words, and say each thing once. Put the main idea between `**` marks to draw it in bold, and put quotes around a text that starts with them. `check` refuses a paragraph with no bold, a whole sentence in bold, a sentence over 28 words, and a line that says again what another line says.
- `hypothesis` is what you expected from an experiment, and the table shows it. Use the words written down at the time, and do not change them to fit the result.
- `answer` is the question's answer in at most 24 characters, such as `"Yes"` or `"25 files"`. Put `Yes` and `No` in quotes. The page shows it largest. Leave it out when no short answer is true, and the lesson leads instead.
- `lesson` explains the answer. Its first sentence has to make sense alone, and the rest gives the numbers behind it in smaller type.
- When the page named in `table` has a `<div id="background">` above its `<h1>`, it says why the test was run, and the breadcrumb goes above it.
- When the page named in `table` has its own element with the id `answer`, the board shows that one and not its own, so a reader meets one answer.
- `hypothesis_written` is `before` when it was written down before the run, and `after` when it was not.

## Shape the tree

The map should let someone who was not there follow the train of thought. It uses the full width of the window, starts in the middle and spreads left and right. These rules make it come out that way.

- Give the first board to the first question. Every later board gets one arrow in, from the board whose result raised its question. Set `parent` to that same board.
- Write the `why` on the arrow as that result, plus the question it raised: `The lid helps. Does size?`. It has to be in the record before the new board's first test. `Next in line` is only for a planned board.
- Give each thing you are improving one board. Put the tests on it in boards underneath: one for its own runs, and one that compares it with the alternatives.
- Title a board with the question it answers or the job it does, in words a stranger knows. Boards that ask the same thing about different parts share one wording.
- When the work turns to something the mission's goal does not name, change the goal before you add the board.

## What it does not do

It does not run tests, call a model, change a mission's files, or send anything anywhere.

## Work on it

`go tool task --list` shows the tasks. `AGENTS.md` holds the rules, and `SECURITY.md` says how to report a security problem.

## Licence

Apache 2.0. See [LICENSE](LICENSE).
