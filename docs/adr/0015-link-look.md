# 0015 Wygląd podpisów pól z odsyłaczami

Status: przyjęta · 2026-12-14 (pytanie właściciela, rekomendacja Claude'a zatwierdzona przez właściciela)

## Kontekst

W v0.3.0 pole z odsyłaczem (ADR 0014) wyglądało jak każde inne: odsyłacz zdradzał dopiero kursor nad polem, a na
ekranie dotykowym nic.

## Decyzja

1. Podpis pola z odsyłaczem jest w SVG niebieski i podkreślony, jak odsyłacz w tekście. Ramka i wypełnienie zostają,
   bo ich kolory często coś znaczą.
2. Kolor tekstu nadany przez autora ma pierwszeństwo; zostaje też kolor podpisu na wypełnieniu, na którym niebieski
   miałby kontrast poniżej 4,5 (próg WCAG AA). Wtedy odsyłacz oznacza samo podkreślenie.
3. Podkreślenie to element `<line>`, nie `text-decoration`: rysuje je każdy program czytający podstawowe SVG i biegnie
   bez przerw pod wierszem złożonym z kilku napisów (wyróżnienia, emoji).
4. PDF i PNG nie mają odsyłaczy, więc nie mają też ich wyglądu.

Odrzucone: samo podkreślenie (łatwo wziąć je za wyróżnienie) oraz ikona odsyłacza (poszerza pola, więc zmienia układ,
i zwykle oznacza adres zewnętrzny).

## Skutki

- Rysunki bez odsyłaczy są takie same co do bajta.
- SVG wczytane przez `<img>` pokazuje wygląd odsyłacza, choć odsyłacz tam nie działa: przy rysowaniu nie wiadomo, jak
  plik zostanie osadzony.
