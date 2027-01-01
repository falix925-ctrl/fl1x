package terminal

import (
	"fmt"
	"math"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"deepline/world"
)

type portKind int

const (
	portFill portKind = iota
	portTen
	portRepair
	portFitting
	portBoat
)

type portItem struct {
	kind  portKind
	boat  string
	label string
}

// tierNotes says which water each boat tier opens up.
var tierNotes = map[int]string{
	1: "Coastal water only.",
	2: "Can cross the open ocean.",
	3: "Can break through pack ice.",
	4: "Can cross the abyssal swell.",
}

func (m Model) portItems() []portItem {
	g := m.g
	var items []portItem
	if price := g.FuelPrice(); price > 0 {
		space := g.Boat().FuelCapacity - g.Player.Fuel
		fill := fmt.Sprintf("Fill the tank — %.0f L for %s cr", space, commas(int(math.Ceil(space*price))))
		if space < 0.5 {
			fill = sDim.Render(fmt.Sprintf("Tank is full (%.0f L)", g.Player.Fuel))
		}
		items = append(items,
			portItem{portFill, "", fill},
			portItem{portTen, "", fmt.Sprintf("Buy 10 L of fuel — %s cr", commas(int(math.Ceil(10*price))))},
		)
	}
	if g.HasService(world.ServiceShipwright) {
		label := fmt.Sprintf("Repair hull (%.0f/%.0f) — %s cr", g.Player.Hull, g.Boat().Hull, commas(g.RepairQuote()))
		if g.RepairQuote() == 0 {
			label = sDim.Render("Hull in perfect shape — nothing to repair")
		}
		items = append(items, portItem{portRepair, "", label})
		for i := range g.Content.Equipment.Fittings {
			f := &g.Content.Equipment.Fittings[i]
			lvl := g.Player.Fittings[f.ID]
			label := fmt.Sprintf("%-17s Mk %d", f.Name, lvl)
			if price, ok := g.FittingPrice(f); ok {
				next := f.Levels[lvl]
				label += fmt.Sprintf(" → Mk %d  %s — %s cr", lvl+1, sDim.Render(f.Effect(lvl+1)), commas(price))
				if g.Player.Level < next.MinLevel {
					label += " " + sBad.Render(fmt.Sprintf("needs Lv %d", next.MinLevel))
				}
			} else {
				label += "  " + sGood.Render("fully upgraded")
			}
			items = append(items, portItem{portFitting, f.ID, label})
		}
	}
	if g.HasService(world.ServiceBoats) {
		for _, b := range g.Content.Equipment.Boats {
			label := fmt.Sprintf("%-18s %s", b.Name, sDim.Render(b.StatLine()))
			items = append(items, portItem{portBoat, b.ID, label})
		}
	}
	return items
}

func (m Model) keyPort(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	items := m.portItems()
	switch k.String() {
	case "up", "w", "k":
		m.moveCursor(-1, len(items))
	case "down", "s", "j":
		m.moveCursor(1, len(items))
	case "esc", "q":
		m.go_(scrHub)
	case "enter", " ":
		if len(items) == 0 {
			return m, nil
		}
		it := items[min(m.cursor(), len(items)-1)]
		var err error
		switch it.kind {
		case portFill, portTen:
			litres := 10.0
			if it.kind == portFill {
				litres = m.g.Boat().FuelCapacity
			}
			var got float64
			var cost int
			got, cost, err = m.g.BuyFuel(litres)
			if err == nil {
				m.setFlash(fmt.Sprintf("Pumped %.0f L for %d cr.", got, cost), false)
			}
		case portRepair:
			var cost int
			cost, err = m.g.Repair()
			if err == nil {
				m.setFlash(fmt.Sprintf("Repairs done for %d cr.", cost), false)
			}
		case portFitting:
			var msg string
			msg, err = m.g.BuyFitting(it.boat)
			if err == nil {
				m.setFlash(msg, false)
			}
		case portBoat:
			var msg string
			msg, err = m.g.BuyBoat(it.boat)
			if err == nil {
				m.setFlash(msg, false)
			}
		}
		if err != nil {
			m.setFlash(err.Error(), true)
			return m, nil
		}
		m.save()
	}
	return m, nil
}

func (m Model) viewPort(w, h int) string {
	g := m.g
	r, _ := g.Here()
	items := m.portItems()
	cur := min(m.cursor(), max(0, len(items)-1))
	width := min(w, 96)
	wrap := lipgloss.NewStyle().Width(width - 4) // inside the panel's border and padding
	var rows []string                            // one per line on screen
	curRow := 0
	lastKind := portKind(-1)
	var b strings.Builder
	for i, it := range items {
		if it.kind != lastKind && (it.kind == portFill || it.kind == portRepair || it.kind == portBoat) {
			if len(rows) > 0 {
				rows = append(rows, "")
			}
			heading := map[portKind]string{portFill: "FUEL DOCK", portRepair: "SHIPWRIGHT", portBoat: "BOAT DEALER"}[it.kind]
			rows = append(rows, sDim.Render(heading))
		}
		lastKind = it.kind
		line := it.label
		if it.kind == portBoat && it.boat == g.Player.Boat {
			line += " " + sGood.Render("(yours)")
		}
		if i == cur {
			curRow = len(rows)
			line = sSel.Render("▶ ") + line
		} else {
			line = "  " + line
		}
		rows = append(rows, strings.Split(wrap.Render(line), "\n")...)
	}
	if d := m.g.Discount(); d > 0 {
		b.WriteString("\n\n" + sGood.Render(fmt.Sprintf("Your standing here earns a %.0f%% discount on fuel, repairs and fittings.", d*100)))
	}
	if len(items) > 0 && items[cur].kind == portFitting {
		f, _ := g.Content.Equipment.Fitting(items[cur].boat)
		b.WriteString("\n\n" + sText.Bold(true).Render(f.Name) + "\n" + sDim.Render(f.Description+" Fittings move with you to any new boat."))
	}
	if len(items) > 0 && items[cur].kind == portBoat {
		boat, _ := g.Content.Equipment.Boat(items[cur].boat)
		net := boat.Price - g.TradeIn()
		b.WriteString("\n\n" + sText.Bold(true).Render(boat.Name) + "\n" + sDim.Render(boat.Description) + "\n")
		b.WriteString(fmt.Sprintf("Price %s · trade-in %s · you pay %s · needs level %d",
			money(boat.Price), money(g.TradeIn()), money(max(0, net)), boat.MinLevel))
		b.WriteString("\n" + sKey.Render(tierNotes[boat.Tier]))
	}
	// The list scrolls in whatever height the details below it leave free.
	details := b.String()
	free := h - 3 // border and title
	if details != "" {
		details = wrap.Render(details)
		free -= lipgloss.Height(details) - 1 // it starts with the list's line break
	}
	start, end := window(len(rows), curRow, max(3, free))
	return panel("Harbour services — "+r.Name, strings.Join(rows[start:end], "\n")+details, width)
}
