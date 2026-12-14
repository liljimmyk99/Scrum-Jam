// Package rooms holds the multiplayer rooms in memory: seats, the host, the
// phases of a round and the games played in them. It does no networking;
// internal/server adapts it to HTTP and WebSockets. Nothing survives a
// restart. The hub has an injected clock and random source, so every rule can
// be tested without waiting.
//
// # Room rules
//
//   - A room is in one phase: "lobby" → (start) → "round" → "results" →
//     (again) → "lobby". The host may also pick another game in the lobby or
//     results, which leaves the room in the lobby.
//   - The creator is the first host. Only the host can start, play again or
//     pick a game.
//   - A room holds at most 12 seats; there are at most 200 rooms, and one
//     client address may hold 20 of them.
//   - A seat nobody connects to within 30 s of joining is freed (its token then
//     gets bad_token), and a room left with no seats is closed. So connect as
//     soon as create or join answers.
//   - Start needs at least the game's minPlayers (never below 3) connected.
//     Those connected at that moment play the round. Anyone who joins later,
//     or was disconnected at the start, watches until the next one.
//   - A dropped player keeps the seat for as long as the room lives; "leave"
//     frees it.
//   - A host who has been disconnected for 60 s is replaced by the
//     longest-joined connected player. A host who leaves is replaced at once.
//   - A round ends when the game says it is done for the players still
//     connected, or when all its players have left. A player who dropped less
//     than 5 s ago (RoundGrace) still counts as connected, so a phone that
//     loses signal for a moment is not skipped; the round then ends up to 6 s
//     after the drop, as the hub checks once a second. If all of its players
//     have been disconnected for 60 s while others wait, the room goes back to
//     the lobby.
//   - A game with timed or automatic phases implements Advancer.
//   - A room expires after 30 min without a join, connection or message, or
//     after 5 min with nobody connected. It is deleted when its last player leaves.
//
// # HTTP routes
//
// All bodies are JSON. Errors are {"error": CODE} with a 4xx or 5xx status.
// POSTs need Content-Type: application/json, at most 1 KiB, no unknown fields.
//
//	GET  /api/rooms/games
//	     200 {"games":[GameInfo]}   (empty when there are no room games)
//	POST /api/rooms              {"game":slug,"name":string}
//	     201 Seat. name is optional here (default "Host").
//	GET  /api/rooms/{code}
//	     200 {"code","phase","game":GameInfo,"host":name,"players":[name,...],"full":bool}
//	POST /api/rooms/{code}/join  {"name":string}
//	     200 Seat
//	GET  /api/rooms/{code}/ws    WebSocket, same origin only
//
//	GameInfo = {"slug","title","blurb","howTo":[string],"minPlayers":int,"setup"?:object}
//	Seat     = {"code":string,"playerId":string,"token":string}
//
// Outside the API, GET /r/{code} is the page a shared link opens. It serves the
// same static room.html whatever the code is; the page's script checks the
// code. /room.html?game=slug is the same page creating a room.
//
// Per client IP: 10 creates a minute (burst 5); lookups, joins and socket
// upgrades together 120 a minute (burst 60). Over that is 429 with
// Retry-After. Separately, wrong room codes and seat tokens (on lookup, join
// and socket auth) are limited to 10 a minute (burst 30); over that, every
// lookup, join and auth from the address is refused with rate_limited. So stop
// reconnecting on room_not_found or bad_token. One address may have 64 sockets
// open and the server 1000; over that the upgrade is 429.
//
// Codes are 6 characters from "ABCDEFGHJKMNPQRSTUVWXYZ23456789"; lower case
// is accepted. The token is the only proof of a seat: keep it (for example in
// sessionStorage) to reconnect, and never put it in a URL.
//
// Names are 1 to 20 characters after CleanText, which removes control,
// bidirectional and invisible characters, collapses spaces and keeps at most 3
// combining marks on a character. A name already in the room gets " 2", " 3"...
// (shortened to stay within 20). Names are user content: write them with
// textContent only.
//
// # WebSocket protocol
//
// Every message is one text frame holding a JSON object with a "type". The
// client's first message, within 10 s, must be auth; messages are at most
// 4 KiB (a longer one closes the socket with status 1009) and unknown fields
// are rejected. A connection may send 120 messages a minute (burst 20); the
// rest are dropped with rate_limited, and after 100 of those the connection is
// closed (status 1008).
//
// Client to server:
//
//	{"type":"auth","token":string}
//	{"type":"start"}                  host, in lobby
//	{"type":"start","options":{...}}  the same, with the host's choices for a
//	                                  game whose GameInfo has "setup"
//	{"type":"move","move":{...}}      a player of this round; shape is the game's
//	{"type":"rename","name":string}   any seat, any phase
//	{"type":"leave"}                  gives up the seat; answered by closed "left"
//	{"type":"again"}                  host, in results: back to the lobby
//	{"type":"pick","game":slug}       host, in lobby or results
//
// Server to client:
//
//	{"type":"state", ...}             see below
//	{"type":"error","code":CODE}      the last message was not applied
//	{"type":"closed","reason":R}      final; the server then closes the socket
//
// R is "expired", "left", "replaced" (the same token connected again, for
// example in another tab) or "shutdown". Do not reconnect after "expired",
// "left" or "replaced".
//
// Every client message that is accepted or refused is answered by a state,
// error or closed message, so a client that gets nothing back can assume the
// connection is dead. The page reconnects (waiting about 1, 2, 4, 8, then 10 s,
// and at least 30 s after rate_limited) after a dropped connection, "shutdown",
// shutting_down, internal_error or rate_limited, and nothing else.
//
// If auth fails the server sends one error (room_not_found, bad_token,
// rate_limited, auth_required or shutting_down) and closes. The server pings every 30 s.
//
// # State snapshot
//
// A full snapshot, built for the receiving player, is sent after auth and
// after every change, so a reconnect needs no replay. Snapshots that a slow
// client has not yet been sent are replaced by the newest one.
//
//	{
//	  "type": "state",
//	  "code": "ABC234",
//	  "phase": "lobby" | "round" | "results",
//	  "game": GameInfo,
//	  "you": {"id":string,"name":string,"host":bool,"playing":bool},
//	  "players": [{"id","name","host":bool,"connected":bool,"playing":bool}],
//	             // every seat, in join order
//	  "round": int,        // rounds started in this room; 0 before the first
//	  "canStart": bool,    // in lobby with enough players connected
//	  "view": object,      // round and results only; the game's, per player
//	  "results": {         // results only
//	    "scores": [{"id","name","points":int}],     // best first
//	    "highlights": [{"label","playerId"?,"text"?}]
//	  }
//	}
//
// "playing" is true for the players of the current or just finished round; it
// is false for everyone in the lobby. results.scores keeps the names of
// players who have since left.
//
// # Error codes
//
//	unknown_game         no room game with that slug (HTTP 404, socket)
//	invalid_name         empty or too long (HTTP 400, socket)
//	room_not_found       unknown or expired code (HTTP 404, socket auth)
//	room_full            12 seats taken (HTTP 409)
//	too_many_rooms       200 rooms open, or 20 for this address (HTTP 503)
//	shutting_down        the server is stopping (HTTP 503, socket auth)
//	rate_limited         too many requests, wrong codes, sockets (HTTP 429) or
//	                     messages (socket)
//	bad_token            no seat has this token (socket auth)
//	auth_required        the first message was not a valid auth (socket auth)
//	invalid_message      not a known message (socket)
//	not_host             host only (socket)
//	wrong_phase          not now (socket)
//	not_enough_players   start refused (socket)
//	not_playing          watching this round (socket)
//	invalid_move         the game cannot read the move (socket)
//	internal_error       anything else
//
// A game may add its own move codes. HTTP also uses the server's usual
// invalid_json, unsupported_media_type, body_too_large and
// method_not_allowed.
//
// # Host choices
//
// A game whose GameInfo has "setup" (a Configured game) lets the host choose
// before each round; "setup" holds what the lobby offers, and its shape is the
// game's. The choices go with start as "options", up to the 4 KiB message cap.
// A refused choice is answered with the game's error code and the room stays
// in the lobby. Start without options uses the game's defaults; options for a
// game without "setup" are invalid_message.
//
// # Race mode
//
// Package internal/games/race (slug "race", offered when the server has
// puzzle files; the games and day choice are internal/games/daily's). setup is {"games":[{"slug","title"}],"minutes":[int],
// "defaultMinutes":int}; options are {"game":slug,"date":"YYYY-MM-DD" or ""
// for today,"minutes":int}, any left out for the default. invalid_options is a
// choice not offered; no_puzzle is a day without that game's puzzle, or a
// future day. Move {"action":value}, where value is the daily game's own: a
// guess string for Guess the Word and Guess the Equation, four words for
// Group the Words. Refusals are the game's codes (invalid_guess,
// not_in_word_list, not_equation, already_guessed), plus already_finished and
// too_late. The view is {"game","title","date","today":bool,"board",
// "limit","secondsLeft","over":bool,"standings":[{"id","name","status",
// "moves","ms"?}],"you"?:{"actions","reply","status"},"answer"?:[string]};
// status is playing, solved or failed. "you" is only in a player's own view and
// "answer" only once they have finished or the race is over. The race ends
// when time is up or every connected player has finished, then shows the
// reveal for 10 s before results.
//
// # Team vote
//
// Package internal/games/vote (slug "vote", offered with race). setup is
// {"games":[{"slug","title"}],"seconds":[int],"defaultSeconds":int}; options
// are {"game","date","seconds"}, with the same defaults and errors as race.
// Move {"turn":n,"action":value}, the action as in race; a vote for any turn
// but the current one is wrong_turn, and a vote after the turn's time or at the
// reveal is too_late. Each vote is checked against the shared board with the
// game's rules (the same refusals as race, and already_guessed for a guess
// already on the board in every game) and replaces the player's earlier
// vote that turn. A turn closes once every connected player of the round has
// voted (and at least one has) or its time is up. The guess with the most
// votes is played; a tie goes to the guess whose earliest vote still standing
// was cast first. A turn without a vote plays nothing; three in a row end the
// game. The view is {"game","title","date","today","board","turnSeconds",
// "turn","secondsLeft","over","stalled"?,"team":{"actions","reply","status"},
// "tally":[{"action","count"}],"voted":[id],"last"?:{"turn","played"?,"by"?,
// "tie","options":[{"action","count","voters"}]},"you"?:{"vote"},
// "answer"?:[string]}. The open turn's tally and "voted" name no one's guess;
// "last" (the closed turn) does. "answer" is only at the reveal (10 s) and
// "team.reply" holds it only once the puzzle is over.
//
// # Demo game
//
// Package demo (slug "tap", only with ROOMS_DEMO=1): move {"tap":true}; view
// {"canTap":bool,"place":int,"tapped":int,"total":int}, where place is your
// own tap position (0 until you tap). A second tap is already_tapped. It ends
// when every connected player has tapped; with n players the first scores n,
// the next n-1, and no tap scores 0. The highlight is {"label":"Fastest
// finger","playerId"}.
//
// # Adding a game
//
// Implement Game and Round, and call Register from init in a package the
// server imports. The hub calls every method with its lock held, so a Round
// needs no locking of its own, and must not block, start goroutines or call
// back into the hub. View's result is marshalled at once. What one player may
// not know must be left out of their View: an id that was not passed to
// NewRound is a watcher, who gets only what everyone may see. Never log
// anything a player typed.
//
// A game the host sets up before each round implements Configured and
// describes its choices in Info.Setup (see "Host choices").
//
// A Round whose phases end on a timer, or once everyone is in, also implements
// Advancer. Take the time from Env.Now, send SecondsLeft in the view (the page
// counts down by itself), and never wait on a player who is not in the list
// Advance is given. Moves should name the turn they are for, so that a late or
// double click cannot act on the next one.
//
// A move is untrusted: decode it with DecodeStrict, and pass every free-text
// answer through CleanText with a length limit before keeping or showing it
// (there is no profanity filter):
//
//	answer, err := rooms.CleanText(m.Answer, 40)
//	if err != nil {
//		return err // invalid_move
//	}
//
// Keep what a Round stores bounded, for example one answer per player, not
// every one sent: up to 200 rooms are held in memory.
package rooms
