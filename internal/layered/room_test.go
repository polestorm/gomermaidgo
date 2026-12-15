package layered

import (
	"os"
	"testing"
)

// Wszystkie testy pakietu sprawdzają pamięć podręczną miejsca w warstwach (room.go).
func TestMain(m *testing.M) {
	checkRoom = true
	os.Exit(m.Run())
}
