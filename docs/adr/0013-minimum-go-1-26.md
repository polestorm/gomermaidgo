# 0013 Najniższa wersja Go: 1.26

Status: przyjęta · 2026-12-02 (decyzja właściciela z 2026-11-27 dla całej rodziny go*go)

## Kontekst

Moduł deklarował `go 1.22`, a CI testował na `["1.22", "stable"]` z akcjami `actions/checkout@v4`
i `actions/setup-go@v5`, które biegną na Node.js 20. Rodzina go*go przechodzi na jedną najniższą wersję Go, żeby
repozytoria wyglądały tak samo, a CI nie utrzymywało starych wersji kompilatora. Żaden wcześniejszy ADR tego projektu
nie ustalał wersji Go; 1.22 wynikało tylko z `go.mod`.

## Decyzja

1. `go.mod` ma `go 1.26`; starszych wersji Go nie wspieramy. Projekt ma jeden moduł (`cmd/` i `tools/` są jego
   pakietami), więc zmiana dotyczy jednego pliku.
2. CI testuje na `["1.26", "stable"]` i używa akcji na Node.js 24: `actions/checkout@v7`, `actions/setup-go@v7`.
3. README i `docs/usage.md` podają „Requires Go 1.26”.

## Skutki

- Wydane wersje v0.1.0 i v0.1.1 (`go 1.22`) zostają, jak są, i służą użytkownikom starszego Go; tagów nie przesuwamy.
  Pierwsze wydanie wymagające Go 1.26 to następna wersja.
- Zmiana `go.mod` nie dotyka kodu biblioteki, więc nie zeruje licznika fuzzingu na kandydacie do wydania; trwająca
  kampania biegnie dalej.
- Kod może odtąd korzystać z biblioteki standardowej i składni Go 1.23–1.26 (np. iteratory `range func`).
