# 0014 Odsyłacze pól (`click … href`)

Status: przyjęta · 2026-12-13 (zadanie właściciela przekazane przez sesję GoPeek2Go); 2026-12-14 właściciel zostawił kształt API do decyzji Claude'a, wydane w v0.3.0

## Kontekst

Do v0.2.0 instrukcja `click` była przyjmowana i pomijana: rysunek był statyczny i SVG nie miało żadnego `<a>`.
GoPeek2Go pokazuje dokumenty Markdown w WKWebView, gdzie odsyłacze między plikami działają; właściciel chce, żeby
działały też pola diagramów. Składnia Mermaid (publiczna dokumentacja) zna odsyłacz (`click A "adres"`,
`click A href "adres"`, z podpowiedzią i oknem docelowym) oraz wywołanie funkcji strony (`click A f`,
`click A call f()`).

## Decyzja

1. Na początek schematy blokowe (FLOW-031); diagramy klas i stanów później, osobną zmianą.
2. Odsyłacz jest zawsze włączony, bez opcji: rysunek bez `click` jest taki sam co do bajta, a autor, który zapisał
   `click … href`, chce odsyłacza. Wyłączenie można dodać opcją, gdy pojawi się potrzeba.
3. W SVG odsyłacz to `<a xlink:href="…" target="…">` z podpowiedzią w `<title>` i przezroczystym prostokątem
   pola (`fill="#000" fill-opacity="0"`) na końcu dokumentu, nad całym rysunkiem. Kształt i podpis pola leżą
   w różnych warstwach malowania, więc objęcie ich jednym `<a>` wymagałoby zmiany kolejności rysowania; prostokąt
   daje jeden obszar do kliknięcia na pole i nie zmienia reszty pliku. Adres stoi w `xlink:href`, bo plik
   deklaruje SVG 1.1; przestrzeń nazw xlink pojawia się tylko w rysunku z odsyłaczem. Prostokąt obejmuje całe pole,
   więc przy rombie i kole klika też narożnik.
4. Przechodzą adresy względne i schematy `http`, `https`, `mailto`. Inne schematy (`javascript:`, `data:`,
   `file:` …) i adresy ze znakiem sterującym albo białym znakiem na brzegu są pomijane bez błędu, jak w trybie
   bezpieczeństwa Mermaid. Wywołania funkcji dalej są pomijane: nic nie uruchamia skryptów. Wyraźnie błędny
   odsyłacz (niedomknięty cudzysłów, nieznane okno, tekst za odsyłaczem) jest błędem z numerem linii.
5. PDF i PNG z pakietów `pdf` i `png` nie mają odsyłaczy. Adnotacje odsyłaczy w PDF to pytanie otwarte.

## Skutki

- Zmienia się parser schematu blokowego i wynik SVG, więc zmiana potrzebuje własnej kampanii fuzzingu.
- Sprawdzenie poprawności SVG w testach dopuszcza `<a>` z `xlink:href` i `target` oraz `xmlns:xlink` na `<svg>`.
- Odsyłacz działa, gdy SVG jest osadzone w stronie (wprost albo przez `<object>`); w `<img>` przeglądarki go nie
  obsługują.
