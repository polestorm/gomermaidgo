# gomermaidgo — instrukcje dla Claude Code

Projekt: renderer diagramów zapisanych składnią Mermaid do SVG w czystym Go. Cele: zero zależności poza biblioteką
standardową, bez JS, wynik powtarzalny co do bajta, SVG z samych elementów podstawowych (rysuje go `gopdfgo`),
mały kod, który da się przeczytać i zwalidować. Projekt jest agnostyczny wobec odbiorców.

Zacznij od `README.md` (pakiet główny to `mermaid/`), potem `docs/roadmap.md`, `docs/profile.md` i `docs/provenance.md`.

Zasady:
- **reguły wspólne rodziny go*go** są w globalnym `~/.claude/CLAUDE.md` (sekcja „Układ repozytoriów go*go”
  oraz sekcje o atrybucji commitów, tagach, języku kodu, porównaniach i fuzzingu) i nie są tu powtarzane; ten
  plik podaje tylko to, co własne dla projektu, oraz odstępstwa, które mają pierwszeństwo;
- **czysty rodowód** (`docs/provenance.md`): piszemy ze specyfikacji i publikacji. Nie czytaj, nie kopiuj i nie przenoś
  kodu innych rendererów Mermaid ani bibliotek układu grafów (mermaid, dagre, ELK, mmdg, go-mermaid, mermaid-rs-renderer,
  merman, D2, Graphviz). Wolno czytać publiczną dokumentację składni i uruchamiać cudze renderery jako czarną skrzynkę,
  żeby porównać wynik;
- **zero zależności**: `go.mod` nie ma sekcji `require`; narzędzia porównawcze wywołują cudze programy przez proces;
- publiczne API to pakiety `mermaid/`, `markdown/`, `pdf/`, `png/`; po angielsku są też galeria `docs/gallery/`,
  `docs/usage.md` (przedłużenie README) i `docs/profile.md` (obsługiwana składnia); obrazki galerii odtwarza
  `go run ./tools/gallery` (po zmianie wyglądu warto je odtworzyć);
- wzorcem są normy (SVG W3C, OpenType) i dokumentacja składni Mermaid, nie zachowanie innych rendererów;
- każdy obsługiwany element składni ma wymaganie w `requirements/`, plik w `testdata/corpus/` z linią `%% REQ:` i wpis
  w `docs/profile.md`; element nieobsługiwany daje błąd z numerem linii;
- pliki wzorcowe `testdata/golden/` zmieniamy przez `go test ./mermaid -update` i oglądamy różnicę przed commitem;
- wygląd jest własny i stały: nie odtwarzamy motywów Mermaid ani wyniku co do piksela; celem jest rysunek czytelny
  i przewidywalny;
- porównania z innymi programami (ADR 0010): narzędzie `tools/bench`, manifest `testdata/wild/sources.tsv`
  z `tools/wildcorpus`, surowy wynik w `docs/benchmarks/`, opis w `docs/benchmarks.md`;
- commit i push do `origin` (`polestorm/gomermaidgo`) po każdej zakończonej rundzie pracy, bez pytania
  (decyzja użytkownika z 2026-11-21).
