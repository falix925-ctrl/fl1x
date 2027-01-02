package terminal

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

var smallSizes = [][2]int{{80, 24}, {100, 30}, {120, 30}}

// The course plotter's list must leave room for the selected route: its cost,
// or why it can't be sailed.
func TestPlotterSummaryStaysVisible(t *testing.T) {
	for _, size := range smallSizes {
		for _, fuel := range []float64{60, 0} { // afloat and stranded
			m := hubModel(t)
			m.w, m.h = size[0], size[1]
			for _, r := range m.content.Atlas.Regions {
				m.g.World.Discovered[r.ID] = true
			}
			for _, l := range m.content.Atlas.Chart.Landmarks {
				m.g.World.Discovered[l.ID] = true
			}
			for _, r := range m.content.Atlas.Regions {
				m.g.World.Pos, m.g.World.RegionID = r.Point(), r.ID
				m.g.Player.Fuel = fuel
				m.go_(scrNav)
				for i, d := range m.g.Destinations() {
					m.cursors[scrNav] = i
					name := fmt.Sprintf("%dx%d fuel %.0f %s to %s", size[0], size[1], fuel, r.Name, d.Name)
					view := m.View()
					if got := lipgloss.Height(view); got != m.h {
						t.Errorf("%s: view is %d lines high", name, got)
					}
					if !strings.Contains(view, "▶") {
						t.Errorf("%s: selected destination is off screen", name)
					}
					if open, closed := strings.Count(view, "╭"), strings.Count(view, "╰"); open != closed {
						t.Errorf("%s: the route summary is cut off", name)
					}
				}
			}
		}
	}
}

// Every requirement for a hunt must be readable before setting out.
func TestHuntChecklistStaysVisible(t *testing.T) {
	for _, size := range smallSizes {
		for _, region := range huntRegions(t) {
			m := hubModel(t)
			m.w, m.h = size[0], size[1]
			r, _ := m.content.Atlas.Region(region)
			m.g.World.Pos, m.g.World.RegionID = r.Point(), r.ID
			m.go_(scrHunt)
			view := ansi.Strip(m.View())
			for _, req := range m.g.HuntRequirements(m.g.HuntsHere()[0]) {
				if !strings.Contains(view, req.Text) {
					t.Errorf("%dx%d %s: %q is cut off", size[0], size[1], r.Name, req.Text)
				}
			}
			if !strings.Contains(view, "Not ready yet.") {
				t.Errorf("%dx%d %s: the verdict is cut off", size[0], size[1], r.Name)
			}
		}
	}
}

// huntRegions lists the regions that have a leviathan.
func huntRegions(t *testing.T) []string {
	var regions []string
	for _, l := range hubModel(t).content.Leviathans.Leviathans {
		regions = append(regions, l.Region)
	}
	return regions
}
