package terminal

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"deepline/world"
)

type hubAction int

const (
	actFish hubAction = iota
	actNav
	actLog
	actHunt
	actWorkshop
	actHold
	actShop
	actPort
	actEquip
	actBestiary
	actSleep
	actSave
	actQuit
)

type hubItem struct {
	label string
	act   hubAction
}

// hubItems lists only what can actually be done at the current location.
func (m Model) hubItems() []hubItem {
	g := m.g
	var items []hubItem
	if len(g.Spots()) > 0 {
		label := "Go fishing"
		if _, here := g.Here(); !here {
			label = "Fish the open water"
		}
		items = append(items, hubItem{label, actFish})
	}
	items = append(items, hubItem{"Navigate", actNav})
	if g.HasService(world.ServiceMarket) {
		items = append(items, hubItem{"Notice board & logbook", actLog})
	} else {
		items = append(items, hubItem{"Logbook", actLog})
	}
	if g.HasService(world.ServiceMarket) {
		items = append(items, hubItem{"Fish hold & market", actHold})
	} else {
		items = append(items, hubItem{"Fish hold", actHold})
	}
	if len(g.HuntsHere()) > 0 {
		items = append(items, hubItem{"Hunt the leviathan", actHunt})
	}
	if g.HasService(world.ServiceTackle) {
		items = append(items, hubItem{"Tackle shop", actShop})
	}
	if g.HasService(world.ServiceWorkshop) {
		items = append(items, hubItem{"Workshop", actWorkshop})
	}
	if g.HasService(world.ServiceFuel) || g.HasService(world.ServiceShipwright) || g.HasService(world.ServiceBoats) {
		items = append(items, hubItem{"Harbour services", actPort})
	}
	return append(items,
		hubItem{"Equipment", actEquip},
		hubItem{"Bestiary", actBestiary},
		hubItem{"Sleep aboard until dawn", actSleep},
		hubItem{"Save game", actSave},
		hubItem{"Save & quit", actQuit},
	)
}

func (m Model) hasAction(a hubAction) bool {
	for _, it := range m.hubItems() {
		if it.act == a {
			return true
		}
	}
	return false
}

func (m Model) keyHub(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	items := m.hubItems()
	m.clampCursor(len(items))
	shortcuts := map[string]hubAction{"f": actFish, "n": actNav, "l": actLog, "h": actHold, "t": actShop, "p": actPort, "e": actEquip, "b": actBestiary, "q": actQuit, "esc": actQuit}
	switch k.String() {
	case "up", "w", "k":
		m.moveCursor(-1, len(items))
	case "down", "s", "j":
		m.moveCursor(1, len(items))
	case "enter", " ":
		return m.hubDo(items[m.cursor()].act)
	default:
		if a, ok := shortcuts[k.String()]; ok {
			if !m.hasAction(a) {
				m.setFlash("That isn't available here.", true)
				return m, nil
			}
			return m.hubDo(a)
		}
	}
	return m, nil
}

func (m Model) hubDo(a hubAction) (tea.Model, tea.Cmd) {
	switch a {
	case actFish:
		m.cursors[scrSpot] = 0
		m.go_(scrSpot)
	case actNav:
		m.go_(scrNav)
	case actLog:
		m.go_(scrLog)
	case actHunt:
		m.cursors[scrHunt] = 0
		m.go_(scrHunt)
	case actWorkshop:
		m.go_(scrWorkshop)
	case actHold:
		m.go_(scrHold)
	case actShop:
		m.go_(scrShop)
	case actPort:
		m.go_(scrPort)
	case actEquip:
		m.go_(scrEquip)
	case actBestiary:
		m.go_(scrBestiary)
	case actSleep:
		m.g.Sleep()
		m.save()
		m.setFlash("You wake rested at 06:00. Progress saved.", false)
	case actSave:
		m.save()
		if m.flash == "" {
			m.setFlash("Game saved to "+m.savePath, false)
		}
	case actQuit:
		m.save()
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) viewHub(w, h int) string {
	items := m.hubItems()
	labels := make([]string, len(items))
	for i, it := range items {
		labels[i] = it.label
	}
	menu := panel("Captain's console", menuList(labels, min(m.cursor(), len(items)-1)), 30)

	var chart string
	if r, here := m.g.Here(); here && len(r.Map) > 0 {
		chart = panel("Chart — "+r.Name, renderMap(r, ""), lipgloss.Width(r.Map[0])+4)
	} else {
		chart = panel("Open water", m.atSeaSummary(), 46)
	}

	var top string
	if w >= lipgloss.Width(menu)+lipgloss.Width(chart)+1 {
		top = lipgloss.JoinHorizontal(lipgloss.Top, menu, " ", chart)
	} else if h >= lipgloss.Height(menu)+lipgloss.Height(chart)+3 {
		top = lipgloss.JoinVertical(lipgloss.Left, menu, chart)
	} else {
		top = menu
	}
	logH := h - lipgloss.Height(top) - 3
	if logH < 1 {
		return top
	}
	return lipgloss.JoinVertical(lipgloss.Left, top, panel("Ship's log", m.logLines(logH, w-4), w))
}

func (m Model) atSeaSummary() string {
	g := m.g
	chart := g.Content.Atlas.Chart
	ter := chart.TerrainAt(g.World.Pos)
	lines := []string{sText.Render(ter.Name)}
	if ter.Spot != nil {
		lines = append(lines, sDim.Render("No port here, but you can fish the "+ter.Spot.Name+"."), "")
	} else {
		lines = append(lines, sDim.Render("No port here."), "")
	}
	if cur, ok := chart.CurrentAt(g.World.Pos); ok {
		lines = append(lines, sText.Render("Current: ")+sDim.Render(cur.Name+" → "+cur.Heading()))
	}
	nearest := g.Content.Atlas.Nearest(g.World.Pos)
	if g.World.Discovered[nearest.ID] {
		_, dir := world.Bearing(g.World.Pos, nearest.Point())
		lines = append(lines, sText.Render("Nearest ground: ")+sDim.Render(nearest.Name+" to the "+dir))
	}
	if g.Stranded() {
		lines = append(lines, "", sBad.Render("Out of fuel! Open Navigate and radio for a tow."))
	}
	return strings.Join(lines, "\n")
}

// logLines returns the newest log entries that fit in n wrapped lines.
func (m Model) logLines(n, width int) string {
	var out []string
	used := 0
	for i := len(m.g.Log) - 1; i >= 0 && used < n; i-- {
		st := sDim
		if i == len(m.g.Log)-1 {
			st = sText
		}
		line := lipgloss.NewStyle().Width(max(10, width)).Render("• " + m.g.Log[i])
		hgt := lipgloss.Height(line)
		if used+hgt > n {
			break
		}
		used += hgt
		out = append([]string{st.Render(line)}, out...)
	}
	return strings.Join(out, "\n")
}

// renderMap colours a region's local ASCII chart. highlight is a spot marker
// to emphasise (e.g. the selected fishing spot).
func renderMap(r *world.Region, highlight string) string {
	land := lipgloss.NewStyle().Foreground(colLand)
	shallow := lipgloss.NewStyle().Foreground(colAccent)
	water := lipgloss.NewStyle().Foreground(colWater)
	deep := lipgloss.NewStyle().Foreground(colWater).Faint(true)
	kelp := lipgloss.NewStyle().Foreground(colGood)
	ice := lipgloss.NewStyle().Foreground(colIce)
	marker := lipgloss.NewStyle().Foreground(colGold).Bold(true)
	hl := lipgloss.NewStyle().Foreground(colBad).Bold(true).Reverse(true)

	markers := map[string]bool{}
	for _, s := range r.Spots {
		markers[s.Marker] = true
	}
	var b strings.Builder
	for i, row := range r.Map {
		for _, ch := range row {
			c := string(ch)
			switch {
			case markers[c] && c == highlight:
				b.WriteString(hl.Render(c))
			case markers[c]:
				b.WriteString(marker.Render(c))
			case strings.Contains("▓▒═╦║╪╬", c):
				b.WriteString(land.Render(c))
			case c == "░":
				b.WriteString(shallow.Render(c))
			case c == "~":
				b.WriteString(water.Render(c))
			case c == "≈":
				b.WriteString(deep.Render(c))
			case c == "♣":
				b.WriteString(kelp.Render(c))
			case c == "*":
				b.WriteString(ice.Render(c))
			default:
				b.WriteString(sText.Render(c))
			}
		}
		if i < len(r.Map)-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}
