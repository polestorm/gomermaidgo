# 0019 Układ zwarty

Status: przyjęta · 2026-12-16 (propozycja Claude'a, przyjęta przez właściciela: „ok”)

## Kontekst

Duże schematy LR (np. mapa kilkunastu grup tabel z kilkudziesięcioma krawędziami z etykietami) są szerokie: odstępy
między warstwami (44 px, z torami skrętów co 14 px) zajmują więcej miejsca niż same pola. Użytkownik przeglądarki
schematów chciał zobaczyć więcej szczegółów na jednym ekranie, ale jako opcję, bo obecny rysunek też jest dobry.

## Decyzja

1. Opcja `WithCompact(bool)`, linia `%% layout: compact` / `nocompact` i flaga `-compact on|off`; opcja ma
   pierwszeństwo przed źródłem, jak przy pozostałych liniach `%% layout:`. Domyślnie wyłączona.
2. Układ zwarty zmienia tylko odstępy między warstwami w `position` (odstępy warstw): zwykły 44 → 26 px, obok warstwy bez pól (etykiety,
   punkty pośrednie) 30 → 18, ze skrętami 34 → 22 (42 → 28 przy przecięciu), każdy następny tor 14 → 8, a przy wielu
   skrętach 10 → 6 na skręt. Tory w `assignTracks` dzielą odstęp jak dotąd, więc same się zagęszczają.
3. Pola, napisy, odstępy pól w warstwie i zapasy przy grotach i znacznikach liczności zostają. Reguły wyglądu
   (testy na całym korpusie) obowiązują także w układzie zwartym: `corpusScenes` układa każdy plik również zwarcie
   (TB i LR).

## Konsekwencje

- Bez opcji wynik jest taki sam co do bajta (pliki wzorcowe bez zmian).
- Mapa grup tabel z sesji AKEI (15 pól, 37 krawędzi z etykietami, LR): 3024 → 2388 px szerokości (−21%), wysokość bez
  zmian. Przykład z korpusu (`flowchart/038-compact.mmd`): 1014 → 888 px (−12%).
- Dalsze zwężenie dałyby etykiety na liniach zamiast we własnych warstwach; to osobna decyzja, gdy będzie potrzebna.
