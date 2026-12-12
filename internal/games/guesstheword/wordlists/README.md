# Guess the Word word lists

Two plain-text lists, UPPERCASE, one five-letter word per line, sorted
(byte order), `\n` line endings. They are embedded into the binary by
`../words.go`.

| File          | Words | Purpose                                         |
|---------------|-------|-------------------------------------------------|
| `answers.txt` | 1403  | Words a daily puzzle may pick as the answer.    |
| `allowed.txt` | 8536  | Words a player may type as a guess. Superset of the answers. |

## Sources and licence

### answers.txt

An original list written for this project (not copied from any published
puzzle or answer list, including Wordle's). It is part of this repository and
covered by the repository licence.

Curation: common, everyday English words that a team can be expected to
know. Rules applied:

- exactly five letters, A-Z only; no proper nouns, abbreviations or hyphens;
- no profanity, slurs, sexual, gory, drug or gambling words, and no other
  words likely to be awkward on a shared screen at work;
- obscure or archaic words were dropped; most plain `-S` plurals were dropped
  (a few such as `BLUES` and `TEENS` remain);
- a spread of letters and several repeated-letter words (`EAGLE`, `MERGE`,
  `LLAMA`, `SPEED`) so scoring is exercised;
- a few modern words (`EMAIL`, `PIZZA`, `INBOX`, `PIXEL`) that older
  dictionaries lack.

Screening was done by hand-review of the full list plus a denylist check in
`../words_test.go`. Human review is not perfect: see "Proposing changes".

### allowed.txt

Built from `/usr/share/dict/web2` (Webster's Second International Dictionary,
1934, as shipped with BSD/macOS) unioned with `answers.txt`.

Licence status, stated honestly: Webster's Second International was published
in 1934. The supplier's `/usr/share/dict/README` states that its copyright
has lapsed; we rely on that statement and have not independently verified the
copyright history of the 1934 edition or of the specific word list file.
Individual words are not copyrightable in any case, but the compiled list is
a selection, so we record the claim and its provenance here. If a rights
holder objects, remove the web2-derived words (the game still works with
`answers.txt` alone as the allowed set) and file an issue.

From web2 we keep only entries that are entirely lowercase (web2 capitalises
proper nouns), exactly five letters, and A-Z only. web2 lacks many modern
words, which is why the answers are added to the allowed list. It also
contains many obscure words; that is acceptable for *guesses* and is the reason
answers are a separate, curated list.

## Regenerating allowed.txt

From this directory, on a machine that has `/usr/share/dict/web2`:

```sh
{ grep -E '^[a-z]{5}$' /usr/share/dict/web2 | tr a-z A-Z; cat answers.txt; } \
  | LC_ALL=C sort -u > allowed.txt
```

Then run `go test ./internal/games/guesstheword/`.

## Proposing changes

Open an issue or PR editing `answers.txt` (add or remove words, keep it
sorted, UPPERCASE, five letters) and re-run the command above so every answer
is also in `allowed.txt`. Reports of words that are offensive or too obscure
for an answer are welcome and should be handled by deleting the word from
`answers.txt`. Offensive-word reports can also be added to the denylist in
`words_test.go`.
