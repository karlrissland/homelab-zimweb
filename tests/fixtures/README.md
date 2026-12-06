# Original fixtures

All content is original test data. `source\book.epub` contains opaque test bytes,
not a readable ebook; only its MIME/disposition and exact-byte download contract
are exercised. No copyrighted archive content is copied into fixtures.

The libzim 9.5.0 writer creates small indexless archives. The fixture-build stage
compiles the generator separately from the release helper:

```sh
c++ -std=c++17 -static generate.cpp $(pkg-config --static --cflags --libs libzim) -o generate
./generate /fixtures source
```

Generated `.zim` files are build artifacts, excluded from source and Docker
contexts. Use the Docker fixture-build stage rather than installing libzim on Windows.

The original legacy-filtered fixture includes internal entries to exercise an empty
bounded window with another Next page. Corrupt-main listing checks deliberately
read metadata only; retrieval of that main payload must still fail explicitly.

## Internal embedded-search adapter

The standard integration suite checks actual indexless Kiwix responses while pages,
fallback browsing and the archive entry named `search` remain available. Unit tests
use original XML; no fixture index is built and no production search route is added.

To exercise an existing indexed archive read-only through the Go adapter:

```powershell
$env:ZIMWEB_TEST_RUN = 'Test(IndexlessEmbeddedSearch|EmbeddedSearchWitness)$'
.\tests\integration\runner.ps1 -IndexedArchive 'C:\Users\karl_\Downloads\gutenberg_en_all_2025-11.zim'
Remove-Item Env:\ZIMWEB_TEST_RUN
```

`ZIMWEB_TEST_INDEXED_ARCHIVE` is the test-only container path set by the runner.
Without it, indexed-witness acceptance is explicitly skipped. The adapter queries
the supervised Kiwix process, verifies selected-archive result URLs, distinguishes
zero matches from an unavailable index, and resets capability on reader restart.
Results contain text, not trusted HTML; any future UI must escape titles and snippets.
Public search UI, database storage, index copying and crawling are not implemented.

For the ten-minute four-reader witness exercise, select `^TestFourReaderWitness$`
and pass `-LongRun` to the same runner. This sets test-only
`ZIMWEB_TEST_LONG_RUN=1`; without it the long exercise is explicitly skipped.
The standard suite checks four-reader behavior on original fixtures quickly.
