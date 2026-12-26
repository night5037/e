package quiz

// Prompts and clues are original. Every answer is linked to its source when
// the question is solved or both participants vote to reveal the answer.
type question struct {
	topic, prompt, clue, answer, source string
	aliases                             []string
}

const (
	planets = "https://science.nasa.gov/solar-system/planets/"
	flight  = "https://www.si.edu/collections/snapshot/wright-brothers-flight"
	apollo  = "https://science.nasa.gov/svs/a-new-look-at-the-apollo-11-landing-site/"
	liberty = "https://www.nps.gov/articles/000/statue-of-liberty-tour.htm"
	pacific = "https://oceanservice.noaa.gov/facts/biggestocean.html"
)

var bank = []question{
	{"science", "Which planet is the largest in our solar system?", "It orbits between Mars and Saturn.", "Jupiter", planets, nil},
	{"geography", "Which ocean has the deepest basin?", "The Ring of Fire surrounds it.", "Pacific Ocean", pacific, []string{"Pacific"}},
	{"sports", "Who scored 100 points in a 1962 NBA game?", "He played all 48 minutes for Philadelphia against New York.", "Wilt Chamberlain", "https://www.nba.com/news/most-points-scored-by-a-player-in-an-nba-game", []string{"Wilt", "Chamberlain"}},
	{"history", "What year did Apollo 11 land on the Moon?", "The landing was on July 20, near the end of the 1960s.", "1969", apollo, nil},
	{"riddle", "My name belongs to a bird, but I landed on the Moon. What was Apollo 11’s lunar module called?", "The bird is a symbol of the United States.", "Eagle", apollo, []string{"The Eagle"}},
	{"science", "What is the smallest planet in our solar system?", "Its orbit is the closest to the Sun.", "Mercury", planets, nil},
	{"geography", "Which river carved the Grand Canyon?", "It shares its name with a US state that borders Utah.", "Colorado River", "https://www.nps.gov/grca/learn/nature/grca-geology.htm", []string{"Colorado"}},
	{"sports", "Who won the NBA MVP award unanimously for the 2015–16 season?", "He made 402 three-pointers that season for Golden State.", "Stephen Curry", "https://www.nba.com/warriors/news/curry-mvp-20160510", []string{"Steph Curry", "Curry", "Steph"}},
	{"history", "Which country gave the Statue of Liberty to the United States?", "The sculptor was Frédéric Auguste Bartholdi.", "France", liberty, nil},
	{"riddle", "I fly without wings and circle the Sun between Mars and Jupiter. I’m the biggest object in the asteroid belt. What am I?", "I’m a dwarf planet with a five-letter name.", "Ceres", planets, nil},
	{"science", "How many planets orbit our Sun, excluding dwarf planets?", "Count four terrestrial planets, two gas giants and two ice giants.", "8", planets, []string{"eight"}},
	{"geography", "What is the capital city of Canada?", "It shares its name with a river between Ontario and Quebec.", "Ottawa", "https://www.canada.ca/en/immigration-refugees-citizenship/services/settle-canada/land-climate.html", nil},
	{"sports", "Who invented basketball at what is now Springfield College?", "His first name was James.", "James Naismith", "https://springfield.edu/about/birthplace-of-basketball", []string{"Naismith", "Dr James Naismith"}},
	{"history", "In what year did the Wright brothers make their first powered flights at Kitty Hawk?", "It was December 17, early in the twentieth century.", "1903", flight, nil},
	{"riddle", "I used to be number nine. In 2006 I joined a smaller class. What world am I?", "I’m now a dwarf planet.", "Pluto", planets, nil},
	{"science", "Which planet is farthest from the Sun?", "It’s the outermost ice giant.", "Neptune", planets, nil},
	{"geography", "Which ocean has the smallest basin?", "Its name begins with A, and it surrounds the North Pole.", "Arctic Ocean", "https://oceanservice.noaa.gov/facts/smallestocean.html", []string{"Arctic"}},
	{"sports", "Who made the first regular-season three-pointer in NBA history?", "He was a Boston Celtic, and his first name was Chris.", "Chris Ford", "https://www.nba.com/news/history-this-date-in-nba-oct", []string{"Ford", "Christopher Ford"}},
	{"history", "Which US state was home to the Wright brothers’ 1903 flights at Kitty Hawk?", "Its postal abbreviation is NC.", "North Carolina", flight, []string{"NC"}},
	{"riddle", "I’m a giant with rings. I come after Jupiter and before Uranus. Which planet am I?", "I’m the sixth planet from the Sun.", "Saturn", planets, nil},
}
