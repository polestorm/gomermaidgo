package mermaid

import (
	"os"
	"testing"

	"github.com/polestorm/gomermaidgo/internal/layered"
)

// Wszystkie testy pakietu (korpus, motywy, ziarna fuzzingu) sprawdzają, że pamięć podręczna miejsca
// w warstwach daje to samo co przegląd elementów warstwy (internal/layered/room.go).
func TestMain(m *testing.M) {
	layered.SetCheckRoom(true)
	os.Exit(m.Run())
}
