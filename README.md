# Chronarium

![The front page in landscape: the object of the day beside the six ways into the museum](docs/chronarium-front-landscape.png)

*The app's own screens, drawn by `cmd/screenshot`. Held the other way round, the
tablet shows the [portrait page](docs/chronarium-front-portrait.png).*

A museum of timekeeping for the reMarkable Paper Pro, from shadows on the ground to clocks of
light. Its words, records and photographs are built in, so they need no network.
A full Wikipedia article needs Wi-Fi the first time you open it.

![An anchor escapement at its fifth stage, each part numbered and named, with what the pallet does beside it](cmd/screenshot/testdata/chronarium-mechanism-landscape.png)

> **Commercial licences available.** Chronarium is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me separately.
> It covers my own code; third-party libraries, the museums' and
> Wikipedia's words, the photographs keep their own licences. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

## Who it is for

Anyone with a reMarkable Paper Pro in developer mode, with xovi and AppLoad, who
wonders how a clock works, who made it and how time came to be measured.

## Who it is not for

- An unmodified tablet.
- Anyone who wants to value, buy or mend a clock.
- Anyone who needs the exact time: it reads the tablet's clock for the object of the day
  and for the button Now on the page of time scales.
- Anyone who wants handwriting turned into typed text: notes stay as ink.

## What it does

- **Collection:** 246 objects from open museum collections, each with
  its photograph. Choose them by family, place, century or museum; put two or
  three side by side. A replica, a model or a drawing says that it is one. A map shows where
  90 of them were made; the rest, with no single country recorded here, stand in a list beside it.
- **Mechanisms:** 24 of them, from water kept at one level to atoms held by light. Eight are
  drawn stage by stage: tap from one to the next and see which tooth touches what.
- **Timeline:** 110 moments from 2300 BC. Where sources give different dates, both are shown.
- **People:** 40 makers and thinkers with 14 institutions.
- **Principles:** 35, from the shadow of a stick to the second as it is defined now, with a chart
  of how well 17 clocks have kept time.
- **Laboratory:** nine experiments. A pendulum on the Earth, the Moon or Mars, longitude from a
  clock at sea, a quartz crystal counted down to one beat a second, a train of gears, a pendulum
  rod as it warms, what height and speed do to a clock, sun time and star time for a date and a
  longitude you set, how steady a clock is, then any second in UTC, TAI, TT and GPS time.
- **Object of the day** on the front page.
- **Find** any of them by name, accents or not.
- **Notes by hand** about any one object, mechanism, moment, person or principle.
- **Read about it** opens the Wikipedia article with its pictures. It needs Wi-Fi
  the first time; after that it is kept on the tablet.
- **Bookmarks** keep a page to come back to.
- **Turns with the tablet** between a landscape and a portrait layout.

Every page says what stands behind it: Sources, Measured, Worked out or Schematic. What no source
gives is written "not known". The objects are what open collections hold; most come from Western
Europe, so they do not stand for the whole world. About these figures, in the corner menu, says so and
gives the sources.

It asks for no account and has no active AI in the software. Nothing leaves the tablet but the
requests for an article you ask to read. Each names the app, its version and
this page, as Wikipedia asks.

## Built with

| Part | With |
|---|---|
| Language | Go 1.26, one binary with no C code |
| Screen | AppLoad's qtfb, through [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common) |
| Objects and their photographs | the open collections of [The Metropolitan Museum of Art](https://www.metmuseum.org/art/collection), the [Smithsonian](https://www.si.edu/openaccess), the [Rijksmuseum](https://www.rijksmuseum.nl/en), the [J. Paul Getty Museum](https://www.getty.edu/projects/open-content-program/), the [Cleveland Museum of Art](https://www.clevelandart.org/open-access) and the [Walters Art Museum](https://art.thewalters.org); [Wellcome Collection](https://wellcomecollection.org); [Wikimedia Commons](https://commons.wikimedia.org). [SOURCES.md](SOURCES.md) names each maker |
| Kinds, mechanisms, moments, people and principles | sentences of [Wikipedia](https://en.wikipedia.org), each at a recorded revision; sentences of [NIST](https://www.nist.gov), the [US Naval Observatory](https://aa.usno.navy.mil) and the [BIPM](https://www.bipm.org) |
| Outlines of countries | [Natural Earth](https://www.naturalearthdata.com), through reMarkablePro-common |
| Drawings of escapements | set out as F. J. Britten's handbook of 1896 tells |
| Articles | Wikipedia's MediaWiki API and Wikimedia Commons |
| Fonts | DejaVu Sans and DejaVu Serif, embedded |

## Install

On Windows, a Mac with Apple Silicon or 64-bit Linux, [InkFoundry](https://ernster.dev/InkFoundry/) does it:

1. Keep your documents first: the apps need developer mode and turning it on
   erases the tablet. [How to back up](https://ernster.dev/Chronarium/backup.html).
2. [Download InkFoundry](https://ernster.dev/InkFoundry/download.html),
   run it and connect the tablet with its cable. It prepares the tablet.
3. Tick Chronarium and press Install.
4. Open AppLoad on the tablet and start Chronarium.

### From source

Prepare the tablet once with the
[setup guide](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md).
Then, with Go 1.26 installed and the computer online:

```powershell
git clone https://github.com/oernster/Chronarium.git
Set-Location Chronarium
.\build.ps1
.\deploy.ps1 -Tablet <tablet address>
```

```sh
git clone https://github.com/oernster/Chronarium.git
cd Chronarium
./build.sh
./deploy.sh <tablet address>
```

After a reMarkable software update, AppLoad has to be
[set up again](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#after-a-remarkable-software-update).

## Test

```powershell
.\test.ps1
```

```sh
./test.sh
```

## Documents

- [REQUIREMENTS.md](REQUIREMENTS.md): what it does and the test behind each rule
- [ARCHITECTURE.md](ARCHITECTURE.md): the layers and the decisions
- [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md): what was chosen, what it costs and why
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source

## Room on the tablet

Chronarium takes about 53 MB. InkFoundry keeps the old copy until an update is in place, so an update needs about twice that for a moment.

Each Wikipedia article you open is kept with its pictures and is not in that figure. The few measured across these apps took 0.5 to 4 MB each. Nothing kept is removed by itself, so it grows as you read. The app does not watch the room left. On a full tablet a new article does not open; nor can what you write be saved. If you mean to read a lot, about 500 MB free is a sensible amount: room for more than a hundred at the larger size.

To clear only the saved articles, open InkFoundry 1.13.0 or later, press More beside the app, then Clear what it saved; the button shows once there is enough to be worth it. Your handwritten notes, bookmarks and settings stay. Reading an article again then needs Wi-Fi, since it is fetched afresh.

## Supporting the project

Chronarium is free and stays free. There is no paid tier, no licence key and no
feature held back behind a donation.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="assets/donate.png" alt="Donate to Chronarium" width="120"></a>

## Licence

© Oliver Ernster. Chronarium's own code is free software under the GNU General
Public License, version 3 (GPL-3.0); see [LICENSE](LICENSE). A commercial licence
for my own code is also available, separately from the open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).

The words, the records and the photographs built in are other people's work and keep their own terms.
So do the `golang.org/x` libraries (BSD 3-Clause) and the DejaVu fonts.
[NOTICE.md](NOTICE.md) says what each licence covers.
