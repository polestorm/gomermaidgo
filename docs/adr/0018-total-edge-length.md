# 0018 Limit łącznej długości krawędzi

Status: przyjęta · 2026-12-15 (rekomendacja Claude'a, wybrana przez właściciela: wariant B)

## Kontekst

Kampanie fuzzingu `3558825`, `9991366`, `f08d300` i `704310d` zatrzymały się w fuzzerze `pdf` na wejściach jednego
rodzaju: jednolinijkowy schemat blokowy (ok. 210–240 bajtów), w którym listy `A & B & …` po obu stronach krawędzi
z długą linią (`--x------------------`) dają 920–984 krawędzi po co najmniej 16 warstw, razem ok. 14 500–15 700
warstw krawędzi, między 30–35 polami. Rysunek kończy się poprawnie, ale trwa 5–8 s na MacBooku Air M4 (z PDF,
który układa rysunek dwa razy), a na obciążonej stacji ponad 10 s, po których fuzzer przerywa wejście
(`panic: deadlocked!`). Przyspieszenie z ADR 0016 nie wystarczyło: koszt układu rośnie z liczbą punktów pośrednich
krawędzi, a ta z iloczynem list i długości linii.

Istniejące limity (500 pól, 1000 krawędzi, krawędź do 64 warstw) przepuszczają takie wejście, bo każda wielkość
z osobna mieści się w granicy.

## Decyzja

1. Suma długości wszystkich krawędzi grafu w warstwach (`MinLen`, czyli 1 dla zwykłej krawędzi i więcej dla
   wydłużonej linii) jest ograniczona do 4000 (`graph.MaxTotalLength`). Przekroczenie to błąd `graph-limit` z numerem
   linii krawędzi, która przekroczyła granicę, tak jak przy pozostałych limitach grafu (FLOW-011).
2. Granica leży daleko od diagramów pisanych przez ludzi i od generowanych schematów baz: graf z 1000 krawędzi (limit
   liczby krawędzi) mieści się w niej, dopóki krawędzie mają średnio do 4 warstw. Na 500 wejściach porównania
   (korpus, galeria, ziarna fuzzingu, 320 losowych gęstych schematów) limit zatrzymuje jedno, samo będące ziarnem
   fuzzingu tego rodzaju.
3. Liczy się długość minimalna ze źródła, nie liczba warstw po rozmieszczeniu: granica jest znana po rozbiorze, więc
   błąd przychodzi od razu i nie zależy od układu.

## Skutki

- Pięć znanych wolnych wejść z fuzzingu kończy się błędem w milisekundach; testy pakietów `pdf` i `png` znów są
  szybkie.
- Najcięższy dopuszczony graf tego rodzaju (ok. 4000 warstw krawędzi) układa się szacunkowo ok. 2 s na M4.
- Zmiana dotyka kodu biblioteki, więc wydanie potrzebuje nowej kampanii fuzzingu.
