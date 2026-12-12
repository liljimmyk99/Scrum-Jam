package wordvec

import (
	"strings"

	"github.com/liljimmyk99/Scrum-Jam/internal/games/worksafe"
)

// Slurs, explicit words and their forms, kept out of the vocabulary on top of
// the worksafe list. It is matched against whole words only.
const blockedWords = `
anal anally anus arse arses arsehole ass asses bastard bastards beaner beaners bestiality bimbo
bitched bitches bitching blowjob boner bollocks boob boobies brothel brothels bugger buggered
buggery bukkake bullshit butthole chink chinks clit clitoris coitus coon coons copulate copulated
copulating copulation cracker crap crappy cripple cripples cum cunnilingus cunts damned dago
darkie darkies dick dicks dike dikes dildos douche dyke dykes ejaculate ejaculated ejaculating
ejaculation enema erection erections erotic erotica eroticism faggot faggots fags fellatio feces
felch fornicate fornication fucked fucker fucking fucks genital genitalia genitals gimp gook gooks
goddamn gypsy gyp halfbreed handjob hooker hookers horny hump humped humping incest incestuous
injun jap japs jerkoff jigaboo jizz kike kikes kinky kraut krauts labia lesbo lynch lynched
lynching lynchings masochism masturbate masturbated masturbating masturbation midget midgets
molest molestation molested molester molesting molests mongoloid mulatto muff negress negro negroes
negroid nigga nigger niggers nigra nipple nipples nude nudes nudism nudist nudity nympho
nymphomaniac orgasm orgasms orgies orgy paedophile paedophilia pedophile pedophiles pedophilia
paki pakis pecker pederast pederasty penile penises perv pervert perverted perverts phallic phallus
pimp pimped pimping pimps piss pissed pisses pissing polack poontang poop porn porno pornographer
pornographic pornography prick pricks prostitute prostituted prostitutes prostituting prostitution
pube pubes pubic pussies pussy queer queers raghead raper rapes raping rapist rapists rectal rectum
redskin redskins retard retarded retards rimjob sadism sambo scrotum semen sex sexed sexes sexing
sexual sexually sexuality sexy shag shagged shagging shemale shitty skank slag slant slut sluts
slutty smegma sodomite sodomize sodomized sodomy spastic sperm spic spics spook spunk squaw strumpet
suck sucked sucker suckers sucking sucks testicle testicles testes testis threesome tit tits titties
titty tranny transvestite turd turds twat vagina vaginal vaginas vibrator viagra voyeur voyeurism
vulva wank wanker wetback wetbacks whore whored whorehouse whores whoring wog wop wops
`

var blocked = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(blockedWords) {
		m[w] = true
	}
	return m
}()

// Blocked reports whether a word (any case) is too offensive or explicit to be
// accepted or suggested by a game.
func Blocked(word string) bool {
	return blocked[strings.ToLower(word)] || worksafe.Denied(word)
}
