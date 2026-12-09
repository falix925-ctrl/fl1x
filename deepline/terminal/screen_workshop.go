package terminal

import (
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func (m Model) keyWorkshop(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	recipes := m.content.Workshop.Recipes
	switch k.String() {
	case "up", "w", "k":
		m.moveCursor(-1, len(recipes))
	case "down", "s", "j":
		m.moveCursor(1, len(recipes))
	case "esc", "q":
		m.go_(scrHub)
	case "enter", " ":
		r := recipes[min(m.cursor(), len(recipes)-1)]
		msg, err := m.g.Craft(r.ID)
		if err != nil {
			m.setFlash("Can't craft: "+err.Error(), true)
			return m, nil
		}
		m.setFlash(msg, false)
		m.save()
	}
	return m, nil
}

// materialsText lists the player's materials and special items.
func (m Model) materialsText() string {
	ws := m.content.Workshop
	var parts []string
	for _, mat := range append(append(ws.Materials[:0:0], ws.Materials...), ws.Items...) {
		if n := m.g.Player.Items[mat.ID]; n > 0 {
			parts = append(parts, fmt.Sprintf("%s ×%d", mat.Name, n))
		}
	}
	if len(parts) == 0 {
		return sDim.Render("none yet — epic and legendary fish yield Deep Scales and Legend Bones; hadal fish carry Abyssal Pearls")
	}
	return strings.Join(parts, sDim.Render(" · "))
}

func (m Model) viewWorkshop(w, h int) string {
	ws := m.content.Workshop
	cur := min(m.cursor(), len(ws.Recipes)-1)
	var b strings.Builder
	b.WriteString(sTitle.Render("STORES") + "  " + m.materialsText() + "\n\n")
	for i, r := range ws.Recipes {
		name := ws.Name(r.Result)
		if r.Kind == "gear" {
			name = m.gearName(r.Slot, r.Result)
		}
		ok, why := m.g.CraftStatus(r.ID)
		status := sGood.Render("ready to craft")
		if !ok {
			status = sDim.Render(why)
		}
		row := fmt.Sprintf("%-22s %8s cr  ", trunc(name, 22), commas(r.Price))
		if i == cur {
			b.WriteString(sSel.Render("▶ "+row) + status + "\n")
		} else {
			b.WriteString("  " + row + status + "\n")
		}
	}
	r := ws.Recipes[cur]
	var inputs []string
	for id, n := range r.Inputs {
		have := m.g.Player.Items[id]
		txt := fmt.Sprintf("%d × %s (have %d)", n, ws.Name(id), have)
		if have >= n {
			inputs = append(inputs, sGood.Render(txt))
		} else {
			inputs = append(inputs, sBad.Render(txt))
		}
	}
	slices.Sort(inputs)
	b.WriteString("\n" + lipgloss.NewStyle().Width(min(w, 90)-6).Foreground(colDim).Render(r.Description) + "\n")
	b.WriteString("Needs: " + strings.Join(inputs, ", ") + fmt.Sprintf(" + %s cr", commas(r.Price)))
	if r.Kind == "gear" {
		b.WriteString("\n" + sKey.Render(m.content.Equipment.StatLine(slotOf(r.Slot), r.Result)))
	}
	return panel("Workshop — "+m.g.LocationName(), b.String(), min(w, 96))
}

func (m Model) gearName(slot, id string) string {
	for _, it := range m.content.Equipment.Items(slotOf(slot)) {
		if it.ID == id {
			return it.Name
		}
	}
	return id
}
