# Fuzzing

Cele: `FuzzRender` w trzech pakietach. Ziarna to cały korpus `testdata/corpus`.

| Cel | Pakiet | Sprawdza |
|---|---|---|
| `FuzzRender` | `mermaid` | dowolne źródło: brak paniki; `Check` przyjmuje każde źródło, które `Render` przyjmuje; SVG jest poprawnym XML |
| `FuzzRender` | `pdf` | to samo źródło daje SVG wtedy i tylko wtedy, gdy daje PDF; PDF jest kompletny (`%%EOF`) |
| `FuzzRender` | `png` | źródło do 2000 znaków daje poprawny obraz PNG albo błąd, nigdy panikę |

Długie kampanie biegną na Synology „StormSyn” (DS224+, x86_64, 4 rdzenie Celeron J4125, ok. 10 GB RAM) przez wspólną
kolejkę `~/fuzz/queue.sh`, z `nice -n 19` i trzema workerami (jeden rdzeń zostaje dla DSM). Binarki testów są
kompilowane na Macu (`GOOS=linux GOARCH=amd64 go test -c`), a katalog zadania ma układ repozytorium: `<pakiet>/<pakiet>.test`
i `testdata/corpus`. Znalezione błędy trafiają do `<pakiet>/testdata/fuzz/FuzzRender` w katalogu zadania. Czas podajemy jako
czas zegarowy na NAS-ie, który jest wolniejszy od Maca.

## Kampanie

| Data | Commit | Host | Cele i czas | Wynik |
|---|---|---|---|---|
| 2026-11-26 (w kolejce) | 599ab96 | StormSyn | `mermaid` 8 h, `pdf` 4 h, `png` 4 h, po kolei | nie wystartowała (w katalogu zadania brak `run.log`, stan 2026-12-04) |
| 2026-12-04 | 8a3bc4f | M5 Pro | trzy cele naraz, po 4 procesy, plan 6 h każdy; 6,7 h zegarowo, 26,9 h rdzenia | trzy błędy: panika w `png`, dwa wejścia ponad 10 s w `pdf` i `mermaid` |
| 2026-12-04 (w kolejce) | 79edd61 | M5 Pro | trzy cele naraz, po 4 procesy, 6 h każdy (24 h rdzenia na cel) | czeka na koniec kampanii gohighlightgo (ok. 18:48) |
| 2026-12-04 | 79edd61 | M5 Pro | trzy cele naraz, po 4 procesy, plan 6 h każdy; 4,1 h zegarowo, 16,5 h rdzenia | trzy błędy: panika w `block` (`pdf`), pętla bez końca w podziałce `xychart` (`mermaid`), wejście ponad 10 s w `png` |
| 2026-12-04 (w kolejce) | 286d0a3 | M5 Pro | trzy cele naraz, po 4 procesy, 6 h każdy (24 h rdzenia na cel) | czwarta w kolejce, start ok. 07:40 2026-12-05 |
| 2026-12-05 | 286d0a3 | M5 Pro | trzy cele naraz, po 4 procesy, plan 6 h każdy; 6,0 h zegarowo, 32,6 h rdzenia | dwa błędy: ponad 10 s w `pdf` (setki etykiet), znak U+0008 w SVG (`mermaid`); `png` pełne 24 h rdzenia bez błędu |
| 2026-12-11 (biegnie) | ef6f02d | M6 | trzy cele naraz, po 2 procesy, 12 h każdy (24 h rdzenia na cel) | koniec ok. 05:13 2026-12-12 |
| 2026-12-11 (biegnie) | 612bd90 | M5 Pro | trzy cele naraz, po 4 procesy, 6 h każdy (24 h rdzenia na cel) | koniec ok. 02:45 2026-12-12 |
| 2026-12-11 | ef6f02d | M6 | trzy cele naraz, po 2 procesy, plan 12 h każdy; 12,0 h zegarowo, 37,2 h rdzenia | dwa błędy: ponad 10 s w `pdf` (setki etykiet) i w `mermaid` (węzeł o bardzo długiej nazwie); `png` pełne 24 h rdzenia bez błędu |
| 2026-12-11 | 612bd90 | M5 Pro | trzy cele naraz, po 4 procesy, plan 6 h każdy; 6,0 h zegarowo, 48,9 h rdzenia | błąd: ponad 10 s w `pdf` (490 etykiet); `mermaid` i `png` pełne 24 h rdzenia bez błędu |
| 2026-12-12 (w kolejce) | 3fa032c | M5 Pro | trzy cele naraz, po 4 procesy, 6 h każdy (24 h rdzenia na cel) | start ok. 14:19, koniec ok. 20:20 |
| 2026-12-12 | 3fa032c | M5 Pro | trzy cele naraz, po 4 procesy, plan 6 h każdy; 6,0 h zegarowo, 50,0 h rdzenia | błąd: ponad 10 s w `pdf` (ok. 500 etykiet); `mermaid` i `png` pełne 24 h rdzenia bez błędu |
| 2026-12-12 (biegnie) | 3a05a7a | M5 Pro | trzy cele naraz, po 4 procesy, 6 h każdy (24 h rdzenia na cel) | koniec ok. 02:20 2026-12-13; zastąpiła niezaczęte zadanie dla 4d3c892 |
| 2026-12-12 | 3a05a7a | M5 Pro | trzy cele naraz, po 4 procesy; 21 min zegarowo | wstrzymana i wycofana po zmianie kodu w 3c90d30; bez błędu, nie liczy się do wygrzewania |
| 2026-12-12 (biegnie) | 3c90d30 | M5 Pro | trzy cele naraz, po 4 procesy, 6 h każdy (24 h rdzenia na cel) | koniec ok. 02:40 2026-12-13 |
| 2026-12-12 | 3c90d30 | M5 Pro | trzy cele naraz, po 4 procesy, plan 6 h każdy; 6,0 h zegarowo, 54,3 h rdzenia | błąd: panika w `zenuml` po `return` w bloku (`mermaid`); `pdf` i `png` pełne 24 h rdzenia bez błędu |
| 2026-12-13 (biegnie) | e63f04f | M5 Pro | trzy cele naraz, po 4 procesy, 6 h każdy (24 h rdzenia na cel) | koniec ok. 17:10; kandydat do wydania v0.2.0 |
| 2026-12-13 | e63f04f | M5 Pro | trzy cele naraz, po 4 procesy, plan 6 h każdy; 6,0 h zegarowo, 48,9 h rdzenia | `mermaid` i `pdf` pełne 24 h rdzenia bez błędu; `png` po 13 min wejście ponad 10 s (bardzo gęsty graf, znane ograniczenie); wydana jako v0.2.0 decyzją właściciela |
| 2026-12-13 (biegnie) | 80f5839 | M5 Pro | trzy cele naraz, po 4 procesy, 6 h każdy (24 h rdzenia na cel) | koniec ok. 23:40; przyspieszenie układu gęstych grafów |
| 2026-12-13 | 80f5839 | M5 Pro | trzy cele naraz, po 4 procesy, 6 h każdy; 6,0 h zegarowo, 24 h rdzenia na cel | bez błędów; `png` pierwszy raz pełny plan od przyspieszenia gęstych grafów |
| 2026-12-14 | 5ef368e (gałąź click-links) | M5 Pro | trzy cele naraz, po 4 procesy, 6 h każdy; 6,0 h zegarowo, 24 h rdzenia na cel | bez błędów; odsyłacze pól (ADR 0014) |

Od 2026-12-04 kampanie, wydania i przebiegi korpusów zapisuje dziennik [test-log.md](test-log.md) (po angielsku);
ta tabela zostaje jako streszczenie.
