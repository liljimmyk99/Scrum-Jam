# wordvec

A trimmed table of 25,000 common English words with 100-dimension meaning
vectors, used by Guess by Meaning and available as a common-word filter.

## Source

- GloVe (Global Vectors for Word Representation), Stanford NLP, the
  `glove-wiki-gigaword-100` packaging (word2vec text format) from gensim-data.
- URL: <https://github.com/RaRe-Technologies/gensim-data/releases/download/glove-wiki-gigaword-100/glove-wiki-gigaword-100.gz>
- sha256: `4934d4708bf3d65f28fc984dbbfa18af9cbd2505d166a7258a1a957808559b43`
- Licence: Public Domain Dedication and License (PDDL) 1.0.
- Word filter: `/usr/share/dict/web2` (Webster's Second International, 1934,
  public domain) as shipped with macOS.

## Rebuild

Download the file above (do not commit it), check its sha256, then:

```
go run ./tools/buildwordvec -glove glove-wiki-gigaword-100.gz
go test ./internal/games/wordvec ./internal/games/guessbymeaning
```

The builder keeps, in frequency order, the first 25,000 words of 2 to 15
letters that are in the dictionary (or are regular -s, -ed, -ing, -er or -est forms of
one, or are on its short extra list) and are not `Blocked`. Each vector is
scaled to fill a signed byte per component. A different dictionary changes the
vocabulary, and so which guesses are accepted and how they score.

`vectors.bin` layout is described in `wordvec.go`.
