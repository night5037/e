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
