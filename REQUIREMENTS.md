# Chronarium: Requirements

Written on 2026-12-26 from the user's plan of the same day. The drawings are approved.

## 1. Introduction

### 1.1 Purpose

A museum of timekeeping for the reMarkable Paper Pro. It lets the reader go from a clock in a
museum to the kind of clock it is, to the mechanism inside it, to the people who made it, to the
physics it rests on; a small laboratory lets the reader work the figures. Each statement says who
makes it. Everything but the full articles is built in, so it needs no network.

### 1.2 Intended audience

Whoever reads it on the tablet and whoever builds and maintains it.

### 1.3 Scope

Three phases. **All are in scope.** Each phase ends in a release; work on the next one starts
after it.

| Phase | Release | Subjects |
|---|---|---|
| 1 | 1.0.0 | Collection, Mechanisms, Timeline, People, Principles, Laboratory (pendulum, longitude, quartz divider, gears), handwritten notes, an object of the day |
| 2 | 1.1.0 | Laboratory: temperature, relativity, sun time and star time; a map of where the objects were made |
| 3 | 1.2.0 | Laboratory: how steady a clock is (Allan deviation), a converter between time scales |

Won't this time:

- Newer data by download: newer data comes with a new version of the app.
- A list of what was read lately: Bookmarks serve that.
- Links to InkEpoch or InkCosmos: neither has to be there.

Out of scope (decided, not deferred):

- A clock face, an alarm, a timer or setting the tablet's clock.
- Any claim that the tablet keeps exact time.
- Navigation: the longitude experiment explains and does not find a position.
- Prices, dealers, judging whether a watch is genuine.
- A figure worked out for a historical clock that no source gives.
- Text written or summarised by AI.
- Animation, accounts and telemetry.
- Choosing the layout by hand: it follows the way the tablet is held (FR-008).

### 1.4 Definitions

| Term | Meaning |
|---|---|
| Tablet | The reMarkable Paper Pro this runs on |
| AppLoad | Community xovi extension that adds application launchers to the tablet's interface |
| Subject | One part of the museum, with a tile of its own on the front page |
| Label | What stands behind what is showing: Sources (words and figures of a named source), Measured (values a named laboratory published), Worked out (the app's own arithmetic) or Schematic (a drawing that explains, not to scale) |
| Object | One thing a museum or a laboratory holds, with its own record |
| Kind | A kind of clock, such as the longcase clock. It is never an object |
| Family | The kinds that keep time by the same thing: the sky, a shadow, a flow, a flame, a foliot, a pendulum, a spring, electricity, quartz, atoms, light |
| Replica | An object made later to be like another; always called one |
| Reconstruction | An object or a drawing made from a description of something lost; always called one |
| Moment | One dated event: something made, invented, published, patented, tried, adopted, defined, founded or found |
| Mechanism | A part of a clock that does one job, such as the anchor escapement |
| Stage | One of the positions a mechanism passes through, in order |
| Beat | One swing of a pendulum one way; a full period is two |
| Rate | How much a clock gains or loses, as a share of the time that passes. A clock that gains has a rate above zero |
| Time scale | A way of counting seconds, such as UTC or TAI. It is neither a time zone nor a calendar |
| Kept | Stored on the tablet, readable with no network |

### 1.5 References

- ISO/IEC/IEEE 29148:2018 (requirement quality characteristics)
- The Met, open access: <https://www.metmuseum.org/hubs/open-access>
- NIST, A Walk Through Time: <https://www.nist.gov/pml/time-and-frequency-division/popular-links/walk-through-time>
- NIST Special Publication 1065, Handbook of Frequency Stability Analysis
- BIPM, the second: <https://www.bipm.org/en/si-base-units/second>
- F. J. Britten, The Watch and Clock Makers' Handbook, Dictionary and Guide, 1896
- Wikipedia: <https://en.wikipedia.org>
- Wikimedia Commons: <https://commons.wikimedia.org>
- InkFromage: REQUIREMENTS.md, the nearest app in shape
- WildFolio: REQUIREMENTS.md (notebook), InkMatter: REQUIREMENTS.md (figures worked by the app)
- InkBoard: REQUIREMENTS.md, FR-030 and FR-043 (turning), NFR-COLOUR-002 (colours)
- The mock-ups at the root, one per layout (`LAYOUT` and `PORTRAIT`): `-FRONT`, `-COLLECTION`,
  `-FAMILY`, `-KIND`, `-OBJECTS`, `-CHOOSE`, `-OBJECT`, `-COMPARE`, `-MECHANISMS`, `-MECHANISM`,
  `-TIMELINE`, `-MOMENT`, `-PEOPLE`, `-PERSON`, `-PRINCIPLES`, `-PRINCIPLE`, `-ACCURACY`,
  `-LABORATORY`, `-PENDULUM`, `-LONGITUDE`, `-QUARTZ`, `-GEARS`, `-STEADINESS`, `-TIME-SCALES`, each ending `-MOCKUP.svg`

## 2. Overall description

### 2.1 Product perspective

A tenth AppLoad application beside InkBoard, Inkquirer, CurioVault, InkEpoch, WildFolio,
InkCosmos, InkMatter, InkGem and InkFromage, sharing their code through the
`reMarkablePro-common` module.

### 2.2 User classes

One: the reader.

### 2.3 Operating environment

The tablet as measured in InkBoard's section 2.3: aarch64, AppLoad 0.6.0 on xovi, one
1620 × 2160 qtfb surface in RGB565, taps in surface pixels and a rotation code on connecting
and on every turn.

The sources, measured on a computer on 2026-12-26:

| Source | What it gives | Measured |
|---|---|---|
| The open collections of the Met, the Smithsonian, the Rijksmuseum, the Getty, Cleveland and the Walters; Wellcome Collection; Wikimedia Commons for others | Objects with their record and a photograph | 248, each looked at: 164 photographs are strong, 84 usable. 163 come from Western Europe, which is what these collections hold. None of them holds an electric, a quartz or an atomic clock; those come from Commons |
| The same | Whole sentences about the object itself | 108 of the 246. The rest have their record alone |
| Wikipedia, NIST | Kinds of clock | 60, in 13 families |
| The same | People | 40, with 14 institutions |
| The same | Moments | 110, from 2300 BC to this century |
| The same | Principles | 35 |
| The same | Mechanisms | 24 |
| Britten, 1896 | How to set out an escapement | 8 mechanisms are drawn from it in motion. Every one was turned through its whole cycle in steps; no two parts ever lie over each other by more than the width of a line |
| NIST | How well clocks have kept time | 17 clocks, from 15 minutes a day to less than one second since the Big Bang |

The counts are those of the research. What the app ships is counted again when its data are made.

### 2.4 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi. Its launcher is named "Chronarium";
  its folder is `/home/root/xovi/exthome/appload/chronarium`.
- C-2: All application files live under `/home`.
- C-3: No API keys: every source is free and keyless.
- C-4: No user-specific data in source code, documentation or tests.
- C-5: Code the other apps share comes from `reMarkablePro-common` through a `replace`
  directive to the sibling folder; a piece a second app needs moves there rather than being
  copied.
- C-6: Clean architecture as in the other apps: ui → application → domain ←
  infrastructure, held by structural tests; domain and application at 100% coverage.
- C-7: All data is built into the application. Commands run by the maintainer make it from
  named versions of the sources, each checked by its SHA-256 or its revision.
- C-8: No data or picture is released until its source's terms allow it to be passed on,
  commercially as well.
- C-9: Go only: no Python, no C or C++ on the tablet or in the commands.
- C-10: Quantities are held in SI units; the unit is part of the type's name.

### 2.5 Assumptions and dependencies

| ID | Assumption | Checked by | Confirm by |
|---|---|---|---|
| A-1 | Photographs of brass and enamel read well on the panel | The user, on the tablet | The first build shown on the tablet |
| A-2 | Stages of a mechanism are clear as still drawings, one tap apart | The user, on the tablet | The first build shown on the tablet |
| A-3 | No leap second comes before 28 June 2027, where the list built in ends | The IERS list; from that day the page says "not known" | A new list, read when the data are made again |

## 3. Requirements

Priorities use MoSCoW: Must, Should, Could, Won't. Within a phase every requirement is
needed for that phase's release.

### 3.1 Functional requirements: every subject

**FR-001 Front page** (Must, phase 1)
Chronarium shall show a front page with one tile for each subject in that release; a tap on a
tile opens its subject.
Acceptance: 1.0.0 shows six tiles.

**FR-002 Label of a page** (Must, phase 1)
Chronarium shall show on every subject's page the word Sources, Measured, Worked out or Schematic
for what is showing.
Acceptance: inspection of the golden images of every subject in both layouts.

**FR-003 Credit** (Must, phase 1)
Chronarium shall name on every subject's page the source of its figures, words and pictures with
their licence; a photograph also names its maker or the museum that gives it.
Acceptance: inspection of the golden images.

**FR-004 About these figures** (Must, phase 1)
When the reader taps About these figures in the corner menu, Chronarium shall show the subject's
sources, their versions and licences, what they leave out and the day they were read.
Acceptance: a test finds every source on the page of each subject that uses it.

**FR-005 Missing value** (Must, phase 1)
If a source has no value for a figure, then Chronarium shall write "not known" in its place.
Acceptance: an object whose record names no maker shows "not known".

**FR-006 Bookmarks** (Must, phase 1)
Chronarium shall list the bookmarks, the latest first, offer "Keep this page" above them and a
cross on each that removes it; a tap on one shows that page.
Acceptance: a bookmark is there after a restart and shows the same page.

**FR-007 Bookmark not saved** (Must, phase 1; the failure path of FR-006)
If a bookmark cannot be saved, then Chronarium shall say so on the screen and log the reason.
Acceptance: with the folder read-only, the words are shown.

**FR-008 Layout follows the tablet** (Must, phase 1)
When AppLoad reports a rotation, Chronarium shall draw whatever is showing again in the
landscape layout for codes 1 and 2 and in the portrait layout for codes 0 and 3, keeping the
object, the choices, the stage, the settings of an experiment and an article's page.
Acceptance: a test per screen turning a fake screen and then tapping a control of the new
layout.

**FR-009 Start on the front page** (Must, phase 1)
When Chronarium starts, it shall show the front page. When the reader taps a subject's tile,
Chronarium shall show the page that subject opens on. Until it is closed, the choices made in
the Collection and the settings of each experiment stay as they were left.
Acceptance: set the pendulum to 2 m, go to the front page, open the pendulum: it is still 2 m.

**FR-010 Corner menu** (Must, phase 1)
Chronarium shall offer in the shared corner menu: About these figures, About, Licence, Close
Chronarium and Back.
Acceptance: Close returns to the tablet's interface.

**FR-011 Words shown** (Must, phase 1)
Chronarium shall describe each object, kind, mechanism, person, moment and principle with whole
sentences of its source, unchanged, taken from a revision or a page that is recorded.
Acceptance: a test compares every built-in sentence with its recorded source.

**FR-012 Read about it** (Must, phase 1)
When the reader taps "Read about it", Chronarium shall show the Wikipedia article of what is
showing in the shared reader (its credits at the end) and keep it with its pictures. A page with
no such article offers no such button.
Acceptance: Back returns to the same page; the article opens again with the network off.

**FR-013 Article that cannot be had** (Must, phase 1; the failure path of FR-012)
If an article is not kept and cannot be fetched, then Chronarium shall say on the page whether
Wi-Fi is needed, Wikipedia is busy or it has no such article.
Acceptance: with the network off, the page says that Wi-Fi is needed to read it the first time.

**FR-014 Find** (Must, phase 1)
When the reader enters letters on the shared keys, Chronarium shall list the objects, kinds,
mechanisms, people, moments and principles that match: a word of the name starting with them, of
another name it goes by, of a maker or of a museum's own number. Accents count for nothing.
Acceptance: "breg" lists Abraham-Louis Breguet and the objects he made; "grasshopper" shows FR-015's
words if nothing goes by that name.

**FR-015 Nothing found** (Must, phase 1; the failure path of FR-014)
If nothing matches, then Chronarium shall say so and keep what was entered.
Acceptance: "zzz" shows the words.

**FR-016 Notes by hand** (Must, phase 1)
When the reader taps Notes on a page about one object, kind, mechanism, person, moment or
principle, Chronarium shall open the shared notebook for it; everything written is listed from
Bookmarks. A page about no one of them offers no Notes.
Acceptance: a note on an object is there after a restart; the list of objects has no Notes.

**FR-017 Ink that cannot be saved** (Must, phase 1; the failure path of FR-016)
If a note cannot be saved, then Chronarium shall say so on the notebook's page and keep the ink
on the screen.
Acceptance: with the folder read-only, the words are shown and the strokes stay.

**FR-018 Words in English** (Must, phase 1)
Chronarium shall show everything in English but proper names. If Wikimedia's record of a drawing
in an article says that its words are in another language, then Chronarium shall leave it out.
Acceptance: no figure's words are in another language.

**FR-019 Object of the day** (Must, phase 1)
Chronarium shall show on the front page one object that has a strong photograph. It shall be the
same one all day, change at midnight by the tablet's clock and need no network.
Acceptance: the same date gives the same object on every start; none comes twice before each has
come once.

### 3.2 Phase 1: Collection

**FR-020 The families** (Must)
The Collection shall open on the families in the order of what keeps the time, from the sky to
light, each with a photograph of one of its objects, its name, what keeps its time and its numbers
of kinds and objects. A family with no object shows the photograph of its first kind and counts its
kinds alone. A tap on a family opens its kinds, each with a photograph and its number of objects;
a kind with none has the words of FR-022. The objects whose record does not tell their kind have a card of their own.
Acceptance: the numbers equal those a test counts in the data; every kind is reached from one family;
no card is without a photograph.

**FR-021 One kind** (Must)
Chronarium shall show for a kind of clock its words, a photograph of an object of that kind, what
drives it and what keeps its time where a source says, its objects, its mechanism and its people,
each of which a tap opens.
Acceptance: Longcase clock leads to the anchor escapement.

**FR-022 A kind with no object** (Must; the failure path of FR-021)
If the collections hold no object of a kind, then Chronarium shall show a free photograph of
the kind itself, else a drawing made from the words on its page, with a few words for what is on it and say that it is not one of the museum
objects; it shall show no other kind's object as if it were one.
Acceptance: a test finds an object of the kind, such a photograph or such a drawing for every kind;
the data is refused where one has none of them.

**FR-023 The objects** (Must)
Chronarium shall show objects by date, twelve to a page, each with its photograph, its name, its
date as its museum writes it and its museum.
Acceptance: at least 200 objects.

**FR-024 Choosing** (Must)
When the reader taps Choose, Chronarium shall offer family, part of the world, century and
museum. Within one of them an object has to fit any of the choices made; between them it has to
fit all. The number that fit shows before the list is opened.
Acceptance: Spring with North America lists only what fits both.

**FR-025 Nothing fits** (Must; the failure path of FR-024)
If no object fits, then Chronarium shall say so, keep the choices and offer to clear them.
Acceptance: Atomic with the 15th century shows the words.

**FR-026 One object** (Must)
Chronarium shall show an object's photograph whole, its maker, its date, where it was made, its
materials, its size, its museum and the museum's own number as the record gives them, its words
where a source has any and its kind, mechanism and people, each of which a tap opens.
Acceptance: every object names its museum or says "not known"; its date reads as the record's; a
maker the record doubts is shown with the record's own words of doubt.

**FR-027 A replica says so** (Must)
If an object is a replica, a reconstruction, a model or a drawing, then Chronarium shall write
that word under its name on its own page and in every list.
Acceptance: a test finds the word for every object whose record is not of an original.

**FR-028 Where it is now** (Must)
Chronarium shall name the museum that holds an object as the holder and shall never say that it
is on display.
Acceptance: a test finds no such words in the data.

**FR-029 Side by side** (Must)
When the reader taps Compare, Chronarium shall show two or three objects side by side in rows of
one order: date, made in, maker, family, materials, size, museum.
Acceptance: three objects in both layouts.

### 3.3 Phase 1: Mechanisms

**FR-030 The mechanisms** (Must)
Chronarium shall list the mechanisms by the job they do: what drives, what lets go, what keeps
time, what corrects, what counts and strikes.
Acceptance: at least 20; each stands in one group.

**FR-031 One mechanism** (Must)
Chronarium shall show for a mechanism a drawing of its own marked Schematic with its parts named,
its words and the kinds and objects that have it, each of which a tap opens.
Acceptance: a test finds a name for every numbered part.

**FR-032 Stage by stage** (Must)
Where the way a mechanism moves was worked out from a published construction, Chronarium shall show
its stages one at a time; two arrows step to the one after and the one before, the last leading
to the first. An arrow on the drawing shows which way each part is turning. A stage no source has a
sentence for shows its title alone.
Acceptance: in the deadbeat escapement the wheel never turns back; in the anchor escapement it
does.

**FR-033 No motion held** (Must; the failure path of FR-032)
If no construction was worked out for a mechanism, then Chronarium shall show one still drawing with
no arrows to step and claim no motion for it. Before release each of these drawings is compared with
a published figure or description, named in the data; one that cannot be is left out.
Acceptance: the co-axial escapement shows no stages.

**FR-034 Drawn, not measured** (Must)
Chronarium shall say on each such page which book its proportions follow; it shall say that the
drawing is not of any one clock.
Acceptance: inspection of the golden images.

### 3.4 Phase 1: Timeline

**FR-040 Through time** (Must)
Chronarium shall list the moments in order, each with its date as its source writes it, what sort
of event it is and where; the reader may choose a part of the world or a sort of event.
Acceptance: "around 1430" stays as it is.

**FR-041 Parts of the world side by side** (Must)
Chronarium shall draw above the list one line of time for each part of the world with a mark for
each moment, so that what happened at once in two places stands one above the other. The scale of
the line is written on it.
Acceptance: a tap on a line chooses that part of the world.

**FR-042 One moment** (Must)
Chronarium shall show a moment's date, place, sort, words and source; it leads to the kind, the
people and the object it is about where one is held.
Acceptance: the clock tower of Su Song leads to Su Song.

**FR-043 Sources that differ** (Must)
Where two sources give a moment different dates, Chronarium shall show both, each with its source.
Acceptance: the pole of Taosi shows 2300 BC and "perhaps 2000 or 2300 BCE".

**FR-044 One sort of event is not another** (Must)
Chronarium shall never write that something was invented where its source says that it was made,
published, patented or adopted.
Acceptance: a test finds the sort of every moment in its data and none left out.

### 3.5 Phase 1: People

**FR-050 The people** (Must)
Chronarium shall list the people in the order they lived, with the institutions after them.
Acceptance: at least 35 people from at least four parts of the world.

**FR-051 One person** (Must)
Chronarium shall show a person's portrait where a free one is held, dates as printed and words; it
leads to the kinds, moments, mechanisms and objects joined to them, each of which a tap opens. An
object is joined to a person only if its record names them as its maker, in the maker's field or in
the object's own title, with no doubt. A replica is never joined as the person's own work.
Acceptance: Thomas Tompion leads to each object of his that is held; John Harrison leads to H1 to
H4 and not to the replica of H1.

**FR-052 No portrait** (Must; the failure path of FR-051)
If no free portrait of a person is held, then Chronarium shall write "no portrait"; it shall draw
no likeness. A picture whose sitter or whose licence is in doubt counts as none. One made after
anyone could remember the person carries the words "imagined later".
Acceptance: a test finds either a licensed portrait or those words for every person.

**FR-053 Credit that is disputed** (Must)
Where a source says that an invention is claimed for more than one person, Chronarium shall show
that sentence on the page of each of them.
Acceptance: the anchor escapement's page names both Clement and Hooke.

### 3.6 Phase 1: Principles

**FR-060 The principles** (Must)
Chronarium shall list the principles in five groups: what swings, what shakes in quartz and atoms,
how good a clock is, what a second is and the sky with the calendar.
Acceptance: at least 30 principles, each in one group.

**FR-061 One principle** (Must)
Chronarium shall show a principle's words, its formula where it has one with each letter
explained, a drawing marked Schematic where one is made; it leads to the experiment, the
kinds and the mechanisms that show it.
Acceptance: the pendulum's page leads to the pendulum experiment.

**FR-062 What is settled and what is not** (Must)
Chronarium shall give the day it was read beside every statement about the present definition of the
second or its future; it shall call the nuclear clock and the pulsar clock research.
Acceptance: the page on defining the second anew shows its day.

**FR-063 How well clocks keep time** (Must)
Chronarium shall chart the clocks NIST gives a figure for by how much each gains or loses in a
day, on a scale of powers of ten that is written out, with NIST's own words beside each.
Acceptance: every clock on the chart names its words; one whose words cannot be made a number
stands beside the chart and not on it.

**FR-064 A figure is not a promise** (Must)
Chronarium shall say on that chart that "one second in so many years" is a size of error; it does
not say that a clock ran so long.
Acceptance: inspection of the golden images.

### 3.7 Phase 1: Laboratory

**FR-070 The experiments** (Must)
Chronarium shall list the experiments of that release, each with a small drawing and one line on
what it answers.
Acceptance: 1.0.0 shows four.

**FR-071 Every experiment** (Must)
Chronarium shall show on every experiment its settings with their units, its result, a chart or a
drawing, its formula, what it takes for granted, its source and Reset; what it shows is labelled
Worked out.
Acceptance: Reset gives the settings of the first start.

**FR-072 Limits of a setting** (Must; the failure path of FR-071)
If a step would take a setting past its limit, then Chronarium shall leave it at the limit and
write the limit beside it.
Acceptance: a pendulum's length never reaches 0.

**FR-073 Pendulum** (Must)
When the reader sets a length, a width of swing and the gravity of the Earth, the Moon or Mars,
Chronarium shall show the period, the frequency and the beat; it shall show the length that
gives a chosen period for a small swing and say that it is for one.
Acceptance: 1 m at 9.80665 m/s² gives 2.0064 s; on the Moon, at 1.62 m/s², 4.9365 s; a period of
2 s takes 0.9936 m.

**FR-074 Wide swings** (Must)
Chronarium shall work out a wide swing by the full formula and show how much longer it takes than
a small one; it shall not use the small swing's formula for it.
Acceptance: a swing of 30 degrees either way takes 1.0174 times as long; of 90, 1.1803 times.

**FR-075 A clock's error and longitude** (Must)
When the reader sets a rate, a time at sea and a latitude, Chronarium shall show the clock's
error, the longitude it puts wrong and that distance along the parallel; it shall say whether the
ship is put too far east or west.
Acceptance: +10 parts in a million over 24 h give +0.864 s; 4 s give 1 arcminute, 1.853 km on the
equator, 0.927 km at 60 degrees; a clock that gains puts the ship too far west.

**FR-076 Quartz divider** (Must)
Chronarium shall show 32,768 Hz halved fifteen times, one step at a time, with the frequency after
each; it shall say that not every quartz clock uses that frequency.
Acceptance: step 15 shows 1 Hz.

**FR-077 Gears** (Must)
When the reader sets how many wheels there are, from two to four, the teeth of each and whether the
second and the third share an arbor, Chronarium shall draw
the train with that many teeth and show the turns of the last wheel for one of the first and
which way it turns.
Acceptance: 12 into 36 gives a third, the other way; 12 into 36 into 60 gives a fifth, the same
way; 12 into 36 with 10 on its arbor into 40 gives a twelfth.

**FR-078 Turning force is not speed** (Must)
Chronarium shall show the ideal turning force beside the speed of a train and say that friction is
left out.
Acceptance: a train to one twelfth of the speed shows twelve times the force.

### 3.8 Phases 2 and 3

Each page is drawn in both layouts for the user's approval before it is built. FR-002 to
FR-005, FR-011 to FR-018, FR-071 and FR-072 hold for each.

**FR-080 Temperature** (Must, phase 2)
When the reader chooses a material, a length and a change of temperature of up to 40 °C either way,
Chronarium shall show how much the rod grows or shrinks and how many seconds a day the clock loses or
gains; it shall say how many times too large the drawing shows it and that a real clock answers in
more ways.
Acceptance: a steel rod at 11.3 parts in a million loses 0.488 s a day for each degree Celsius.

**FR-081 Relativity** (Must, phase 2)
Chronarium shall show the change of rate for a difference of height up to 10 km. On its own it shall
show that for a speed below that of light; it shall say that neither is the whole of a satellite's orbit.
Acceptance: 3,874 m/s loses 7,214 ns a day; 1 m/s gives a loss above 0.

**FR-082 Sun time and star time** (Must, phase 2)
When the reader sets a date, a time and a longitude, Chronarium shall show mean and apparent sun
time and star time with how near they are; it shall not use the tablet's place. In a month too short
for the day that is set, the day becomes the last of that month.
Acceptance: twelve dates agree with the United States Naval Observatory within 2 s of time.

**FR-083 Where they were made** (Must, phase 2)
Chronarium shall draw a map with the countries filled by how many of the objects were made there; it
shall say that the numbers count this collection. When the reader taps a country, it shall list the
objects made there.
Acceptance: an object with no country in its record stands in a list beside the map.

**FR-084 How steady a clock is** (Must, phase 3)
Chronarium shall chart the overlapping Allan deviation of a series against the averaging time, with
the estimator and the number of points; a series made by the app is labelled so. If a point is
missing, then it breaks the series there and joins nothing.
Acceptance: the published values of tables 30 and 31 of NIST Special Publication 1065; a steady
offset gives 0 and no point on the chart.

**FR-085 Time scales** (Must, phase 3)
When the reader enters an instant, Chronarium shall show it in UTC, TAI, TT and GPS time from a
dated list of leap seconds; if the list does not cover it, then the page shall say "not known".
Acceptance: 23:59:60 on 31 December 2016 is accepted and is one second before midnight.

### 3.9 Non-functional requirements

| ID | Requirement | Measured by |
|---|---|---|
| FR-080 | `application`: `TestARodHasRoomToGrow`, `TestTheRodsChart`, `TestTheTemperature`; `domain/laboratory`: `TestHeat`; `ui/app`: `TestTheLatestAreSet`; `tests/fit`: `TestLaboratoryFits` |
| FR-081 | `application`: `TestTheRelativity`; `domain/laboratory`: `TestRelativity`; `ui/app`: `TestTheLatestAreSet`; `tests/fit`: `TestLaboratoryFits` |
| FR-082 | `application`: `TestADayIsOneOfItsMonth`, `TestTheSky`; `domain/laboratory`: `TestTheStars`, `TestTheSundial`; `ui/app`: `TestTheLatestAreSet`; `tests/fit`: `TestLaboratoryFits` |
| FR-083 | `application`: `TestKeepingAndFindingACountry`, `TestTappingWhereTheyWereMade`, `TestTheWayBackToTheMaps`, `TestWhatIsNotOnTheMap`, `TestWhatStandsBehindTheMaps`, `TestWhereTheyWereMade`; `ui/app`: `TestAnObjectLeadsBackToTheMaps`, `TestWhereOpens`; `tests/fit`: `TestWhereTheyWereMadeFits` |
| FR-084 | `application`: `TestTheAveragingTimesOfEach`, `TestTheMadeSeries`, `TestTheSteadinessOfARecord`, `TestTheTrack`; `domain/laboratory`: `TestAMissingPointJoinsNothing`, `TestARecord`, `TestMadeClocks`, `TestTheAveragingTimes`, `TestThePublishedDeviations`; `ui/app`: `TestSteadinessAndTimeAreSet`; `tests/fit`: `TestEverySeriesFits`, `TestLaboratoryFits` |
| FR-085 | `application`: `TestAnInstantIsSet`, `TestEveryLeapSecond`, `TestNow`, `TestTheLimitsOfAnInstant`, `TestTheScalesAtALeapSecond`, `TestWhatIsNotKnown`; `domain/laboratory`: `TestALeapSecond`, `TestWhereTheListEnds`; `ui/app`: `TestSteadinessAndTimeAreSet`; `tests/fit`: `TestEveryInstantFits` |
| NFR-SPEED-001 | From a tap to the frame handed to AppLoad takes at most 2 seconds on every page; the panel's own redraw is not counted | A timing run on the tablet |
| NFR-START-001 | A page shows within 5 seconds of launch | Stopwatch on the tablet |
| NFR-ACCURATE-001 | Every built-in value equals its source's, digit for digit, unit conversions aside | Making the data again, which must give the same files |
| NFR-ACCURATE-002 | Every result of the laboratory agrees with the reference values, worked out apart from the app in 60 digits, to 1 part in 10,000,000,000 | A table of cases in the domain's tests |
| NFR-DIGITS-001 | No value shows more digits than its source gives; a result shows at most five | A test over every value shown |
| NFR-GEOMETRY-001 | In every stage of a moving mechanism no part lies over another by more than the width of a drawn line | A test that turns each through its cycle |
| NFR-COLOUR-001 | Every colour drawn is one of ff0000, ff8000, ffff00, 00ff00, 00ffff, 0000ff and 8000ff, black, white or a grey; photographs keep their own | A test over the theme |
| NFR-COLOUR-002 | Text on a colour is black or white, whichever has the higher WCAG 2 contrast | A test over the theme |
| NFR-COLOUR-003 | The screen is opened in AppLoad's content refresh mode, without which the panel shows green as grey | The shared `qtfb` test |
| NFR-COLOUR-004 | Nothing is told by colour alone: parts carry numbers, lines differ in their dashes | Greyscale review of the golden images |
| NFR-LEGIBLE-001 | Sentences, buttons and figures are at least 34 px, labels, notes and credits at least 30 px | A test over the size table |
| NFR-NET-001 | Nothing is fetched except an article the reader asks for | A test counting requests |
| NFR-AWAKE-001 | The tablet is kept awake only while an article is being fetched, for at most 30 seconds after it ends | The shared `awake` tests |
| NFR-DATA-001 | Losing power during a save leaves the file as it was before or after it, never part of each | The shared atomic write's test |
| NFR-PRIV-001 | Nothing leaves the tablet but requests for articles and pictures, each naming the app, its version and its public page, with nothing about the reader | A test of the request |
| NFR-LOG-001 | Failures go to a log under `/home`, capped as the other apps' is | The shared runtime's test |

Not claimed: that it holds every important clock or that its objects stand for the whole world.
Both are said in About these figures.

### 3.10 External interfaces

- Wikipedia's MediaWiki API and page HTML; Wikimedia Commons by picture name.
- AppLoad's qtfb protocol through the shared module.

### 3.11 Data requirements

- **Objects:** the museum, its number, name, maker, date, place, materials and size as the record
  writes them; what it is (original, replica, reconstruction, model, drawing); family, kind,
  words, photograph.
- **Kinds, mechanisms, people, moments, principles:** a stable name, words with their source, what
  each leads to. A moment also has its date as printed, a year to sort by, how exact it is, its
  sort and its place.
- **Drawings in motion:** the outline of every part and its turn at every stage.
- **Photographs:** each with its maker or museum, its page and its licence.
- **State kept on the tablet:** bookmarks, notes, the pens as last left, articles. They stay until
  the reader deletes them; no update removes them and there is no storage limit.

## 4. Other requirements

### 4.1 Legal

The app's own code is GPL-3.0. Each source keeps its own terms, which NOTICE.md sets out:

| Source | Terms | Used |
|---|---|---|
| The Met, the Smithsonian, Cleveland, the Walters | CC0 1.0, object by object | Records and photographs |
| The Getty | CC0 1.0 for pictures, CC BY 4.0 for words | Records and photographs |
| The Rijksmuseum | Public domain or CC0, object by object | Records and photographs |
| Wellcome Collection | CC BY 4.0 or public domain, picture by picture | Records and photographs |
| Wikimedia Commons | Public domain, CC0, CC BY or CC BY-SA, picture by picture | Photographs, each with its maker, its licence and links to both |
| Wikipedia | CC BY-SA 4.0 | Sentences and articles, each from a recorded revision |
| Wikidata | CC0 1.0 | Dates and places of people |
| NIST and the former National Bureau of Standards | Works of the United States government | Sentences, figures and photographs |
| BIPM's web site | CC BY 4.0 | The definition of the second |
| NIST's archives of UTC(NIST) against UTC | Works of the United States government | The record whose steadiness is worked out, a point every 10 days |
| IERS list of leap seconds | Public domain | How far TAI is ahead of UTC |
| Britten's handbook of 1896 | Out of copyright | How to set out an escapement |
| Natural Earth | Public domain | The outlines of the map, through reMarkablePro-common; Crimea is drawn as part of Ukraine |

Left out: BIPM's Circular T, whose figures belong to the laboratories that send them; pictures the
Science Museum Group gives for non-commercial use only; NBS Monograph 155, one of whose authors
may not have been a government employee.

Chronarium is not connected with any of them and uses no emblem of theirs.

### 4.2 Localisation

English only, in British spelling. A quoted sentence keeps its source's spelling. Years are written
BC and AD but in a source's own words. Find ignores accents.

### 4.3 Risk

A personal reader; FMEA is disproportionate. The main risk is a drawing of a mechanism that could
not work; FR-032 to FR-034 and NFR-GEOMETRY-001 answer it. The next is a replica taken for an
original; FR-027 answers that.

## Appendix A: Where this differs from the original plan

| Plan | Here | Why |
|---|---|---|
| Brass, parchment, burgundy and slate blue | Pure colours on white | Muted shades read as grey on this panel |
| Five destinations, one of them Discover | Six tiles on a front page with the object of the day | As the other apps |
| People and mechanisms inside the collection | Subjects of their own | Each is a way in; both are full enough |
| 80 to 120 objects | At least 200 | That many usable ones were found |
| Wide swings in a later release | In 1.0.0 | The formula is checked; a small swing's answer alone would mislead |
| Original explanations | Sentences of the sources, unchanged | No text written by AI |
| Reading history | Not kept | Bookmarks serve that |
| Content packs, downloaded and installed | Built into the app | Nothing can be half installed |
| Export of personal state | Not offered | Notes and bookmarks are plain files on the tablet, as in the other apps |
| The Smithsonian through its keyed service | Its open bulk files | No key is needed |
| Low-rate animation | Stages, one tap apart | No animation on this panel |
| A map in the first release | In 1.1.0 | Two thirds of the objects are from Western Europe. The page says that its numbers count this collection |

## Appendix B: Open questions

None.

## Appendix C: Traceability

| Requirement | The test that fails when it breaks |
|---|---|
| FR-001 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `application`: `TestTheSubjects`, `TestWhatTheTilesShow`; `ui/app`: `TestCollectionOpens`, `TestLaboratoryOpens`, `TestMechanismsOpens`, `TestPeopleOpens`, `TestThePrinciplesOpen`, `TestTheTimelineOpens`; `ui/layout`: `TestTheFrontPageIsThatOfTheDrawing`; `tests/fit`: `TestTheFrontPageFits` |
| FR-002 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `application`: `TestEachSubjectsPage`, `TestWhatStandsRoundThem` |
| FR-003 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `application`: `TestAPerson`, `TestAnObject`, `TestEachSubjectsPage`, `TestTheCreditOfAKind`, `TestTheCreditOfSeveralRecords`, `TestWhatStandsRoundThem` |
| FR-004 | `cmd/packchronarium`: `TestAGoodListPasses`, `TestTheFontsHaveEveryLetter`; `application`: `TestAboutTheseFigures`, `TestBehindTheExperiments`, `TestWhatStandsBehindTheCollection`, `TestWhatStandsBehindThePeople`; `infrastructure/packed`: `TestTheObjectsAreClean`; `infrastructure/sources`: `TestTheCreditsNameEverySource` |
| FR-005 | `application`: `TestAnObject`, `TestEveryMoment`, `TestSideBySide`, `TestWhatIsNotKnownOfAKind`, `TestWhatIsToldOfTheDay`, `TestWhatNoRecordHas`; `infrastructure/packed`: `TestTheObjectsAreClean`; `tests/fit`: `TestEveryKindFits` |
| FR-006 | `application`: `TestABookmarkOfAMechanism`, `TestABookmarkOfNothing`, `TestAKeptComparison`, `TestAKeptExperiment`, `TestAKeptExperimentsName`, `TestBookmarks`, `TestGoingAmongThePrinciples`, `TestTheArrowsOfAMoment`, `TestTheCollectionsBookmarks`, `TestTheWayBack`; `ui/app`: `TestBookmarks`; `tests/fit`: `TestTheirNamesFitInTheLists` |
| FR-007 | `application`: `TestABookmarkThatCannotBeSaved`, `TestFindingAMechanism`; `ui/app`: `TestBookmarks` |
| FR-008 | `application`: `TestGoingAmongThePrinciples`, `TestTheArrowsOfAMoment`; `ui/app`: `TestCollectionOpens`, `TestLaboratoryOpens`, `TestMechanismsOpens`, `TestPeopleOpens`, `TestSideBySide`, `TestTheObjectOfTheDayOpens`, `TestTheObjectsOpen`, `TestThePendulumIsSet`, `TestThePrinciplesOpen`, `TestTheTimelineOpens` |
| FR-009 | `application`: `TestOpensOnTheFrontPage`, `TestReset`, `TestSettingsStay`, `TestTheArrowsOfAMoment`, `TestTheObjectsOfAFamily`, `TestTheWayBack`, `TestWhatStaysWithAnotherPage`; `ui/app`: `TestBookmarks` |
| FR-010 | `application`: `TestFindingAMechanism`; `ui/app`: `TestTheMenu`; `tests/fit`: `TestAboutEndsAboveBack` |
| FR-011 | `cmd/packchronarium`: `TestAGoodListPasses`, `TestTheFontsHaveEveryLetter`; `infrastructure/packed`: `TestTheObjectsAreClean`; `infrastructure/sources`: `TestEverythingBuiltInIsChecked` |
| FR-012 | `application`: `TestEveryMoment`, `TestEveryPrinciple`, `TestPagesWithNoArticle`, `TestTheArrowsGoRound`, `TestWhatStandsRoundThem`; `ui/app`: `TestOnAKind` |
| FR-013 | `application`: `TestExperimentsAreFound`; `ui/app`: `TestOnAKind` |
| FR-014 | `application`: `TestAMomentIsFound`, `TestFindingAKind`, `TestGoingAmongThePrinciples`, `TestObjectsAreFound`, `TestPeopleAreFoundAndWrittenAbout`; `ui/app`: `TestFinding`; `tests/fit`: `TestTheirNamesFitInTheLists` |
| FR-015 | `application`: `TestNothingFound`; `ui/app`: `TestFinding` |
| FR-016 | `application`: `TestAMomentIsFound`, `TestAnObjectOfAKnownMaker`, `TestGoingAmongThePrinciples`, `TestPeopleAreFoundAndWrittenAbout`, `TestWhatACollectionPageIsAbout` |
| FR-017 | the `ui/writing` tests, in reMarkablePro-common (`TestInkThatCannotBeSaved`) |
| FR-018 | the `wikipedia` tests, in reMarkablePro-common (`TestADrawingInAnotherLanguageIsLeftOut`) |
| FR-019 | `application`: `TestEachHasItsDay`, `TestTheObjectOfTheDay`, `TestWhatIsToldOfTheDay`; `ui/app`: `TestTheObjectOfTheDayOpens`; `ui/layout`: `TestTheFrontPageIsThatOfTheDrawing`; `tests/fit`: `TestObjectsFit`, `TestTheFrontPageFits`, `TestTheListOfPeopleFits` |
| FR-020 | `application`: `TestAFamilysPage`, `TestEveryKindIsReachedFromOneFamily`, `TestTheFamilies`, `TestTheKindsOfAFamily`, `TestTheObjectsOfAFamily`; `domain/collection`: `TestWhatBelongsTogether`; `infrastructure/packed`: `TestWhatIsBuiltIn`; `infrastructure/sources`: `TestTheCreditsNameEverySource`; `ui/app`: `TestCollectionOpens`; `tests/fit`: `TestCollectionFits` |
| FR-021 | `application`: `TestEveryKind`, `TestSomeOfTheObjects`, `TestTheLongcaseClock`, `TestTheObjectsOfAFamily`, `TestTheWaysFromOneToAnother`, `TestWhatIsNotKnownOfAKind`, `TestWhereTheFirstIsTold`; `domain/collection`: `TestWhatBelongsTogether`; `infrastructure/packed`: `TestTheRestIsClean`; `ui/app`: `TestCollectionOpens`, `TestOnAKind`; `tests/fit`: `TestEveryKindFits` |
| FR-022 | `application`: `TestAKindWithNoObject`, `TestTheKindsOfAFamily`; `domain/collection`: `TestThePhotographOfAKind`; `infrastructure/packed`: `TestEachPartHasWhatItsPageShows`; `ui/app`: `TestOnAKind`; `tests/fit`: `TestCollectionFits`, `TestEveryKindFits` |
| FR-023 | `application`: `TestEveryObjectByDate`, `TestNamesInAList`; `infrastructure/packed`: `TestWhatIsBuiltIn`; `ui/app`: `TestTheObjectsOpen`; `tests/fit`: `TestTheObjectsFit` |
| FR-024 | `application`: `TestChoosing`, `TestTheChoicesInWords`; `domain/collection`: `TestCentury`; `ui/app`: `TestTheObjectsAreChosen`; `tests/fit`: `TestTheObjectsFit` |
| FR-025 | `application`: `TestNoObjectFits`; `ui/app`: `TestTheObjectsAreChosen`; `tests/fit`: `TestTheObjectsFit` |
| FR-026 | `application`: `TestAnObject`, `TestAnObjectOfAKnownMaker`, `TestTheNextObject`, `TestTheWaysFromOneToAnother`; `infrastructure/packed`: `TestTheObjectsAreClean`; `ui/app`: `TestTheWaysFromAnObject`; `ui/layout`: `TestTheObjectAndThePeopleAreThoseOfTheDrawings`; `tests/fit`: `TestObjectsFit` |
| FR-027 | `application`: `TestAFamilysPage`, `TestAModelOnAMakersPage`, `TestWhatIsNoOriginal`; `infrastructure/packed`: `TestTheObjectsAreClean`; `tests/fit`: `TestEveryKindFits`, `TestObjectsFit`, `TestTheObjectsFit` |
| FR-028 | `application`: `TestAnInstitution`, `TestAnInstitutionThatHoldsMany`, `TestNothingSaysOnDisplay`; `infrastructure/packed`: `TestTheObjectsAreClean` |
| FR-029 | `application`: `TestChangingWhatIsSideBySide`, `TestSideBySide`, `TestWhatThereIsToPick`; `ui/app`: `TestSideBySide`, `TestTheQuestionsSideBySide`; `ui/layout`: `TestTheObjectAndThePeopleAreThoseOfTheDrawings`; `tests/fit`: `TestTheObjectsSideBySideFit`, `TestTheObjectsToPickFit` |
| FR-030 | `application`: `TestACardHoldsItsAnchor`, `TestMechanismsByTheirJobs`, `TestOpeningAMechanism`; `domain/mechanisms`: `TestTheList`; `infrastructure/packed`: `TestEachPartHasWhatItsPageShows`, `TestTheRestIsClean`, `TestWhatIsBuiltIn`; `ui/app`: `TestMechanismsOpens`; `ui/layout`: `TestTheCardsOfTheMechanisms`; `tests/fit`: `TestMechanismsFits` |
| FR-031 | `application`: `TestAPartThatIsNotThereIsNotNamed`, `TestEveryPartIsNamedWhereItIs`, `TestFollowingAMechanism`, `TestTheAnchorAtItsFifthStage`, `TestTheCreditOfAMechanism`, `TestTheWaysFromOneToAnother`, `TestWhatIsTold`, `TestWhatKeepsNoTimeIsNotSaidToKeepIt`; `ui/app`: `TestAMechanismMoves`; `ui/layout`: `TestThePlacesOnAMechanismsPage`; `tests/fit`: `TestEveryMechanismFits`, `TestTheNamesOfPartsStandApart` |
| FR-032 | `application`: `TestATrainSaysHowFarItHasTurned`, `TestTheAnchorAtItsFifthStage`, `TestTheStagesGoRound`, `TestTheWaysAreThoseOfTheCycle`; `domain/mechanisms`: `TestAPartThatSwings`, `TestAViewSetsItsPlanes`, `TestTheList`; `infrastructure/packed`: `TestNoPartLiesInAnother`, `TestTheRecoil`; `ui/app`: `TestAMechanismMoves`; `tests/fit`: `TestEveryMechanismFits` |
| FR-033 | `application`: `TestASketchIsLeftOutInOnePlace`, `TestTheSketchesAreOfThoseThatStandStill`; `domain/mechanisms`: `TestTheList`; `ui/layout`: `TestThePlacesOnAMechanismsPage`; `tests/fit`: `TestEveryMechanismFits` |
| FR-034 | `application`: `TestTheAnchorAtItsFifthStage`, `TestTheCreditOfAMechanism`; `tests/fit`: `TestEveryMechanismFits` |
| FR-040 | `application`: `TestALineOfTimeChooses`, `TestEveryMomentIsListed`; `infrastructure/packed`: `TestWhatIsBuiltIn`; `ui/app`: `TestTheTimelineOpens`; `ui/layout`: `TestTheTimelineIsThatOfTheDrawing`; `tests/fit`: `TestTheTimelineFits` |
| FR-041 | `application`: `TestALineOfTimeChooses`, `TestTheLineHoldsEveryMoment`; `ui/app`: `TestTheTimelineOpens`; `ui/layout`: `TestTheTimelineIsThatOfTheDrawing`; `tests/fit`: `TestTheTimelineFits` |
| FR-042 | `application`: `TestAMoment`, `TestEveryMoment`, `TestTheNamesOfASource`, `TestTheWaysFromOneToAnother`; `domain/past`: `TestTheLine`; `infrastructure/packed`: `TestTheRestIsClean`; `ui/app`: `TestAMomentLeadsOn`; `ui/layout`: `TestAMomentIsThatOfTheDrawing`; `tests/fit`: `TestEveryMomentFits` |
| FR-043 | `application`: `TestTwoDates`; `tests/fit`: `TestEveryMomentFits` |
| FR-044 | `application`: `TestEveryMomentIsListed`, `TestInventedIsWhatTheSourceSays`; `infrastructure/packed`: `TestEachPartHasWhatItsPageShows` |
| FR-050 | `application`: `TestAnInstitution`, `TestTheListOfPeople`, `TestTheNextPerson`; `domain/people`: `TestTheyAreFound`; `infrastructure/packed`: `TestTheRestIsClean`, `TestWhatIsBuiltIn`; `ui/app`: `TestAPersonOpens`, `TestAnInstitutionOpens`, `TestPeopleOpens`; `ui/layout`: `TestTheObjectAndThePeopleAreThoseOfTheDrawings`; `tests/fit`: `TestEveryInstitutionFits`, `TestTheListOfPeopleFits` |
| FR-051 | `application`: `TestAPerson`, `TestTheNextPerson`, `TestTheWaysFromOneToAnother`, `TestWhatAPersonMade`; `domain/collection`: `TestWhatBelongsTogether`; `domain/people`: `TestTheyAreFound`; `infrastructure/sources`: `TestTheCreditsNameEverySource`; `ui/app`: `TestAPersonOpens`, `TestTheWaysFromAPerson`; `ui/layout`: `TestTheObjectAndThePeopleAreThoseOfTheDrawings`; `tests/fit`: `TestEveryPersonFits` |
| FR-052 | `application`: `TestPortraits`; `tests/fit`: `TestEveryPersonFits` |
| FR-053 | `application`: `TestADisputedCredit`, `TestWhatIsTold`; `tests/fit`: `TestEveryPersonFits` |
| FR-060 | `application`: `TestThePrinciplesInTheirGroups`; `domain/principles`: `TestTheyAreFound`; `infrastructure/packed`: `TestTheRestIsClean`, `TestWhatIsBuiltIn`; `ui/app`: `TestThePrinciplesOpen`; `ui/layout`: `TestThePrinciplesAreThoseOfTheDrawing`; `tests/fit`: `TestThePrinciplesFit` |
| FR-061 | `application`: `TestEveryPrinciple`, `TestThePrincipleOfThePendulum`, `TestTheWaysFromOneToAnother`; `domain/principles`: `TestTheyAreFound`; `ui/app`: `TestAPrincipleLeadsOn`; `ui/layout`: `TestAPrincipleIsThatOfTheDrawing`; `tests/fit`: `TestEveryPrincipleFits` |
| FR-062 | `application`: `TestAPrincipleThatMayChangeHasItsDay`, `TestWhatMayChangeHasItsDay` |
| FR-063 | `application`: `TestAClockWithNoNumber`, `TestTheChart`, `TestTheClockToldOf`; `infrastructure/packed`: `TestWhatIsBuiltIn`; `ui/app`: `TestTheChartOpens`; `ui/layout`: `TestTheChartIsThatOfTheDrawing`; `tests/fit`: `TestTheChartFits` |
| FR-064 | `application`: `TestTheClockToldOf`; `tests/fit`: `TestTheChartFits` |
| FR-070 | `application`: `TestBeside`, `TestNoneBesideAnExperiment`, `TestTheListOfExperiments`; `ui/app`: `TestLaboratoryOpens`; `tests/fit`: `TestLaboratoryFits` |
| FR-071 | `application`: `TestAStepFromBetweenTwo`, `TestAnExperimentWithNoWords`, `TestLaterExperimentsWithNoWords`, `TestReset`, `TestThePendulumsChart`, `TestTheSteps`, `TestWhatAnExperimentStandsOn`; `ui/app`: `TestThePendulumIsSet`; `tests/fit`: `TestEveryStepFits`, `TestLaboratoryFits` |
| FR-072 | `application`: `TestAKeptExperiment`, `TestSettingsThatCannotBe`, `TestTheLimits`; `tests/fit`: `TestLaboratoryFits` |
| FR-073 | `application`: `TestThePendulum`; `domain/laboratory`: `TestPendulum` |
| FR-074 | `application`: `TestThePendulum`; `domain/laboratory`: `TestWideSwings` |
| FR-075 | `application`: `TestTheLongitude`; `domain/laboratory`: `TestLongitude` |
| FR-076 | `application`: `TestTheQuartz`; `domain/laboratory`: `TestDivider`; `ui/app`: `TestTheOthersAreSet` |
| FR-077 | `application`: `TestTheGears`, `TestTheTrainAsItIsDrawn`; `domain/laboratory`: `TestTheTeethMeshWithoutClash`, `TestTheWheelsStandInARow`, `TestTrains`; `ui/app`: `TestTheOthersAreSet`; `tests/fit`: `TestEveryTrainFits` |
| FR-078 | `application`: `TestTheGears`; `domain/laboratory`: `TestTrains` |
| FR-080 | `application`: `TestARodHasRoomToGrow`, `TestTheRodsChart`, `TestTheTemperature`; `domain/laboratory`: `TestHeat`; `ui/app`: `TestTheLatestAreSet`; `tests/fit`: `TestLaboratoryFits` |
| FR-081 | `application`: `TestTheRelativity`; `domain/laboratory`: `TestRelativity`; `ui/app`: `TestTheLatestAreSet`; `tests/fit`: `TestLaboratoryFits` |
| FR-082 | `application`: `TestADayIsOneOfItsMonth`, `TestTheSky`; `domain/laboratory`: `TestTheStars`, `TestTheSundial`; `ui/app`: `TestTheLatestAreSet`; `tests/fit`: `TestLaboratoryFits` |
| FR-083 | `application`: `TestKeepingAndFindingACountry`, `TestTappingWhereTheyWereMade`, `TestTheWayBackToTheMaps`, `TestWhatIsNotOnTheMap`, `TestWhatStandsBehindTheMaps`, `TestWhereTheyWereMade`; `ui/app`: `TestAnObjectLeadsBackToTheMaps`, `TestWhereOpens`; `tests/fit`: `TestWhereTheyWereMadeFits` |
| FR-084 | `application`: `TestTheAveragingTimesOfEach`, `TestTheMadeSeries`, `TestTheSteadinessOfARecord`, `TestTheTrack`; `domain/laboratory`: `TestAMissingPointJoinsNothing`, `TestARecord`, `TestMadeClocks`, `TestTheAveragingTimes`, `TestThePublishedDeviations`; `ui/app`: `TestSteadinessAndTimeAreSet`; `tests/fit`: `TestEverySeriesFits`, `TestLaboratoryFits` |
| FR-085 | `application`: `TestAnInstantIsSet`, `TestEveryLeapSecond`, `TestNow`, `TestTheLimitsOfAnInstant`, `TestTheScalesAtALeapSecond`, `TestWhatIsNotKnown`; `domain/laboratory`: `TestALeapSecond`, `TestWhereTheListEnds`; `ui/app`: `TestSteadinessAndTimeAreSet`; `tests/fit`: `TestEveryInstantFits` |
| NFR-SPEED-001 | `tests/speed`, run on the tablet |
| NFR-START-001 | by hand on the tablet |
| NFR-ACCURATE-001 | `cmd/packchronarium` against the sources themselves |
| NFR-ACCURATE-002 | `domain/laboratory`: every test |
| NFR-DIGITS-001 | `application`: `TestFiveDigitsAtMost`, `TestTheChart`, `TestThePrincipleOfThePendulum` |
| NFR-GEOMETRY-001 | `domain/laboratory`: `TestTheTeethMeshWithoutClash`; `infrastructure/packed`: `TestNoPartLiesInAnother` |
| NFR-COLOUR-001 | `ui/theme`: `TestOnlyPureHuesAndGreys` |
| NFR-COLOUR-002 | `ui/theme`: `TestWordsReadOnTheirColour` |
| NFR-COLOUR-003 | the `qtfb` tests, in reMarkablePro-common |
| NFR-COLOUR-004 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `cmd/screenshot`: `TestTheScreensMatchTheirGoldens` |
| NFR-LEGIBLE-001 | the golden images |
| NFR-NET-001 | the `ui/atlas/loop` tests, in reMarkablePro-common |
| NFR-AWAKE-001 | the `awake` tests, in reMarkablePro-common |
| NFR-DATA-001 | the `statefile` and `notebooks` tests, in reMarkablePro-common |
| NFR-PRIV-001 | `.`: `TestTheAppNamesItselfAndItsPage` |
| NFR-LOG-001 | the `runtimelog` tests, in reMarkablePro-common |
