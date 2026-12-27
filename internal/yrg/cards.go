// Package yrg holds reviewed public references for the local YRG archive.
package yrg

// Card dates refer to the specific milestone or publication described in Text.
// Empty means undated. A year alone carries no claim about month or day.
type Card struct {
	Key, Date, Tags, Text, URL, Question, Answer string
}

const (
	interview = "https://www.gq.com/video/watch/first-million-how-yourrage-spent-his-first-million"
	signing   = "https://www.prnewswire.com/news-releases/faze-clan-signs-streamer--content-creator-yourrage-as-newest-official-member-301900168.html"
	emotes    = "https://stats.streamelements.com/c/yourragegaming"
	video     = "https://www.youtube.com/watch?v="
)

var Cards = []Card{
	{"yrg", "", "term community name meaning gang acronym family", "YRG stands for YourRAGE Gang. In his GQ interview, Rage compared his community to a family.", interview, "What does YRG stand for according to Rage?", "YourRAGE Gang"},
	{"gyatt", "2021", "term slang gyat origin invented reaction", "Gyatt can express surprise or admiration. Rage and chat helped popularize it by 2021. Earlier spellings exist, so the original coiner is uncertain.", "https://www.dictionary.com/culture/slang/gyatt", "Which reaction word also has the spelling gyat?", "gyatt"},
	{"yourra1YRG", "", "term emote twitch streamelements", "StreamElements lists yourra1YRG among YourRAGE's Twitch emotes. Keep the final three letters uppercase.", emotes, "Which Twitch emote on Rage's channel ends in YRG and starts with yourra1?", "yourra1YRG"},
	{"yourra1Huh", "", "term emote twitch streamelements huh", "StreamElements lists yourra1Huh among YourRAGE's Twitch emotes. Only the first H is uppercase.", emotes, "Which emote on Rage's channel combines yourra1 and Huh?", "yourra1Huh"},
	{"flight", "2017-12-17", "flightreacts 1v1 ki cassanova reaction", "An early YourRAGE upload covered FlightReacts watching Ki Cassanova's reaction to a 1v1.", video + "57bPpVDa8-4", "Whose reaction did Flight watch in the December 2017 1v1 upload?", "Ki Cassanova"},
	{"fortnite", "2018-01-11", "collab xxxtentacion imdontai dontai gaming", "A January 2018 YourRAGE upload shows Fortnite with XXXTentacion and ImDontai.", video + "_frTAu11j2M", "Which game did Rage play with XXXTentacion and ImDontai in a January 2018 upload?", "Fortnite"},
	{"album", "2020-08-29", "flight flightreacts reaction review", "YourRAGE posted a reaction and review of FlightReacts' new album in August 2020.", video + "BThAGNJsR-8", "Whose album did Rage review in his August 29, 2020 upload?", "FlightReacts"},
	{"facecam", "2022-07-27", "face reveal camera twitch million special", "Rage uploaded his first facecam stream special celebrating one million on Twitch. July 27 is the upload date. The stream itself may have been earlier.", video + "-JEUbY3ICO4", "Which platform's million milestone did the facecam special celebrate?", "Twitch"},
	{"chain", "2022", "jewelry silky face reveal gq", "Rage told GQ he got his YRG chain after the face reveal in 2022. He credited Silky with getting the group into jewelry.", interview, "Who got the group into jewelry, according to Rage's GQ interview?", "Silky"},
	{"gta", "2023-02-07", "rp gaming roleplay", "YourRAGE posted the first episode of a return to GTA RP in February 2023.", video + "tZwVWZohpuI", "Which roleplay game did Rage return to in the February 7, 2023 upload?", "GTA RP"},
	{"faze", "2023-08-14", "collab clan signing joined kaysan ronaldo announcement", "FaZe Clan announced YourRAGE's signing. Kaysan and Ronaldo appeared in the sci-fi announcement video.", signing, "Which organization announced Rage's signing in August 2023?", "FaZe Clan"},
	{"kick", "2023-08-14", "faze twitch platform switch move", "Alongside the FaZe news, Rage announced a move from Twitch to Kick as his main streaming platform at the time.", signing, "Which platform did Rage announce as his new streaming home alongside his FaZe signing?", "Kick"},
	{"collabs", "2023-08-14", "collab kai cenat duke dennis fanum ski mask kaysan faze", "FaZe's announcement named Kai Cenat, Duke Dennis, Fanum and Ski Mask the Slump God as collaborators. Kaysan said he and Rage grew close through Kai.", signing, "Who helped Kaysan and Rage grow close, according to Kaysan?", "Kai Cenat"},
	{"elden", "2024-05-09", "kai cenat ring marathon morerage trailer reaction", "A MoreRAGE upload about Kai Cenat linked to the Elden Ring marathon trailer.", video + "kiwMm-Amofs", "Which game's marathon trailer did MoreRAGE link in the May 9, 2024 Kai upload?", "Elden Ring"},
	{"awards", "2025-10-26", "streamer nominations voting", "YourRAGE shared his picks for the 2025 Streamer Awards nominations in an October upload.", video + "uXtpCts6Brc", "Which awards did Rage share his nomination picks for in October 2025?", "Streamer Awards"},
	{"pits", "2026-06-03", "pit dog dogs pitbull pitbulls feeding asmr", "Rage posted an ASMR video feeding his pit bulls. The title alone doesn't establish their names or exact weights.", video + "gRaNoJR2_0w", "What audio format did Rage highlight in his June 2026 dog feeding video?", "ASMR"},
}
