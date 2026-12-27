package quiz

import "github.com/night5037/e/internal/yrg"

type fanCard struct {
	year string
	question
}

// Year filters describe the reference, not necessarily when a joke began.
func fan(year, key, prompt, hint, answer string, aliases ...string) fanCard {
	var url string
	for _, c := range yrg.Archive {
		if c.Key == key {
			url = c.URL
			break
		}
	}
	return fanCard{year, question{"YRG", prompt, hint, answer, url, aliases}}
}

var yrgDeck = []fanCard{
	fan("", "yrg", "What does YRG stand for?", "The G is for Gang.", "YourRAGE Gang", "your rage gang", "yourragegang"),
	fan("2020", "creed", "What was the name of Rage’s first dog?", "Think of the boxing movies starring Michael B. Jordan.", "Creed"),
	fan("2023", "faze", "Which esports org did Rage join in 2023?", "It ends with Clan.", "FaZe Clan", "FaZe"),
	fan("2021", "grunts", "What does YRG jokingly call non-subs?", "A word for foot soldiers.", "grunts", "grunt"),
	fan("2018", "fortnite", "Which battle royale did Rage play with ImDontai and XXXTentacion?", "Where we dropping?", "Fortnite", "Fortnite Battle Royale"),
	fan("2025", "chairbounce", "What’s the name of Rage’s signature seated dance?", "Two words. The second is bounce.", "Chair Bounce", "chairbounce"),
	fan("2022", "facecam", "What did Rage finally turn on after hitting a million on Twitch?", "Viewers could finally see his reactions.", "facecam", "face cam", "camera", "webcam", "cam", "his camera", "his facecam"),
	fan("2021", "curse", "Which joints in Rage’s legs became a running joke?", "Between the hips and ankles.", "knees", "knee", "his knees"),
	fan("2023", "kick", "What green streaming platform did Rage move to in 2023?", "The name is something a soccer player does.", "Kick"),
	fan("2017", "drose", "Which Bulls MVP did Rage defend over his 2K rating?", "He wore number 1.", "Derrick Rose", "d rose", "drose", "rose"),
	fan("2021", "gyatt", "What YRG reaction word starts with G and rhymes with yacht?", "You can spell it with one T or two.", "gyatt", "gyat"),
	fan("2026", "pits", "What breed are Rage’s pits?", "Two words. The second is bull.", "pit bull", "pit bulls", "pitbull", "pitbulls"),
	fan("2019", "flight-vs-duke-dennis", "Flight played Duke Dennis one-on-one in what sport?", "Take it to the hoop.", "basketball", "hoops", "bball"),
	fan("2023", "gta", "What open-world game did Rage play RP in as Brodrick?", "Rockstar’s Los Santos.", "GTA", "GTA V", "GTA 5", "Grand Theft Auto", "GTA RP", "Grand Theft Auto V"),
	fan("2021", "cora", "Which dog came after Creed and starts with C?", "Four letters, ends in A.", "Cora", "Kora"),
	fan("2025", "ayerage", "Finish the music video title ‘Aye ___’.", "It’s right there in the channel name.", "Rage", "aye rage"),
	fan("2020", "album", "Which creator famous for saying FTC had an album Rage reviewed?", "Think of airplanes.", "FlightReacts", "Flight", "flight reacts"),
	fan("2024", "elden", "Which FromSoftware game did Kai marathon that Rage reacted to?", "The Lands Between.", "Elden Ring", "eldenring"),
	fan("2019", "horror-before-facecam", "What game genre gave us all those early no-cam jumpscares?", "Scared of the dark?", "horror", "scary games", "horror games", "scary"),
	fan("2021", "rust", "Which multiplayer survival game had YRG building bases and raiding?", "Its name is what happens to iron.", "Rust"),
	fan("2017", "hammer-time-original-outro", "Finish the name of the old outro ‘Hammer ___’.", "Check your watch.", "Time", "Hammer Time"),
	fan("2022", "nocam", "Rage hit a million on Twitch and which video platform before showing his face?", "Red play button.", "YouTube", "yt"),
	fan("2026", "iceberg", "What giant block of ice is used to rank YRG lore from surface to deep cuts?", "The Titanic hit one.", "iceberg", "ice berg", "the iceberg"),
	fan("2021", "robotics", "Finish the name of the imaginary company behind Rage’s mechanical upgrades, ‘YRG ___’.", "Think robots.", "Robotics", "YRG Robotics"),
	fan("", "karma", "Complete the trio of dogs. Creed, Cora and who?", "What goes around comes around.", "Karma"),
	fan("2023", "collabs", "Which Kai is a frequent Rage collaborator?", "His surname starts with C.", "Kai Cenat", "Cenat"),
	fan("2021", "twin", "What four-letter word does chat use for ‘my duplicate’?", "Two siblings born together.", "Twin", "my twin"),
	fan("2026", "vaulted", "What does chat call a name or phrase that’s been locked away?", "Think of a bank vault.", "vaulted"),
}

func init() {
	for _, c := range yrg.Archive {
		if c.Question != "" && c.Answer != "" && len(c.Date) == 10 && c.Date[:4] >= "2023" && len(c.Key) > 0 {
			original := false
			for _, base := range yrg.Cards {
				if base.Key == c.Key {
					original = true
					break
				}
			}
			if !original {
				yrgDeck = append(yrgDeck, fan(c.Date[:4], c.Key, c.Question, "The answer starts with "+string([]rune(c.Answer)[0])+".", c.Answer))
			}
		}
	}
}
