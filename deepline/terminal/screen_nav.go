package terminal

import (
	"errors"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"deepline/game"
	"deepline/world"
)

var helmKeys = map[string][2]int{
	"up": {0, -1}, "w": {0, -1}, "down": {0, 1}, "s": {0, 1},
	"left": {-1, 0}, "a": {-1, 0}, "right": {1, 0}, "d": {1, 0},
	"q": {-1, -1}, "e": {1, -1}, "z": {-1, 1}, "c": {1, 1},
}

func (m Model) keyNav(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := k.String()
	if m.voyage != nil {
		if key == "esc" || key == " " || key == "enter" {
			m.voyage = nil
			m.g.Logf("You throttle back and drop anchor.")
			m.setFlash("Voyage stopped.", false)
			m.save()
		}
		return m, nil
	}
	switch key {
	case "tab":
		m.helm = !m.helm
		return m, nil
	case "r":
		if !m.g.Stranded() {
			m.setFlash("You don't need a tow.", true)
			return m, nil
		}
		fee, err := m.g.Tow()
		if err != nil {
			m.setFlash(err.Error(), true)
		} else {
			m.setFlash(fmt.Sprintf("Towed to port for %d cr.", fee), false)
		}
		m.save()
		return m, nil
	case "esc":
		m.save()
		m.go_(scrHub)
		return m, nil
	case "x":
		found, err := m.g.Search()
		switch {
		case err != nil:
			m.setFlash(err.Error(), true)
		case found:
			m.setFlash("Treasure! Check your logbook.", false)
			m.save()
		default:
			m.setFlash("Nothing but sand and weed.", true)
		}
		return m, nil
	}
	if m.helm {
		if d, ok := helmKeys[key]; ok {
			m.handleNavErr(m.g.Sail(d[0], d[1]))
		}
		return m, nil
	}
	dests := m.g.Destinations()
	switch key {
	case "up", "w", "k":
		m.moveCursor(-1, len(dests))
	case "down", "s", "j":
		m.moveCursor(1, len(dests))
	case "enter", " ":
		if len(dests) == 0 {
			return m, nil
		}
		v, err := m.g.StartVoyage(m.g.PlanCourse(dests[m.cursor()]))
		if err != nil {
			m.setFlash(err.Error(), true)
			return m, nil
		}
		m.voyage = v
		return m, m.startTicking()
	case "q":
		m.save()
		m.go_(scrHub)
	}
	return m, nil
}

func (m *Model) handleNavErr(err error) {
	switch {
	case err == nil:
	case errors.Is(err, game.ErrOutOfFuel) && !m.g.Stranded():
		m.setFlash("Not enough fuel to set out. Refuel under Harbour services first.", true)
	case errors.Is(err, game.ErrOutOfFuel):
		if port, fee, ok := m.g.TowQuote(); ok {
			m.setFlash(fmt.Sprintf("Out of fuel! Press R to radio for a tow to %s (%d cr).", port.Name, fee), true)
		} else {
			m.setFlash("Out of fuel!", true)
		}
	case errors.Is(err, game.ErrTowed):
		m.setFlash("Your hull failed and you were towed to port.", true)
	default:
		m.setFlash(err.Error(), true)
	}
}

func (m Model) voyageTick() (tea.Model, tea.Cmd) {
	v := m.voyage
	err := m.g.StepVoyage(v)
	m.frame++
	if err != nil {
		m.voyage = nil
		m.handleNavErr(err)
		m.save()
		return m, nil
	}
	if v.Done {
		m.voyage = nil
		m.setFlash("Arrived at "+v.Plan.Dest.Name+".", false)
		m.save()
		if _, here := m.g.Here(); here {
			m.cursors[scrHub] = 0
		}
		return m, nil
	}
	return m, m.startTicking()
}

func (m Model) navHints() string {
	switch {
	case m.voyage != nil:
		return hints("Esc", "stop & drop anchor")
	case m.helm:
		return hints("WASD/arrows", "steer", "Q E Z C", "diagonals", "X", "search seabed", "Tab", "plotter", "R", "tow", "Esc", "back")
	}
	return hints("↑↓", "destination", "Enter", "set sail", "Tab", "helm", "X", "search seabed", "R", "tow", "Esc", "back")
}

func (m Model) viewNav(w, h int) string {
	infoW := 38
	chartW := w - infoW - 1
	stacked := chartW < 26
	if stacked {
		chartW = w
	}
	var path []world.Point
	var plan *game.CoursePlan
	dests := m.g.Destinations()
	switch {
	case m.voyage != nil:
		path = m.voyage.Plan.Path[m.voyage.Step:]
	case !m.helm && len(dests) > 0:
		p := m.g.PlanCourse(dests[min(m.cursor(), len(dests)-1)])
		plan = &p
		path = p.Path
	}
	chartH := h
	if stacked {
		chartH = max(8, h/2)
	}
	chart := panel("Sea chart", m.renderChart(chartW-4, chartH-3, path), chartW)
	infoH := h
	if stacked {
		infoH = h - lipgloss.Height(chart)
	}
	info := panel("Navigation", m.navInfo(plan, dests, infoW-4, infoH-3), infoW)
	if stacked {
		return lipgloss.JoinVertical(lipgloss.Left, chart, info)
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, chart, " ", info)
}

// renderChart draws a viewport of the world chart centred on the boat.
func (m Model) renderChart(vw, vh int, path []world.Point) string {
	g := m.g
	chart := g.Content.Atlas.Chart
	vw, vh = max(4, min(vw, chart.W())), max(3, min(vh, chart.H()))
	pos := g.World.Pos
	x0 := max(0, min(pos.X-vw/2, chart.W()-vw))
	y0 := max(0, min(pos.Y-vh/2, chart.H()-vh))

	onPath := map[world.Point]bool{}
	for _, p := range path {
		onPath[p] = true
	}
	marks := map[world.Point]string{}
	for _, r := range g.Content.Atlas.Regions {
		if g.World.Discovered[r.ID] {
			marks[r.Point()] = r.Marker
		}
	}
	for _, l := range chart.Landmarks {
		if g.World.Discovered[l.ID] {
			marks[l.Point()] = "+"
		}
	}

	land := lipgloss.NewStyle().Foreground(colLand)
	coast := lipgloss.NewStyle().Foreground(colAccent).Faint(true)
	ocean := lipgloss.NewStyle().Foreground(colWater)
	ice := lipgloss.NewStyle().Foreground(colIce)
	boat := lipgloss.NewStyle().Foreground(colGold).Bold(true).Reverse(true)
	mark := lipgloss.NewStyle().Foreground(colGold).Bold(true)
	route := lipgloss.NewStyle().Foreground(colGood).Bold(true)

	var b strings.Builder
	for y := y0; y < y0+vh; y++ {
		for x := x0; x < x0+vw; x++ {
			p := world.Point{X: x, Y: y}
			switch {
			case p == pos:
				b.WriteString(boat.Render("@"))
			case !g.World.Fog.Seen(p):
				b.WriteString(" ")
			case marks[p] != "":
				b.WriteString(mark.Render(marks[p]))
			case onPath[p]:
				b.WriteString(route.Render("•"))
			default:
				switch chart.Char(p) {
				case '#':
					b.WriteString(land.Render("▓"))
				case '.':
					b.WriteString(coast.Render("·"))
				case '~':
					b.WriteString(ocean.Render("~"))
				case '*':
					b.WriteString(ice.Render("*"))
				default:
					b.WriteString(sText.Render(string(chart.Char(p))))
				}
			}
		}
		if y < y0+vh-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func hoursMinutes(min int) string { return fmt.Sprintf("%dh%02d", min/60, min%60) }

// navInfo is the text beside the chart, w wide and at most h lines high.
func (m Model) navInfo(plan *game.CoursePlan, dests []game.Destination, w, h int) string {
	g := m.g
	chart := g.Content.Atlas.Chart
	boat := g.Boat()
	p := g.Player
	ter := chart.TerrainAt(g.World.Pos)
	var b strings.Builder
	fmt.Fprintf(&b, "%s  %s\n", sText.Bold(true).Render(g.LocationName()), sDim.Render(fmt.Sprintf("X:%02d Y:%02d", g.World.Pos.X, g.World.Pos.Y)))
	fmt.Fprintf(&b, "%s\n", sDim.Render(ter.Name))
	if cur, ok := chart.CurrentAt(g.World.Pos); ok {
		fmt.Fprintf(&b, "%s\n", sDim.Render(trunc(fmt.Sprintf("%s %.1fkn → %s", cur.Name, cur.Knots(), cur.Heading()), w)))
	}
	fmt.Fprintf(&b, "%s · sight %d tiles\n", g.Weather().Name, g.SightRange())
	fmt.Fprintf(&b, "%s %s\n", boat.Name, sDim.Render(fmt.Sprintf("T%d %.0fkn %.1fL/nm", boat.Tier, boat.Speed, boat.FuelBurn)))
	fmt.Fprintf(&b, "Fuel %s %.0f/%.0fL\n", bar(p.Fuel/boat.FuelCapacity, 12, colGold), p.Fuel, boat.FuelCapacity)
	fmt.Fprintf(&b, "Hull %s %.0f/%.0f\n", bar(p.Hull/boat.Hull, 12, hullColor(p.Hull/boat.Hull)), p.Hull, boat.Hull)
	if g.Stranded() {
		if port, fee, ok := g.TowQuote(); ok {
			fmt.Fprintf(&b, "%s\n", sBad.Render(fmt.Sprintf("STRANDED — [R] tow to %s, %d cr", port.Name, fee)))
		}
	}
	b.WriteString("\n")

	switch {
	case m.voyage != nil:
		v := m.voyage
		rest := v.Plan.Path[v.Step:]
		nm, mins, fuel := chart.RouteCost(g.World.Pos, rest, world.Vessel{Tier: boat.Tier, Speed: boat.Speed, FuelBurn: boat.FuelBurn, Armor: boat.Armor, HullFrac: p.Hull / boat.Hull}, g.Weather())
		_, dir := world.Bearing(g.World.Pos, v.Plan.Dest.Pos)
		spin := []string{"◐", "◓", "◑", "◒"}[m.frame%4]
		fmt.Fprintf(&b, "%s %s\n", sTitle.Render("UNDER WAY "+spin), sText.Render("→ "+v.Plan.Dest.Name))
		fmt.Fprintf(&b, "Heading %s · %.0f nm to go\n", dir, nm)
		fmt.Fprintf(&b, "ETA %s · ~%.0f L more\n", hoursMinutes(mins), fuel)
		fmt.Fprintf(&b, "%s\n", bar(float64(v.Step)/float64(len(v.Plan.Path)), w, colGood))
	case m.helm:
		fmt.Fprintf(&b, "%s\n", sTitle.Render("AT THE HELM"))
		b.WriteString(sDim.Render("Steer one tile (2 nm) at a time to explore unknown waters. Coming within sight of new places charts them.") + "\n\n")
		b.WriteString("       " + sKey.Render("Q W E") + "\n       " + sKey.Render("A @ D") + "\n       " + sKey.Render("Z S C") + "\n")
	default:
		fmt.Fprintf(&b, "%s\n", sTitle.Render("COURSE PLOTTER"))
		if len(dests) == 0 {
			b.WriteString(sDim.Render("Nothing charted yet."))
			break
		}
		cur := min(m.cursor(), len(dests)-1)
		// The route summary must stay visible, so the list takes what is left.
		summary := planSummary(plan)
		wrap := lipgloss.NewStyle().Width(w)
		free := h - lipgloss.Height(wrap.Render(strings.TrimRight(b.String(), "\n")))
		if summary != "" {
			free -= lipgloss.Height(wrap.Render(summary))
			if free > 1 {
				summary = "\n" + summary // space it from the list
				free--
			}
		}
		start, end := window(len(dests), cur, max(1, min(6, free)))
		for i := start; i < end; i++ {
			d := dests[i]
			_, dir := world.Bearing(g.World.Pos, d.Pos)
			dist := chart.DistanceNm(g.World.Pos, d.Pos)
			label := trunc(d.Name, w-12)
			info := sDim.Render(fmt.Sprintf("%3.0fnm %-2s", dist, dir))
			pad := max(1, w-2-lipgloss.Width(label)-lipgloss.Width(info))
			if i == cur {
				b.WriteString(sSel.Render("▶ "+label) + strings.Repeat(" ", pad) + info + "\n")
			} else {
				b.WriteString("  " + label + strings.Repeat(" ", pad) + info + "\n")
			}
		}
		b.WriteString(summary)
	}
	return strings.TrimRight(b.String(), "\n")
}

// planSummary gives a plotted course's cost and whether it can be sailed.
func planSummary(plan *game.CoursePlan) string {
	if plan == nil {
		return ""
	}
	route := ""
	if plan.Path != nil {
		route = fmt.Sprintf("Route %.0f nm · ETA %s · %.0f L\n", plan.Nm, hoursMinutes(plan.Minutes), plan.Fuel)
	}
	if plan.OK() {
		return route + sGood.Render("Course clear. [Enter] to set sail.")
	}
	return route + sWarn.Render(plan.Problem)
}
