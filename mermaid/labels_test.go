package mermaid

import "testing"

// labelRoundsSource to diagram ER, w którym etykieta stała na odcinku poziomym w pierwszej rundzie
// rozmieszczania etykiet, a po ponownym prostowaniu krawędzi straciła odcinek i stawała na linii
// pionowej, na polu sąsiedniej encji (zgłoszenie z 2026-12-12; nazwy zamienione na litery tej samej
// szerokości, żeby układ się nie zmienił).
const labelRoundsSource = `
erDiagram
    XuhmjufkAjnw ||--o{ ZreCeo : "XuhIR+Zka"
    XuhmjufkAjnw ||--o{ AefCeo : "XuhIR+Zka"
    XuhmjufkAjnw ||--o{ RnxrnfkCeo : "XuhmjufIh+Zka"
    XuhmjufkAjnw ||--o{ PqxFeajyk : "XuhmjufIR+Zka"
    Vuqfrepnqvj ||--o| XuhmjufkAjnw : "ruswjqjęvjn"
    XrevVuh ||--o| XuhmjufkAjnw : "ruswjqjęvjn"

    ZreCeo ||--o{ ZreSinm : ZrS_ZrCIh
    ZreCeo ||--o{ ZreAef : ZrA_ZrCIR
    ZreSinm }o--|| Zuwerk : ZrS_ZwrIh
    Zuwerk ||--o{ ZwrIiuyvj : ZwI_ZwrIh
    Meoeskqk ||--o{ ZwrIiuyvj : ZwI_MeoIh
    ZreCeo }o--|| RuxRntjqjvln : ZrC_RRtIh
    ZreCeo }o--o| Meoeskqk : ZrC_MeoRuvIh

    RnxrnfkCeo ||--o{ RnxrnfkSinm : RnS_RnCIh
    RnxrnfkSinm }o--o| Vuqfe : xuqfu
    RnxrnfkCeo }o..o{ ZreCeo : "RnC_Fruhiu+Ruxdmnqf (xuqwnqvle)"

    PqxDeaurfk ||--o{ PqxFeajyk : PFa_PDaIR
    PqxDevpdqxj ||--o{ PqxFeajyk : PFa_PDeIR
    PqxFeajyk }o..o{ VyjDusrevpdqxj : "rusijvsnqje"

    LjyfkXiev ||--o{ Wkaiefk : WXL_LaiIh
    Wkaiefk ||--o{ WkaSinmnqfk : WXS_WaiIh
    XrevVuh ||--o{ Wkaiefk : WXL_XreIh
    XrevVuh ||--o{ XrevSfefk : XDS_XreIh

    Vefnourjn ||--o{ ZreCeo : "qe wjęxysuśvj huxdmnqfów"
`

// REQ: LAY-031
// Etykieta krawędzi, która nie znalazła miejsca na odcinku poziomym, dostaje miejsce w swojej
// warstwie i nie zachodzi na żadne pole.
func TestEdgeLabelsClearOfNodes(t *testing.T) {
	sc, _, err := build(labelRoundsSource, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, lb := range sc.Items {
		if lb.Role != "edge-label-background" {
			continue
		}
		a := lb.Bounds()
		for _, n := range sc.Items {
			if n.Role != "node" {
				continue
			}
			if b := n.Bounds(); a.X0 < b.X1 && b.X0 < a.X1 && a.Y0 < b.Y1 && b.Y0 < a.Y1 {
				t.Errorf("an edge label at (%.0f, %.0f) overlaps a node", (a.X0+a.X1)/2, (a.Y0+a.Y1)/2)
			}
		}
	}
}
