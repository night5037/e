# RageGPT local assistant

## Choosing an answer model

The simulator uses reviewed cards. An exact key lookup scored 7/10 and
ranked word matching scored 10/10 on the small synthetic fixture in
internal/retrieval/search_test.go. Both models returned silence for unknown
dates and names. The ranked model also handled questions and word groups.

On one Linux amd64 Xeon run with three topics, the exact miss took 16 ns
and the ranked hit took 1.38 µs per lookup. These are CPU microbenchmarks
for one query, not end-to-end latency or a production quality estimate.
Both run in-process with zero provider fees and no prompt transmission.
The extra CPU time buys better recall on this fixture. Neither model can
answer outside its corpus. No generative model was benchmarked or enabled.

Reproduce with `go test -v -bench=. ./internal/retrieval`.

## Using the preview

- Try ~loresearch term, ~pit, ~era 2023 or ~timeline flight. Open the evidence with ~source followed by a key. ~thisday uses your profile date unless you pass MM-DD. It checks video uploads only.
- Type ~optin ai as the selected test profile. Then try @RageGPT what does YRG mean? and @RageGPT source? Direct mentions must start the message. Messages in other chats are never read.
- ~ask searches reviewed YRG cards. ~gpt and ~explain also handle five chat terms and simple arithmetic. ~factcheck compares specific claims to reviewed wording. Missing evidence does not establish that a claim is false.
- ~rewrite shortens familiar English phrases. ~summarize selects sentences from text you provide. Check the result before sharing. Input checks catch some common credential patterns and links. Never enter private data. Both profiles share the visible transcript.
- ~summarize recent lists up to six of your own reviewed topic keys from the previous ten minutes. Expired topics are discarded on the next context read or write. No chat logs or prompt text enter this memory. ~optout ai, ~optout all, profile deletion or restart clear it. The visible transcript and prior downloads are separate.
- ~catchup reads the latest indexed broadcast from the stream history snapshot. ~catchup 15 restricts it to the last 15 minutes. No chat or title text enters the recap.
- Each profile gets 12 assistant requests per rolling minute. Excess mentions stay silent. Requests cannot run shell commands, invoke tools, call AI providers or refresh sources. Use the dashboard separately to refresh stream history.
