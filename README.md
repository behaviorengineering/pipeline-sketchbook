# Pipeline Sketchbook

Pipeline Sketchbook draws the experiments behind a mission: what we thought, what we changed, what happened, and where it led. It is a Go command and library that other repositories use to build their own sketchbooks.

A **mission** has one goal and a map of its boards. A **board** asks one question. Its **experiments** run left to right, each with its result as a count out of a total. Under them sits the dated record they came from.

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
- `setup` says what an experiment was tested on. Two results are compared only when their setups match.
- Dates come from the log entries and runs an experiment names. Use `when` only if it has neither.
- `table` names a web page in the record that holds the full benchmark table, and the board shows it. The page needs a `<head>`, an `<h1>` and a `<main>`, and its scripts never run.
- `lesson` opens the board. Its first sentence is the answer, in bold, so it has to make sense alone.
- `hypothesis_written` is `before` when it was written down before the run, and `after` when it was not.

## What it does not do

It does not run tests, call a model, change a mission's files, or send anything anywhere.

## Work on it

`go tool task --list` shows the tasks. `AGENTS.md` holds the rules, and `SECURITY.md` says how to report a security problem.

## Licence

Apache 2.0. See [LICENSE](LICENSE).
