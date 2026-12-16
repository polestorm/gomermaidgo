# 0020 Limit prób usuwania uskoków

Status: przyjęta · 2026-12-16 (decyzja Claude'a w ramach poprawki zleconej przez właściciela)

## Kontekst

Kampania fuzzingu kandydata v0.3.3 (`a7e24df`, M5 Pro, 2026-12-16) zatrzymała się w fuzzerach `pdf` i `png` na
wolnych wejściach (`08dc5457ba806341`, `ccf9b034bb6cd0cf`): jednolinijkowe schematy z listami `&`, kilkaset
krawędzi przez wiele warstw, w granicach limitów z ADR 0018. Na MacBooku Air M4 test trwał 3,8 i 4,0 s, na v0.3.2
0,7 i 0,9 s. Różnicę robiło usuwanie zbędnych uskoków (LAY-035, `dropJogs`): każda próba przeglądała wszystkie
odcinki, pola i tory rysunku, a prób było 20–30 tysięcy.

## Decyzja

1. Próby sprawdzają tylko odcinki w pobliżu: listy odcinków wzdłuż osi według x, części poprzecznych według y
   i torów według x0, aktualizowane po każdej udanej próbie tylko dla zmienionej trasy. Sprawdzenie toru używa
   `jogCheck` (ten sam wynik co `jogFits`). Wynik jest co do bajta taki sam jak wcześniej (500 wejść testowych).
2. Najwyżej 10 000 prób na poziom układu (`maxJogTries`); po nich pozostałe uskoki zostają. Limit liczy próby, nie
   czas, więc wynik jest powtarzalny.

## Konsekwencje

- Oba wejścia: 1,22 i 1,31 s (bez usuwania uskoków 0,77 i 0,99 s). Zestaw 500 wejść testowych: 52,6 → ok. 30 s
  w samym układzie.
- Zmienia się 17 z 500 wejść testowych, wszystkie to gęste grafy losowe; pliki wzorcowe, galeria i mapa grup
  tabel z sesji AKEI bez zmian. 90% gęstych grafów losowych potrzebuje mniej niż 7 700 prób.
