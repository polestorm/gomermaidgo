# 0016 Szybkość gęstych grafów: te same rysunki, szybsze sprawdzanie i szybsza kompresja PNG

Status: przyjęta · 2026-12-15 (zadanie właściciela: „przyspiesz gęste grafy i uruchom fuzzing”)

## Kontekst

Kampania na `3558825` (v0.3.1) zatrzymała fuzzery `pdf` i `png` na dwóch gęstych schematach blokowych
(`pdf/testdata/fuzz/FuzzRender/afec771c9df3264e`, `png/testdata/fuzz/FuzzRender/8ae466155dc78be5`): proces roboczy
fuzzera kończy się, gdy jedno wejście trwa ponad 10 s. Na Macu właściciela (Apple M4) pierwsze trwało 7,0 s
w teście `pdf` (dwa pełne układy: `mermaid.Check` i `pdf.Render`), drugie 3,0 s w teście `png`, z czego ok. 2 s to
kodowanie obrazu 5493 × 10834 px.

## Decyzja

1. Układ liczy to samo, szybciej; rysunki są identyczne co do bajta:
   - `dummyRoom` (miejsce punktu pośredniego w warstwie) czyta tablice położeń i brzegów warstwy zamiast elementów
     przez wskaźniki. Tablice są budowane przy rysowaniu i poprawiane przy każdej zmianie położenia, przesunięcia
     etykiety albo `thin` (`touch`). Testy pakietów `layered` i `mermaid` porównują przy każdym wywołaniu wynik
     z pełnym przeglądem warstwy (`checkRoom`), więc pominięta poprawka tablic wychodzi w testach.
   - Próby przesunięć w wyrównaniu krawędzi (`try` w `position`) trzymają położenia, `pinned` i `moved` w tablicach
     według numeru elementu zamiast map, a rozpychanie sąsiadów kończy się za skrajnym przesuniętym elementem
     warstwy, w której żadna para nie stoi za blisko (`crowded`, liczone tymi samymi nierównościami co rozpychanie).
   - `roomForLabels` przegląda listę samych pól poziomu, wybraną raz.
2. PNG jest kodowany z kompresją `BestSpeed` zamiast domyślnej: na obrazie z wejścia `png` 1,3 s zamiast 2,2 s,
   na korpusie razem z nim pliki są o 6% większe (15,0 MB zamiast 14,2 MB). Piksele się nie zmieniają.

Odrzucone: limit liczby pikseli obrazu PNG (zmienia zachowanie: duży rysunek dawałby błąd), przebudowa algorytmu
układu (inne rysunki, osobna decyzja).

## Skutki

- SVG i PDF są takie same co do bajta; PNG ma te same piksele, inne bajty.
- Pomiar (Apple M4, `go test`, 2026-12-15): `mermaid.Render` wejścia `pdf` 6,0 → 2,8 s, test `pdf` 7,0 → 3,9 s,
  test `png` 3,0 → 2,1 s. Narzędzie wiersza poleceń na wejściu `pdf` (SVG): 12,8 → 5,8 s; rysuje dwa razy, bo osobno
  szuka brakujących znaków.
- Porównanie wyniku przed zmianą i po: 500 wejść (korpus, ziarna fuzzingu, 320 losowych gęstych schematów
  blokowych z generatora o stałym ziarnie), 498 identycznych SVG, 2 wejścia z błędem składni w obu wersjach.
