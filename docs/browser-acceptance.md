# Browser acceptance

Use an anonymous household browser. The archived interface is primary; the app does
not add an iframe, tree, public search screen, or ebook reader.

## Intended archive

Four household participants each start at `/`, select a book using archived
navigation, read it, and return to its listing with browser Back. At least three
complete that journey without assistance within two minutes. Record actual participant
counts, elapsed times, pages, and failures in `acceptance.md`; automated clients are
not substitutes for these participants.

Verify sampled archived styles/images/fonts, an internal entry link, a same-page
section link, and an archived redirect. Follow an EPUB link and check its filename
and bytes. External links remain external and are not part of the offline guarantee.

## Original fallback fixtures

For the indexless `fallback` fixture, visit `/`, use keyboard-accessible View and
Download links, follow Next, and return with browser Back. Check escaped titles.
Repeat with non-HTML, unreadable, and looping main variants; known readable entries
remain usable. The `empty` fixture reports no browsable content explicitly.
Malformed cursors return 400; a previous-instance cursor returns 409 with a restart
link. An empty filtered window may still have Next.

Record browser/version, actual results, and blocked prerequisites. A written procedure,
HTTP-only check, or missing-browser skip does not constitute browser acceptance.
