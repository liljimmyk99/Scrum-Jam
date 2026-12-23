<div align="center">

# Scrum Jam

**Five-minute games for the start of your call.**

18 word, logic and party games for teams. Share a screen or share a link, and play.<br>
No sign-up, no install, no trackers.

[![CI](https://github.com/liljimmyk99/Scrum-Jam/actions/workflows/ci.yml/badge.svg)](https://github.com/liljimmyk99/Scrum-Jam/actions/workflows/ci.yml)

[Daily games](#daily-games) · [Room games](#room-games) · [More to it](#more-to-it) · [Run it](#run-it) · [Docs](#docs)

<img src="docs/images/hub.png" alt="The Scrum Jam home page: Five-minute games for the start of your call, beside an example Guess the Word board" width="100%">

</div>

## Two ways to play

- **Shared screen.** One person shares and types while everyone else calls out answers. The team solves one puzzle together.
- **Room link.** The host pastes a link in the chat and 3 to 12 people join from their own laptop or phone. That allows secret clues, hidden votes and races.

## Daily games

Ten puzzles, new every day and the same for everyone.

<table>
  <tr>
    <td width="50%" valign="top"><img src="docs/images/guess-the-word.png" alt="Guess the Word with three guesses on the board"><br><b>Guess the Word</b><br>Find the five-letter word in six tries.</td>
    <td width="50%" valign="top"><img src="docs/images/group-the-words.png" alt="Group the Words with two of four sets solved"><br><b>Group the Words</b><br>Sort 16 words into four hidden sets.</td>
  </tr>
  <tr>
    <td valign="top"><img src="docs/images/mini-crossword.png" alt="Mini Crossword, partly filled in, with its clue list"><br><b>Mini Crossword</b><br>A small crossword. Split the across and down clues.</td>
    <td valign="top"><img src="docs/images/find-the-theme.png" alt="Find the Theme with three words found in the letter grid"><br><b>Find the Theme</b><br>A word search where every answer shares a theme.</td>
  </tr>
  <tr>
    <td valign="top"><img src="docs/images/crack-the-brackets.png" alt="Crack the Brackets with three of five nested clues solved"><br><b>Crack the Brackets</b><br>Solve nested clues from the inside out.</td>
    <td valign="top"><img src="docs/images/guess-by-meaning.png" alt="Guess by Meaning with guesses ranked from hot to cold"><br><b>Guess by Meaning</b><br>Every guess is scored by how close its meaning is.</td>
  </tr>
  <tr>
    <td valign="top"><img src="docs/images/word-hunt.png" alt="Word Hunt with a word being traced and a list of found words"><br><b>Word Hunt</b><br>Find as many words as you can in a letter grid.</td>
    <td valign="top"><img src="docs/images/fix-the-grid.png" alt="Fix the Grid with a scrambled crossword and 15 swaps left"><br><b>Fix the Grid</b><br>Swap letters to repair a broken crossword.</td>
  </tr>
  <tr>
    <td valign="top"><img src="docs/images/four-at-once.png" alt="Four at Once with two of the four boards solved"><br><b>Four at Once</b><br>Four word grids, one set of guesses.</td>
    <td valign="top"><img src="docs/images/guess-the-equation.png" alt="Guess the Equation with two guesses on the board"><br><b>Guess the Equation</b><br>Work out the hidden calculation.</td>
  </tr>
</table>

## Room games

Pick a game, paste the link in the call chat, and start once three people are in (four for Team Clues). If someone's connection drops, they return to their seat.

<table>
  <tr>
    <td width="73%" valign="top"><img src="docs/images/room-lobby.png" alt="A room lobby with a link to copy and five players joined"></td>
    <td width="27%" valign="top"><img src="docs/images/room-phone.png" alt="The same room on a phone, voting in a quick poll"></td>
  </tr>
</table>

| Game | How it plays |
|---|---|
| **Team Clues** | Two teams, one word grid. Find your words from one-word clues. |
| **Race** | Everyone solves the same daily puzzle on their own device. Fastest solve wins. |
| **Team Vote** | One daily puzzle, one shared board. The guess with the most votes is played. |
| **Quick Polls** | Five this-or-that questions. Vote, then see how the team splits. |
| **Read the Dial** | One clue, two opposites, one hidden spot. Can the team find it? |
| **One Clue Each** | Help a teammate guess the word. Matching clues are thrown out. |
| **Categories** | One letter, five categories. Write what nobody else will. |
| **Quick Trivia** | Five questions, four choices each. Answer fast to score more. |

<table>
  <tr>
    <td width="50%" valign="top"><img src="docs/images/team-clues.png" alt="Team Clues from the clue-giver's side, with the color key visible"><br><b>Team Clues</b>, as the clue-giver sees it</td>
    <td width="50%" valign="top"><img src="docs/images/race.png" alt="Race, with the player's own board above a live leaderboard"><br><b>Race</b>, with a live leaderboard</td>
  </tr>
  <tr>
    <td valign="top"><img src="docs/images/quick-polls.png" alt="Quick Polls showing how five players split on a question"><br><b>Quick Polls</b>, after the reveal</td>
    <td valign="top"><img src="docs/images/read-the-dial.png" alt="Read the Dial, with the hidden target between Morning person and Night owl"><br><b>Read the Dial</b>, before the clue</td>
  </tr>
</table>

## More to it

<table>
  <tr>
    <td width="50%" valign="top"><img src="docs/images/wheel.png" alt="A wheel with all ten daily games on it"><br><b>Pick for us</b><br>Can't agree on a game? Spin the wheel.</td>
    <td width="50%" valign="top"><img src="docs/images/history.png" alt="Team history showing a nine-day streak and results by day"><br><b>Team history and streaks</b><br>Optional. Stores results only, never names.</td>
  </tr>
</table>

- **Past puzzles.** Missed a day? Every earlier puzzle is still playable.
- **Results to paste.** Copy a finished game's result into the team chat.
- **Write your own.** An optional, token-protected page queues hand-written puzzles for four of the games.
- **No peeking.** The page does not hold the answers; the server sends them once they are solved or the game ends.

## Run it

With [Go](https://go.dev/dl/) installed:

```bash
go run ./cmd/scrumjam
```

Then open <http://localhost:8080>. Or use Docker, and open <http://localhost:8380>:

```bash
docker compose up -d --build
```

It is one Go binary with the puzzles and a plain HTML, CSS and JavaScript front end built in. There is no framework, no build step and no database to set up, and it runs happily on a 2012 Mac mini.

## Docs

- [Development](docs/development.md): commands, settings and how puzzles work
- [Deploy](docs/deploy.md): the server runbook
- [Security](docs/security.md): every measure and accepted risk
- [AGENTS.md](AGENTS.md): scope, layout and rules for contributors

## License

[PolyForm Noncommercial 1.0.0](LICENSE.md): free to use, change and share for noncommercial purposes. The [word vectors](internal/games/wordvec/README.md) and part of the [guess list](internal/games/guesstheword/wordlists/README.md) come from other sources, described in their own notes.
