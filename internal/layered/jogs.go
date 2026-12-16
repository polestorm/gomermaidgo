package layered

import (
	"math"
	"sort"
)

// dropJogs usuwa zbędne uskoki długich krawędzi (LAY-035). Uskok to odcinek, którego końce stoją
// w różnych miejscach w poprzek osi warstw: rysowany jest wtedy z częścią poprzeczną na własnym
// torze. Bywa zbędny, gdy krawędź mogłaby biec dalej prosto aż do następnego uskoku (albo od
// poprzedniego): wtedy punkty po jednej stronie uskoku przechodzą w oś punktów po drugiej, jeśli
// nowa prosta nie przechodzi przez pole, etykietę ani wzdłuż innej krawędzi, nie przecina więcej
// części poprzecznych niż dotąd, a następny uskok zostaje wyraźny (co najmniej u(8), LAY-002)
// i mieści się na swoim torze. Krawędź z etykietą na przesuwanym odcinku zostaje, jak jest.
func (l *layouter) dropJogs(lv *level) {
	c := &jogScene{}
	c.boxes = l.jogBoxes(lv)
	c.nodes = l.jogNodes(lv, nil)
	for _, r := range lv.routes {
		if r.labelAt != nil {
			c.labelled = append(c.labelled, r)
		}
		if r.e.label != nil {
			c.withLabel = append(c.withLabel, r)
		}
	}
	for pass := 0; pass < 2; pass++ {
		c.index(lv)
		changed := false
		for _, r := range lv.routes {
			if r.flat || r.side || r.sideIn || r.labelAt != nil {
				continue
			}
			for i := 0; i+1 < len(r.pts); i++ {
				if _, ok := r.track[i]; !ok || math.Abs(r.pts[i].x-r.pts[i+1].x) < straightTolerance {
					continue
				}
				if l.dropJog(lv, c, r, i, true) || l.dropJog(lv, c, r, i, false) {
					changed = true
				}
			}
		}
		if !changed {
			return
		}
	}
}

// maxJogTries to najwięcej prób usunięcia uskoku na poziom. Zwykłe diagramy potrzebują ich setek;
// limit dotyczy grafów z setkami krawędzi o wielu warstwach (wejścia z fuzzingu: 20–30 tysięcy prób).
const maxJogTries = 10_000

// dropJog próbuje usunąć uskok na odcinku i trasy r: forward przesuwa punkty za uskokiem (aż do
// następnego uskoku) w oś punktu przed nim, w przeciwnym razie punkty przed uskokiem w oś punktu za
// nim. Zwraca true, gdy uskok zniknął.
func (l *layouter) dropJog(lv *level, c *jogScene, r *edgeRoute, i int, forward bool) bool {
	last := len(r.pts) - 1
	var from, to, next int // przesuwane punkty from..to; next: odcinek z uskokiem, który zostaje
	var x float64
	if forward {
		from, to, x = i+1, i+1, r.pts[i].x
		for to+1 <= last && math.Abs(r.pts[to+1].x-r.pts[to].x) < straightTolerance {
			to++
		}
		next = to
	} else {
		from, to, x = i, i, r.pts[i+1].x
		for from-1 >= 0 && math.Abs(r.pts[from-1].x-r.pts[from].x) < straightTolerance {
			from--
		}
		next = from - 1
	}
	// Końce przy polach i punkty na ramkach podgrafów stoją w miejscach wybranych z innych powodów.
	if from == 0 || to == last || next < 0 || next+1 > last {
		return false
	}
	if _, ok := r.track[next]; !ok {
		return false
	}
	for k := from; k <= to; k++ {
		if l.frameCross[r.pts[k]] {
			return false
		}
	}
	other := r.pts[next+1].x // drugi koniec uskoku, który zostaje
	if !forward {
		other = r.pts[next].x
	}
	if d := math.Abs(other - x); d >= straightTolerance && d < l.u(8) {
		return false
	}
	y0, y1 := r.pts[from].y, r.pts[to].y
	if forward {
		y0, y1 = r.track[i], r.track[next]
	} else {
		y0, y1 = r.track[next], r.track[i]
	}
	if d := r.e.label; d != nil && d.y >= math.Min(r.pts[from].y, r.pts[to].y)-0.5 && d.y <= math.Max(r.pts[from].y, r.pts[to].y)+0.5 {
		return false // etykieta tej krawędzi stoi na przesuwanym odcinku
	}
	// Gęsty graf: prób są dziesiątki tysięcy. Po maxJogTries pozostałe uskoki zostają, jak są; limit
	// liczy próby, nie czas, więc wynik jest powtarzalny.
	if c.tries >= maxJogTries {
		return false
	}
	c.tries++
	if !l.runFree(c, r, x, y0, y1) {
		return false
	}
	// Próba: punkty w nowej osi, uskok bez toru. Zostaje, gdy następny uskok mieści się na swoim torze,
	// a trasa przecina nie więcej odcinków innych krawędzi niż dotąd (każde przecięcie to mostek).
	lo, hi := min(i, next), max(i, next) // odcinki, które zmieniają kształt
	before := routeCrossings(c, r, lo, hi)
	saved := make([]float64, to-from+1)
	for k := from; k <= to; k++ {
		saved[k-from], r.pts[k].x = r.pts[k].x, x
	}
	savedTrack, savedNext := r.track[i], r.track[next]
	delete(r.track, i)
	gone := math.Abs(other-x) < straightTolerance
	if gone {
		delete(r.track, next)
	}
	if (!gone && !c.fits(l, lv, r, next, savedNext)) || routeCrossings(c, r, lo, hi) > before {
		for k := from; k <= to; k++ {
			r.pts[k].x = saved[k-from]
		}
		r.track[i], r.track[next] = savedTrack, savedNext
		return false
	}
	c.update(r) // zmieniła się tylko trasa r
	return true
}

// jogScene to listy liczone raz na przebieg dropJogs: pola i etykiety (jogBoxes) oraz odcinki tras
// (runPieces), żeby sprawdzenie jednej próby nie przeglądało całego poziomu od nowa. Odcinki wzdłuż
// osi warstw są posortowane według x, części poprzeczne według y: próba przegląda tylko odcinki
// w pobliżu, bo w gęstym grafie prób i odcinków są tysiące.
type jogScene struct {
	boxes    []jogRect
	pieces   []runPiece
	along    []runPiece   // odcinki wzdłuż osi warstw według x
	across   []runPiece   // części poprzeczne według y0
	labelled []*edgeRoute // trasy z etykietą na odcinku poziomym (labelAt)
	// Dla jogCheck, które daje ten sam wynik co jogFits, ale bez przeglądania wszystkich punktów
	// warstw i map torów przy każdej próbie.
	nodes     []jogNode
	withLabel []*edgeRoute
	tries     int        // próby dropJog doprowadzone do sprawdzenia (maxJogTries)
	tracks    []trackSeg // według x0
	span      float64    // najdłuższa część pozioma w tracks (x1−x0)
	check     jogCheck
}

// fits to jogFits(lv, r, i, y) na listach policzonych w index.
func (c *jogScene) fits(l *layouter, lv *level, r *edgeRoute, i int, y float64) bool {
	// Tylko części poziome, które mogą zachodzić na odcinek w osi x (lista według x0; reset i tak
	// sprawdza każdą dokładnie).
	x0, x1 := math.Min(r.pts[i].x, r.pts[i+1].x), math.Max(r.pts[i].x, r.pts[i+1].x)
	a := sort.Search(len(c.tracks), func(k int) bool { return c.tracks[k].x0 >= x0-c.span })
	b := sort.Search(len(c.tracks), func(k int) bool { return c.tracks[k].x0 > x1 })
	if b < a {
		b = a
	}
	c.check.reset(l, lv, r, i, c.tracks[a:b], c.nodes, c.withLabel)
	return c.check.fits(y)
}

// index zbiera odcinki tras poziomu i układa je według położenia.
func (c *jogScene) index(lv *level) {
	c.pieces = runPieces(lv, c.pieces[:0])
	c.along, c.across = c.along[:0], c.across[:0]
	for _, p := range c.pieces {
		if p.cross {
			c.across = append(c.across, p)
		} else {
			c.along = append(c.along, p)
		}
	}
	c.tracks = trackSegs(lv, c.tracks)
	c.span = 0
	for _, t := range c.tracks {
		c.span = math.Max(c.span, t.x1-t.x0)
	}
	sort.Slice(c.tracks, func(a, b int) bool { return c.tracks[a].x0 < c.tracks[b].x0 })
	sort.Slice(c.along, func(a, b int) bool { return c.along[a].x < c.along[b].x })
	sort.Slice(c.across, func(a, b int) bool { return c.across[a].y0 < c.across[b].y0 })
}

// update wymienia w listach odcinki i części poziome trasy r na jej obecne, bez sortowania całości:
// w gęstym grafie udanych prób są setki, a odcinków tysiące.
func (c *jogScene) update(r *edgeRoute) {
	keep := func(ps []runPiece) []runPiece {
		out := ps[:0]
		for _, p := range ps {
			if p.r != r {
				out = append(out, p)
			}
		}
		return out
	}
	c.along, c.across = keep(c.along), keep(c.across)
	for _, p := range runPieces1(r, nil) {
		if p.cross {
			k := sort.Search(len(c.across), func(k int) bool { return c.across[k].y0 > p.y0 })
			c.across = append(c.across, runPiece{})
			copy(c.across[k+1:], c.across[k:])
			c.across[k] = p
		} else {
			k := sort.Search(len(c.along), func(k int) bool { return c.along[k].x > p.x })
			c.along = append(c.along, runPiece{})
			copy(c.along[k+1:], c.along[k:])
			c.along[k] = p
		}
	}
	tracks := c.tracks[:0]
	for _, t := range c.tracks {
		if t.r != r {
			tracks = append(tracks, t)
		}
	}
	for k, t := range r.track {
		if k+1 < len(r.pts) && !r.flat && !(k == 0 && r.side) {
			seg := trackSeg{r, t, math.Min(r.pts[k].x, r.pts[k+1].x), math.Max(r.pts[k].x, r.pts[k+1].x)}
			c.span = math.Max(c.span, seg.x1-seg.x0)
			at := sort.Search(len(tracks), func(k int) bool { return tracks[k].x0 > seg.x0 })
			tracks = append(tracks, trackSeg{})
			copy(tracks[at+1:], tracks[at:])
			tracks[at] = seg
		}
	}
	c.tracks = tracks
}

// alongIn zwraca odcinki wzdłuż osi o x ściśle między lo i hi.
func (c *jogScene) alongIn(lo, hi float64) []runPiece {
	i := sort.Search(len(c.along), func(k int) bool { return c.along[k].x > lo })
	j := sort.Search(len(c.along), func(k int) bool { return c.along[k].x >= hi })
	if j < i {
		return nil
	}
	return c.along[i:j]
}

// acrossIn zwraca części poprzeczne o y ściśle między lo i hi.
func (c *jogScene) acrossIn(lo, hi float64) []runPiece {
	i := sort.Search(len(c.across), func(k int) bool { return c.across[k].y0 > lo })
	j := sort.Search(len(c.across), func(k int) bool { return c.across[k].y0 >= hi })
	if j < i {
		return nil
	}
	return c.across[i:j]
}

// jogRect to prostokąt pola albo etykiety z zapasem u(4); owner: etykieta, której krawędź może przez
// nią przechodzić (jej własna).
type jogRect struct {
	x0, x1, y0, y1 float64
	owner          *item
}

// runPiece to odcinek trasy: wzdłuż osi warstw (cross == false: x, od y0 do y1) albo część
// poprzeczna odcinka z zakrętem (cross == true: na wysokości y0, od x0 do x1).
type runPiece struct {
	r         *edgeRoute
	cross     bool
	x, y0, y1 float64
	x0, x1    float64
}

// jogBoxes zbiera pola i etykiety w warstwach poziomu z zapasem u(4).
func (l *layouter) jogBoxes(lv *level) []jogRect {
	var out []jogRect
	m := l.u(4)
	for _, row := range lv.ranks {
		for _, it := range row {
			cx := it.x
			var owner *item
			switch {
			case it.real():
			case it.kind == kindLabel && !it.thin:
				cx += it.textShift
				owner = it
			default:
				continue
			}
			out = append(out, jogRect{cx - it.w/2 - m, cx + it.w/2 + m, it.y - it.h/2 - m, it.y + it.h/2 + m, owner})
		}
	}
	return out
}

// runPieces zbiera odcinki wszystkich tras poziomu.
func runPieces(lv *level, out []runPiece) []runPiece {
	for _, o := range lv.routes {
		out = runPieces1(o, out)
	}
	return out
}

// runPieces1 dopisuje odcinki jednej trasy.
func runPieces1(o *edgeRoute, out []runPiece) []runPiece {
	for k := 0; k+1 < len(o.pts); k++ {
		a, b := o.pts[k], o.pts[k+1]
		if t, ok := o.track[k]; ok {
			out = append(out, runPiece{r: o, x: a.x, y0: math.Min(a.y, t), y1: math.Max(a.y, t)},
				runPiece{r: o, x: b.x, y0: math.Min(t, b.y), y1: math.Max(t, b.y)},
				runPiece{r: o, cross: true, y0: t, x0: math.Min(a.x, b.x), x1: math.Max(a.x, b.x)})
		} else {
			out = append(out, runPiece{r: o, x: a.x, y0: math.Min(a.y, b.y), y1: math.Max(a.y, b.y)})
		}
	}
	return out
}

// runFree mówi, czy odcinek wzdłuż osi warstw w poprzecznym położeniu x między y0 i y1 nie
// przechodzi przez pole ani etykietę (z zapasem u(4)) i nie biegnie bliżej niż u(8) wzdłuż odcinka
// innej krawędzi.
func (l *layouter) runFree(c *jogScene, r *edgeRoute, x, y0, y1 float64) bool {
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	for _, b := range c.boxes {
		if b.owner != nil && b.owner == r.e.label {
			continue
		}
		if x > b.x0 && x < b.x1 && y1 > b.y0 && y0 < b.y1 {
			return false
		}
	}
	m, near := l.u(4), l.u(8)
	for _, p := range c.alongIn(x-near, x+near) {
		if p.r == r {
			continue
		}
		if math.Abs(p.x-x) < near && p.y1 > y0 && p.y0 < y1 {
			return false
		}
	}
	for _, o := range c.labelled {
		if o == r || o.e.label == nil {
			continue
		}
		d, q := o.e.label, *o.labelAt
		if x > q.x-d.w/2-m && x < q.x+d.w/2+m && y1 > q.y-d.h/2-m && y0 < q.y+d.h/2+m {
			return false
		}
	}
	return true
}

// routeCrossings liczy przecięcia odcinków lo..hi trasy r (w obecnym kształcie) z odcinkami innych
// krawędzi z listy: część wzdłuż osi z częścią poprzeczną i odwrotnie.
func routeCrossings(c *jogScene, r *edgeRoute, lo, hi int) int {
	own := runPieces1(&edgeRoute{pts: r.pts[lo : hi+2], track: shiftTracks(r.track, lo, hi)}, nil)
	x0, x1, y0, y1 := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for _, a := range own {
		if a.cross {
			x0, x1, y0, y1 = math.Min(x0, a.x0), math.Max(x1, a.x1), math.Min(y0, a.y0), math.Max(y1, a.y0)
		} else {
			x0, x1, y0, y1 = math.Min(x0, a.x), math.Max(x1, a.x), math.Min(y0, a.y0), math.Max(y1, a.y1)
		}
	}
	n := 0
	// Odcinek poza prostokątem obejmującym zmienione odcinki niczego nie przetnie.
	count := func(b runPiece) {
		for _, a := range own {
			if a.cross == b.cross {
				continue
			}
			v, h := a, b
			if a.cross {
				v, h = b, a
			}
			if h.y0 > v.y0 && h.y0 < v.y1 && v.x > h.x0 && v.x < h.x1 {
				n++
			}
		}
	}
	for _, b := range c.acrossIn(y0, y1) {
		if b.r != r && b.x1 > x0 && b.x0 < x1 {
			count(b)
		}
	}
	for _, b := range c.alongIn(x0, x1) {
		if b.r != r && b.y1 > y0 && b.y0 < y1 {
			count(b)
		}
	}
	return n
}

// shiftTracks zwraca tory odcinków lo..hi z numerami liczonymi od lo.
func shiftTracks(track map[int]float64, lo, hi int) map[int]float64 {
	out := map[int]float64{}
	for k := lo; k <= hi; k++ {
		if t, ok := track[k]; ok {
			out[k-lo] = t
		}
	}
	return out
}
