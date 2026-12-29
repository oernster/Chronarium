# Architecture

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md). The approved screens
are the golden images in `cmd/screenshot/testdata`, one for each layout. What was chosen and what it
costs is told in plain words in [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md).

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard |
| I-3 | One home for colours, `internal/ui/theme`; pure hues, black, white and greys only | the same guard; `internal/ui/theme/theme_test.go` |
| I-4 | No user-specific data in source, tests or docs | the same guard |
| I-5 | No Go file over 400 lines; none in the 381 to 399 band | the same guard |
| I-6 | Every screen draws exactly as its golden image; no word is cut | `cmd/screenshot/main_test.go`, `tests/fit` |
| I-7 | Nothing is fetched until the reader asks for an article | the shared `ui/atlas/loop` tests |
| I-8 | A panic while drawing or beside the loop is a line in the log and a screen that says so; the app goes on | the same tests |
| I-9 | Ink that cannot be saved stays on the page and is said to be unsaved | the shared `ui/writing` tests (`TestInkThatCannotBeSaved`) |
| I-10 | A sentence stands unchanged with its source beside it | `TestTheObjectsAreClean` and `TestTheRestIsClean` in `internal/infrastructure/packed`; `cmd/packchronarium` against the sources themselves |
| I-11 | What is no original says so wherever it is shown; what no source gives reads "not known" | the same tests; those of each subject in `internal/application` |
| I-12 | The laboratory's formulas agree with values worked out apart from the app | the tests of `internal/domain/laboratory` |

## 2. Layers

```
internal/domain/
  collection                the families, the kinds and the objects, by family, place and century
  mechanisms                the mechanisms by what they do; the outline of every part of one at each
                            stage (Drawing)
  past                      the moments, where dates differ both of them
  people                    the people, when they lived; the institutions
  principles                the principles by group; the clocks of the accuracy chart
  laboratory                the experiments as formulas: the pendulum, longitude, the quartz crystal, gears, a
                            rod in the warm, relativity, the time by the sun and the stars, how steady
                            a clock is, the time scales with their leap seconds
internal/application        what the app does: Desk (the page of each subject and every word
                            it shows) over the shared desk; files for each subject
internal/infrastructure/
  packed                    the data and photographs built in and the reading of them
  sources                   what is quoted of each source and the credits
internal/ui/
  theme                     what each pure hue is used for, beside the shared hues
  layout                    where everything sits in each layout
  paint                     the app's own pages, on the shared painter
  app                       those pages in the shared run loop: what each tap does
  shot                      one of each screen in both layouts
cmd/chronarium              the composition root
cmd/packchronarium          holds the data to its published sources; makes the photographs
cmd/genicon                 the launcher icon, from assets/app-icon.png
cmd/screenshot              writes the screens as pictures; holds the golden images
files.go                    the files built in from the repository's root
appload/                    the AppLoad manifest
testkit/                    what the tests share
tests/fit                   every page in both layouts: nothing cut, every letter drawn
tests/structural            the shared guards over this tree
tests/speed                 the pages timed, run on the tablet
```

## 3. How it runs

### 3.1 From the sources to the tablet

The lists are kept by hand in `packed/data`. `cmd/packchronarium` holds every sentence in them to
its source, at the version recorded beside it; it makes the photographs and SOURCES.md. The app
reads what is built in once, at its start; `packed.Load` refuses data that points at something
Chronarium does not hold.

### 3.2 A subject

Each of the six has files of its own name in `application`, `ui/layout` and `ui/paint`: `collection`,
`mechanisms`, `timeline`, `people`, `principles` and `laboratory`. Each has a package in the domain, that
of the timeline being `past`. The accuracy chart is a page of the principles; the map of
where the objects were made is one of the collection (`collection_where`). What
joins them is `application/topics.go`, `application/page.go`, `application/see.go` (the ways from
one subject into another), `layout/layout.go`, `paint/acts.go`, `paint/front.go` and `app/app.go`.

### 3.3 A mechanism that moves

`packed/data/geometry` holds each part of a mechanism as outlines, already turned to where it is
at every stage, with the planes they lie in from back to front. Its y goes up. The shared
`ui/atlas/works.go` puts them on a page, called from `paint/mechanisms_stage.go`; the data name the
colour of each. Nothing is worked out on the tablet, so what
a test found of a stage is what the reader sees.

### 3.4 The loop

One goroutine, the shared `ui/atlas/loop`, owns the desk and the screen. A page records the
places on it that answer a tap as it draws them, so what is drawn and what answers cannot
differ. A subject's acts are numbered in a block of its own (`paint/acts.go`), by which a
tap finds its way to the subject.

### 3.5 What is kept

| File | Holds |
|---|---|
| `~/.config/chronarium/state.json` | the bookmarks, the order of the notes, the pens as they were last left |
| `~/.config/chronarium/notes/` | one file for each thing written about |
| `~/.cache/chronarium/articles/` | one file an article, with an index |
| `~/.cache/chronarium/pictures/` | each picture as fetched |

Every file is written whole or not at all. Nothing is ever removed to save space. Notes that
cannot be read are moved aside and kept.

## 4. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `domain/countries`, `infrastructure/countries`, `domain/geography`, `ui/plot` | the map of the countries: its outlines, what is at a place, its filling |
| `domain/cited`, `application/credits` | the words and pictures of others with who made them |
| `domain/dates`, `infrastructure/clock` | the day and which object has its turn on it |
| `infrastructure/sources`, `photographs`, `answers`, `pace` | holding the data to its sources and making the photographs |
| `application/atlas`, `ui/atlas`, `ui/atlas/loop`, `ui/atlas/shots` | all that every atlas has: bookmarks, notes, moves, the head and foot of a page, the lists, the line of time, the choices, the search, every figure of a thing, the run loop |
| `ui/reader`, `infrastructure/shelf` | fetching, keeping and showing a Wikipedia article |
| `infrastructure/launch`, `statefile`, `notebooks`, `awake`, `genicon`, `pngfile` | the start, the files kept, staying awake while fetching, the launcher icon, the pictures of the screens |
| `domain/surface`, `infrastructure/qtfb` | the screen: turns, taps, the pen and parts shown again |
| `ui/canvas`, `ui/theme`, `ui/screens` | drawing, the pure hues, the menu, About and the licence |
| `testkit`, `testkit/atlaskit`, `archtest` | golden images, the fake screen, an atlas under test, the guards |
| `gate.ps1`, `build-app.ps1`, `deploy-app.ps1` and their `.sh` twins | what the scripts here run |

## 5. Design decisions

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| The frame of the app | the shared one | a copy of it | one fix reaches every app |
| The page kept in a bookmark | a struct with a part for each subject | a page type for each | a bookmark is plain JSON; a subject adds fields to its own part alone |
| How a mechanism moves | stages, one tap apart | animation | the panel cannot show one |
| Its shapes | outlines made beforehand | outlines worked out on the tablet | each stage was tested part against part before it was built in |
| A person without a usable portrait | words that say so | a likeness of doubtful standing | a picture of somebody else is a wrong statement |
| Dates that differ | both, each with its source | the one that seems right | which is right is not ours to say |
| The laboratory's starting values | set when its page is first shown | zeros in a new bookmark | a pendulum of no length has no answer |
| The settings of the experiments | the desk keeps all of them at once | those of the page shown alone | going from one to another and back loses nothing |
| The country an object was made in | a field of its own, given where its record or its photograph's page names one country | worked out from the words of its place | "New England" is no England; a doubtful place is on no map |
| The longitude of sun time and star time | one the reader sets, 0 at first | the tablet's own place | the app never asks where it is |
| The time by the sun and the stars | the approximate formulas of the US Naval Observatory, 2000 to 2100 | a table of positions | within 2 seconds of its own tables on the dates tried, which the page says |
| A mechanism that has no stages | one still sketch, left out by deleting its line in `application/mechanisms_sketches.go` | an empty frame | a drawing that is not right is not shown |

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.
