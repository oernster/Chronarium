# What each licence covers

Chronarium's own code is © Oliver Ernster, under the GNU General Public License,
version 3: see [LICENSE](LICENSE). The data, words and photographs built into it are
separate works by other people. They keep their own terms; the GPL does not replace them.
None of their authors endorses Chronarium.

The files are in `internal/infrastructure/packed/data`.

## Kinds, mechanisms, moments, people and principles

`kinds.json`, `mechanisms.json`, `moments.json`, `people.json`, `institutions.json` and
`principles.json` hold whole sentences of Wikipedia's articles, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).

- **By:** Wikipedia's contributors. The files name each article with the number of the
  revision used; the article's history names who wrote it.
- **Changed here:** marks of reference are left out. Nothing else within a sentence is changed.

You may use these files under CC BY-SA 4.0 alone, without the GPL, except for the parts named
below, which keep their own terms.

Some sentences, with the figures of `clocks.json`, are from the web pages of the National
Institute of Standards and Technology and the US Naval Observatory: works of the United States
government, in the public domain there. Those of the International Bureau of Weights and Measures
(BIPM) in `principles.json` are under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). Those
of F. J. Britten's handbook of 1896 in `mechanisms.json` are out of copyright. The app names the page
beside what it gave.

## Objects

`objects.json` holds the records of museums and what each says of its objects.

- **The Metropolitan Museum of Art, the Smithsonian, the Cleveland Museum of Art and the
  Walters Art Museum:** [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/).
- **The J. Paul Getty Museum:** words under
  [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), pictures under CC0 1.0.
- **The Rijksmuseum:** public domain or CC0, object by object.
- **Wellcome Collection:** CC BY 4.0 or the public domain, picture by picture.
- **Wikimedia Commons:** each file under its own licence. The words are its uploader's, whom the
  app names.
- **Changed here:** marks for slanted letters are left out, as are sentences that tell nothing of
  the object. Nothing else within a sentence is changed.
- **Names mended here:** two plain misprints, "babooon" and "Tall- case". "Stoelklok" has its
  meaning in English before it. One object that a museum lists as an astrolabe is called a pocket
  sundial as well, which is what its photograph shows. [SOURCES.md](SOURCES.md) links each record.

- **Countries:** the country an object was made in is given here where its record names one alone;
  for a few it is from the page of its photograph. It is the country as it is today.

## The map

The outlines of countries are from [Natural Earth](https://www.naturalearthdata.com), in the public
domain. They are changed in one way: Crimea is drawn as part of Ukraine.

## Laboratory

The formulas are those of Wikipedia's articles Pendulum (mechanics), Quartz clock, Gear train,
History of longitude, Thermal expansion, Gravitational time dilation and Time dilation; how much each
rod grows is from the first of the last three. Those of the time by the sun and the stars are from the
US Naval Observatory's pages on approximate solar coordinates and sidereal time, in the public domain
in the United States. The pull of gravity on each world is from NASA's planetary fact sheets, a work
of the United States government in the public domain there.

The formula of the Allan deviation, the series to try it with and the values it is held to are from
NIST Special Publication 1065. The record of UTC(NIST) is from [NIST's archives](https://www.nist.gov/pml/time-and-frequency-division/time-services/utc-utc-nist-correlation),
a point every 10 days. Both are works of the United States government, in the public domain there.
The leap seconds are from the [list of the IERS](https://data.iana.org/time-zones/tzdb/leap-seconds.list),
which is in the public domain. The day from which UTC has none any more is from
[Resolution 5 of the 28th CGPM](https://www.bipm.org/en/cgpm-2026/resolution-5).

## Drawings of mechanisms

The files of `geometry` are drawn for Chronarium. Its escapements are set out as told in F. J.
Britten's "The Watch and Clock Makers' Handbook, Dictionary and Guide" of 1896, which is out of
copyright.

## Photographs

The folder `photographs` holds pictures from those collections, each under its own licence: CC0,
CC BY, CC BY-SA or the public domain. None forbids commercial use or changes.

- **By:** [SOURCES.md](SOURCES.md) names each picture's maker, page and licence; the app
  shows the maker and the licence with the picture.
- **Changed here:** each is made smaller; one marked "cropped" there shows a part of the picture.

You may use each under its own licence alone, without the GPL.

Chronarium is not connected with any of these bodies and uses no emblem of theirs.

## Articles

Those a reader opens are Wikipedia's, under CC BY-SA 4.0; each picture has its own
licence, shown with the article. They are fetched, not built in.

## Libraries and fonts

`golang.org/x` libraries are under the BSD 3-Clause licence. The DejaVu fonts are
under [their own](https://github.com/oernster/reMarkablePro-common/blob/main/ui/canvas/fonts/LICENSE-DejaVu.txt),
kept beside them in reMarkablePro-common. A built copy given to anybody else must
have both licences with it.

## Additional permission

Under section 7 of the GNU General Public License, version 3, I give this
additional permission for my own code here and in reMarkablePro-common:

> You may combine this program with the material listed above and convey the
> result, with that material under its own licence rather than under the GPL.
> The GPL still governs the program's own code.

You may leave this permission out of your own copy, as that section says.
