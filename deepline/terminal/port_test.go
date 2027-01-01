package terminal

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

// Harbour services lists more than a small terminal can show, so the list
// must scroll: the selected row and its details always stay on screen.
func TestPortSelectionStaysVisible(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {100, 30}, {120, 30}} {
		for _, rep := range []int{0, 700} { // with and without the discount line
			m := press(hubModel(t), "p")
			m.w, m.h = size[0], size[1]
			m.g.Quests.Rep[m.g.World.RegionID] = rep
			for i, it := range m.portItems() {
				name := fmt.Sprintf("%dx%d rep %d item %d", size[0], size[1], rep, i)
				view := m.View()
				if got := lipgloss.Height(view); got != m.h {
					t.Errorf("%s: view is %d lines high", name, got)
				}
				if !strings.Contains(view, "▶") {
					t.Errorf("%s: selected row is off screen", name)
				}
				if it.kind == portBoat {
					boat, _ := m.content.Equipment.Boat(it.boat)
					if !strings.Contains(view, tierNotes[boat.Tier]) {
						t.Errorf("%s: details of the %s are cut off", name, boat.Name)
					}
				}
				m = press(m, "down")
			}
		}
	}
}
