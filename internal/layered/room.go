package layered

// Pamięć podręczna miejsca w warstwach dla dummyRoom. Funkcja jest wołana dla każdego punktu
// pośredniego przy każdym prostowaniu krawędzi (kilka przebiegów w kilku rundach), a w gęstym grafie
// warstwa ma setki elementów: przeglądanie wskaźników do elementów zajmowało większość czasu.
// Tutaj każda warstwa ma tablice położeń i brzegów, poprawiane przez touch przy każdej zmianie
// położenia, szerokości wyłączonej (thin) albo przesunięcia etykiety w czasie rysowania. Wynik
// jest ten sam co przy przeglądaniu elementów; testy sprawdzają to przy każdym wywołaniu (checkRoom).

// roomRow to jedna warstwa: elementy w kolejności warstwy, ich położenia i brzegi z odstępem.
type roomRow struct {
	items       []*item
	x           []float64
	right, left []float64 // brzeg prawy i lewy elementu z odstępem od punktu pośredniego
}

// roomAt to miejsce elementu w pamięci podręcznej.
type roomAt struct {
	row *roomRow
	k   int
}

// checkRoom włączają testy: każde wywołanie dummyRoom porównuje wtedy wynik z pełnym przeglądem.
var checkRoom bool

// roomRows zwraca warstwy poziomu w pamięci podręcznej, budując je przy pierwszym użyciu.
func (l *layouter) roomRows(lv *level) []roomRow {
	if rows, ok := l.rooms[lv]; ok {
		return rows
	}
	if l.rooms == nil {
		l.rooms, l.roomOf = map[*level][]roomRow{}, map[*item]roomAt{}
	}
	rows := make([]roomRow, len(lv.ranks))
	for r, row := range lv.ranks {
		rr := &rows[r]
		rr.items = row
		rr.x = make([]float64, len(row))
		rr.right = make([]float64, len(row))
		rr.left = make([]float64, len(row))
		for k, it := range row {
			l.roomOf[it] = roomAt{rr, k}
			l.roomFill(rr, k)
		}
	}
	l.rooms[lv] = rows
	return rows
}

// roomFill liczy wpis k warstwy rr z bieżących pól elementu.
func (l *layouter) roomFill(rr *roomRow, k int) {
	o := rr.items[k]
	w := o.w
	if o.thin {
		w = l.u(8)
	}
	gap := l.u(8)
	if o.kind == kindDummy {
		gap = l.u(10)
	}
	rr.x[k] = o.x
	rr.right[k] = o.x + o.textShift + w/2 + gap
	rr.left[k] = o.x + o.textShift - w/2 - gap
}

// touch poprawia wpis elementu po zmianie jego położenia, przesunięcia etykiety albo thin.
func (l *layouter) touch(it *item) {
	if at, ok := l.roomOf[it]; ok {
		l.roomFill(at.row, at.k)
	}
}

// SetCheckRoom włącza albo wyłącza sprawdzanie pamięci podręcznej (checkRoom); tylko dla testów.
func SetCheckRoom(on bool) { checkRoom = on }
