# 0017 Odsyłacze poza schematami blokowymi i odsyłacze z wywołania

Status: przyjęta · 2026-12-15 (prośba właściciela przekazana przez sesję AKEI, propozycja Claude'a zatwierdzona przez
właściciela)

## Kontekst

Od v0.3.0 odsyłacz pola (`click … href`, ADR 0014) działa tylko w schemacie blokowym, a ADR 0014 odłożył diagramy klas
i stanów na później. AKEI buduje przeglądarkę schematu bazy (setki tabel i kluczy obcych), w której węzeł prowadzi do
strony tabeli. Dla tabeli z sąsiadami właściwy jest diagram związków encji (kolumny, klucze, liczności), ale bez
odsyłaczy trzeba było rysować schematem blokowym. Generator diagramów musiałby też dopisywać setki wierszy `click`,
choć adres wynika wprost z nazwy tabeli.

Publiczna dokumentacja Mermaid opisuje `click` i `link` w diagramie klas, a w diagramie związków encji odsyłaczy nie ma.

## Decyzja

1. Rozbiór instrukcji `click` jest jeden dla wszystkich diagramów (`graph.ParseClick`), z regułami ADR 0014: adresy
   względne oraz `http`, `https`, `mailto`, podpowiedź i okno docelowe, wywołania funkcji pomijane, wyraźnie błędny
   odsyłacz jest błędem z numerem linii.
2. Diagram związków encji przyjmuje `click NAZWA "adres"` i `click NAZWA href "adres"`, także z nazwą w cudzysłowie
   (ER-006). To świadoma różnica wobec Mermaid, zapisana w profilu. Encja o nazwie `click` w związku albo z blokiem
   atrybutów zostaje encją.
3. Diagram klas zamiast pomijać `click` i `link` robi z nich odsyłacze (CLS-011); `callback` dalej jest pomijany.
4. W encji i klasie odsyłaczem wygląda tylko nagłówek, czyli nazwa (ADR 0015: niebieski i podkreślony, kolor autora
   zostaje); atrybuty, składowe i stereotyp nie, bo cała tabela na niebiesko byłaby nieczytelna. Klikalna jest cała
   encja albo klasa, tak jak całe pole schematu blokowego. Stereotyp klasy ma odtąd własną rolę `stereotype` (widać ją
   tylko z `WithClasses`).
5. `WithLinks(func(id string) string)` nadaje odsyłacze z wywołania wszystkim diagramom układu warstwowego
   (COM-010). Źródło zostaje czystym Mermaidem. Funkcja dostaje identyfikator pola (dla encji i klasy jej nazwę),
   pusty adres niczego nie zmienia, a adres z funkcji zastępuje odsyłacz ze źródła razem z podpowiedzią i oknem, bo
   wywołujący ma ostatnie słowo, tak jak przy innych opcjach (`WithTheme`, `WithFit`). Filtr adresów jest ten sam co
   w źródle. Podpowiedzi i okna opcja nie nadaje: na razie nikt ich nie potrzebuje, a rozszerzenie sygnatury można dodać
   osobną opcją.
6. Diagram stanów nie dostaje `click` w źródle (Mermaid go tam nie opisuje i dalej jest pomijany), ale stany dostają
   odsyłacze przez `WithLinks`.

## Skutki

- Zmieniają się parsery schematu blokowego (tylko przeniesienie kodu), diagramu związków encji i diagramu klas oraz
  rysowanie odsyłaczy w tabelach, więc zmiana potrzebuje własnej kampanii fuzzingu.
- Rysunek klasy z `click` albo `link` w źródle ma teraz odsyłacz (zmienił się wzorzec `class/003-notes-styles`).
- PDF i PNG dalej nie mają odsyłaczy (ADR 0014).
