package guessbymeaning

import (
	"slices"
	"strings"
)

// The daily secret words, picked by hand: common, concrete, work-safe nouns
// with one main meaning in news and encyclopedia text (the source of the
// vectors). Grouped only to make editing easier.
const answerWords = `
ocean river lake island beach desert forest mountain valley volcano glacier canyon cave cliff hill
meadow swamp jungle prairie reef waterfall stream pond bay gulf coast shore harbor peninsula marsh
rainbow thunder lightning rain snow storm hurricane tornado flood drought fog frost breeze cloud
sunrise sunset shadow sky moon sun star planet comet asteroid galaxy universe eclipse gravity
earthquake avalanche wave tide climate winter summer spring autumn season

dog cat horse cow pig sheep goat rabbit mouse rat lion tiger bear wolf fox deer elephant monkey
gorilla zebra camel donkey kangaroo panda leopard squirrel beaver otter whale dolphin shark octopus
crab lobster shrimp oyster fish salmon trout eagle hawk owl parrot penguin swan goose duck chicken
rooster turkey pigeon crow peacock frog toad turtle snake lizard crocodile dinosaur dragon bee wasp
ant spider butterfly moth beetle mosquito snail worm bat seal

tree flower grass leaf root branch seed bush vine moss fern cactus bamboo oak pine maple willow palm
rose tulip lily daisy orchid sunflower garden orchard farm field wheat rice corn cotton mushroom

apple banana orange lemon grape cherry peach pear melon strawberry pineapple coconut mango olive
tomato potato carrot onion garlic pepper cabbage lettuce spinach bean pea cucumber pumpkin squash
bread butter cheese milk cream egg meat beef bacon sausage soup salad sandwich pizza burger pasta
noodle cake pie cookie biscuit chocolate candy sugar salt honey jam sauce spice vinegar flour dough
breakfast lunch dinner dessert picnic banquet coffee tea juice wine beer soda vanilla cinnamon
ginger mustard peanut walnut almond popcorn pancake pudding yogurt

house home apartment cottage castle palace tower bridge tunnel church temple mosque cathedral chapel
school college university library museum theater cinema stadium arena hospital clinic pharmacy
bank office factory warehouse market shop store restaurant cafe bakery hotel motel inn airport
station garage barn stable prison courthouse lighthouse windmill skyscraper cabin tent mansion
monastery fortress pyramid monument statue fountain park playground zoo aquarium laboratory studio

kitchen bedroom bathroom basement attic hall porch balcony roof ceiling floor wall window door gate
fence stairs elevator chimney fireplace furniture table chair desk bed couch bench stool shelf
drawer closet mirror lamp carpet rug curtain pillow blanket towel soap bathtub shower toilet sink
stove oven refrigerator freezer kettle pot pan plate bowl cup glass bottle jar fork knife
spoon basket bucket barrel box bag suitcase wallet purse envelope package

car truck bus train tram subway taxi bicycle motorcycle scooter boat ship canoe yacht ferry
submarine airplane helicopter balloon rocket satellite wagon carriage sled tractor ambulance wheel
engine brake tire anchor sail paddle road highway street path railway runway traffic map compass
passport ticket luggage journey vacation tourist

head face eye ear nose mouth tooth tongue lip chin neck shoulder arm elbow wrist hand finger thumb
chest stomach leg knee ankle foot toe skin bone muscle brain heart lung liver kidney blood hair
beard mustache smile voice sleep dream memory

shirt trousers jeans skirt dress coat jacket sweater suit uniform hat cap helmet scarf glove sock
shoe boot belt button pocket collar ribbon crown ring necklace bracelet jewel diamond
pearl gold silver copper iron steel wood stone brick concrete cement marble granite sand clay mud
dust smoke steam ice fire flame ash coal oil gas fuel electricity battery magnet crystal plastic
rubber leather silk wool linen paper ink paint glue wax

hammer nail screw saw drill wrench shovel rake axe ladder rope chain wire needle thread scissors
razor brush broom mop sponge lock key hinge spring lever gear pump hose valve candle lantern
torch umbrella camera telephone television radio computer keyboard printer microphone speaker
telescope microscope thermometer clock watch calendar diary notebook newspaper magazine book novel
poem letter stamp pencil pen chalk ruler calculator dictionary flag banner poster sign medal
trophy prize gift toy doll puzzle kite

music song concert orchestra choir band dance ballet opera piano guitar violin drum flute trumpet
harp organ banjo painting sculpture drawing photograph film comedy drama story legend myth circus
carnival festival parade wedding birthday holiday party ceremony game chess dice card soccer
football baseball basketball tennis golf hockey cricket rugby boxing wrestling swimming skiing
surfing sailing fishing hunting camping hiking marathon race

doctor nurse dentist surgeon teacher student professor lawyer judge jury police firefighter soldier
sailor pilot astronaut captain farmer fisherman baker butcher chef waiter barber tailor carpenter
plumber mechanic engineer architect scientist chemist artist painter poet author singer dancer
actor clown magician wizard witch king queen prince princess knight emperor pirate cowboy hero
detective spy reporter editor merchant gardener miner librarian athlete coach referee mayor senator
president ambassador monk priest baby child twin parent mother father sister brother uncle aunt
cousin grandmother grandfather neighbor friend guest crowd family village city town country island
kingdom empire nation border capital

money coin salary tax rent loan budget contract insurance election vote law court language alphabet
word number mathematics history geography science medicine vaccine disease fever virus exercise
meeting interview lecture exam lesson homework degree job career retirement promise secret surprise
silence laughter courage anger fear hope joy wisdom luck peace freedom justice honor
`

// Answers returns a sorted copy of the answer list.
func Answers() []string {
	out := strings.Fields(answerWords)
	slices.Sort(out)
	return slices.Compact(out)
}
