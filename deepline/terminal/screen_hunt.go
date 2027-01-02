package terminal

import (
	"fmt"
	"math"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"deepline/combat"
)

// ------------------------------------------------------------ hunt prep ---

func (m Model) keyHunt(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.hunt != nil {
		return m.keyEncounter(k)
	}
	levs := m.g.HuntsHere()
	switch k.String() {
	case "up", "w", "k":
		m.moveCursor(-1, len(levs))
	case "down", "s", "j":
		m.moveCursor(1, len(levs))
	case "esc", "q":
		m.go_(scrHub)
	case "enter", " ":
		if len(levs) == 0 {
			return m, nil
		}
		h, err := m.g.StartHunt(levs[min(m.cursor(), len(levs)-1)].ID)
		if err != nil {
			m.setFlash(err.Error(), true)
			return m, nil
		}
		m.hunt = h
		m.save()
		return m, m.startTicking()
	}
	return m, nil
}

func (m Model) viewHuntPrep(w, h int) string {
	levs := m.g.HuntsHere()
	if len(levs) == 0 {
		return panel("Leviathan hunt", sDim.Render("No leviathan lives in these waters."), min(w, 80))
	}
	cur := min(m.cursor(), len(levs)-1)
	var names []string
	for i, l := range levs {
		label := l.FullName()
		if m.g.Player.Defeated(l.ID) {
			label += sGood.Render("  ✓ defeated")
		}
		if i == cur {
			names = append(names, sSel.Render("▶ "+label))
		} else {
			names = append(names, "  "+label)
		}
	}
	l := levs[cur]
	width := min(w, 96)
	dim := lipgloss.NewStyle().Foreground(colDim)
	list := strings.Join(names, "\n")
	story := dim.Width(min(w, 80) - 6).Render(l.Description + " " + l.Lore)
	tips := dim.Width(width - 6).Render("Three phases: TRACK it on sonar with ↑/↓ until it takes the lure. Survive the STRUGGLE — reel as in a fight, and press B to brace just before each charge lands. Then HARPOON its weak point with Space.")

	checklist := []string{sTitle.Render("PREPARATION")}
	start := sGood.Bold(true).Render("[Enter] pour the chum and begin the hunt")
	for _, r := range m.g.HuntRequirements(l) {
		mark := sGood.Render("✓")
		if !r.Met {
			mark, start = sBad.Render("✗"), sWarn.Render("Not ready yet.")
		}
		checklist = append(checklist, mark+" "+r.Text)
	}
	prep := strings.Join(checklist, "\n")
	bounty := sGold.Render(fmt.Sprintf("Museum bounty: %s cr", commas(l.Rewards.Money)))
	if m.g.Player.Defeated(l.ID) {
		bounty += sDim.Render(" (a third for repeat kills)")
	}

	// On a small terminal the checklist matters most: drop the tips, then the
	// story, then the spacing.
	title := "Leviathan hunt — " + m.g.LocationName()
	var out string
	for _, body := range []string{
		strings.Join([]string{list, story, prep, bounty, start, tips}, "\n\n"),
		strings.Join([]string{list, story, prep, bounty, start}, "\n\n"),
		strings.Join([]string{list, prep, bounty, start}, "\n\n"),
		strings.Join([]string{list, prep, bounty, start}, "\n"),
	} {
		out = panel(title, body, width)
		if lipgloss.Height(out) <= h {
			break
		}
	}
	return out
}

// ------------------------------------------------------------ encounter ---

func (m Model) keyEncounter(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	h := m.hunt
	e := h.Enc
	key := k.String()
	if h.Done {
		if key == "enter" || key == " " || key == "esc" {
			m.hunt = nil
			m.save()
			m.go_(scrHub)
		}
		return m, nil
	}
	switch e.Phase {
	case combat.PhaseTrack:
		switch key {
		case "up", "w", "k":
			e.MoveLure(-1)
		case "down", "s", "j":
			e.MoveLure(1)
		case "esc":
			m.g.AbandonHunt(h)
		}
	case combat.PhaseStruggle:
		switch key {
		case "up", "w", "k", "+", "=":
			e.SetReel(e.ReelLevel + 1)
		case "down", "s", "j", "-":
			e.SetReel(e.ReelLevel - 1)
		case "0", "1", "2", "3", "4", "5":
			e.SetReel(int(key[0] - '0'))
		case "b", " ":
			e.Brace()
		case "x":
			m.g.AbandonHunt(h)
		}
	case combat.PhaseHarpoon:
		switch key {
		case " ", "enter", "f":
			e.Fire()
		case "x":
			m.g.AbandonHunt(h)
		}
	}
	if h.Done {
		m.save()
	}
	return m, nil
}

func (m Model) huntTick() (tea.Model, tea.Cmd) {
	m.frame++
	m.g.TickHunt(m.hunt, tickDT)
	if m.hunt.Done {
		m.save()
		return m, nil
	}
	return m, m.startTicking()
}

func (m Model) huntHints() string {
	if m.hunt == nil {
		return hints("↑↓", "select", "Enter", "begin hunt", "Esc", "back")
	}
	if m.hunt.Done {
		return hints("Enter", "return to the console")
	}
	switch m.hunt.Enc.Phase {
	case combat.PhaseTrack:
		return hints("↑/W", "raise lure", "↓/S", "lower lure", "Esc", "abandon")
	case combat.PhaseStruggle:
		return hints("↑↓/0-5", "reel speed", "B/Space", "BRACE", "X", "cut line")
	case combat.PhaseHarpoon:
		return hints("Space", "FIRE HARPOON", "X", "cut line")
	}
	return ""
}

func (m Model) viewHunt(w, h int) string {
	if m.hunt == nil {
		return m.viewHuntPrep(w, h)
	}
	hu := m.hunt
	e := hu.Enc
	pw := min(w, 84)
	title := fmt.Sprintf("%s — %s", hu.Def.FullName(), phaseName(e))
	var body string
	switch {
	case hu.Done:
		body = m.viewHuntResult()
	case e.Phase == combat.PhaseTrack:
		body = m.viewTrack(pw-4, h-4)
	case e.Phase == combat.PhaseStruggle:
		body = m.viewStruggle(pw - 4)
	case e.Phase == combat.PhaseHarpoon:
		body = m.viewHarpoon(pw - 4)
	}
	return panel(title, body, pw)
}

func phaseName(e *combat.Encounter) string {
	switch e.Phase {
	case combat.PhaseTrack:
		return "TRACKING"
	case combat.PhaseStruggle:
		return fmt.Sprintf("STRUGGLE %d/%d", e.Cycle+1, e.Def.Cycles)
	case combat.PhaseHarpoon:
		return fmt.Sprintf("HARPOON %d/%d", e.Cycle+1, e.Def.Cycles)
	case combat.PhaseVictory:
		return "VICTORY"
	}
	return "ESCAPED"
}

func (m Model) viewTrack(w, h int) string {
	e := m.hunt.Enc
	t := e.Def.Track
	rows := max(8, min(14, h-8))
	top, bottom := math.Max(0, t.DepthMin-60), t.DepthMax+60
	rowOf := func(d float64) int {
		return max(0, min(rows-1, int((d-top)/(bottom-top)*float64(rows))))
	}
	levRow, lureRow, aimRow := rowOf(e.Depth), rowOf(e.LureDepth), rowOf(e.LureTarget)
	// The leviathan shows as a fuzzy sonar return; closer tracking sharpens it.
	blip := lipgloss.NewStyle().Foreground(colBad).Bold(true)
	lure := lipgloss.NewStyle().Foreground(colGold).Bold(true)
	water := lipgloss.NewStyle().Foreground(colWater).Faint(true)
	var col []string
	for r := 0; r < rows; r++ {
		depth := top + (bottom-top)*float64(r)/float64(rows)
		line := water.Render(strings.Repeat("·", 26))
		switch {
		case r == levRow && r == lureRow:
			line = water.Render("·······") + blip.Render("◄██►") + lure.Render("◆") + water.Render("··············")
		case r == levRow:
			line = water.Render("·······") + blip.Render("◄██►") + water.Render("···············")
		case r == lureRow:
			line = water.Render("············") + lure.Render("◆") + water.Render("·············")
		case r == aimRow:
			line = water.Render("············") + sDim.Render("◇") + water.Render("·············")
		}
		col = append(col, fmt.Sprintf("%s %4.0fm", line, depth))
	}
	dist := math.Abs(e.Depth - e.LureDepth)
	closeness := sDim.Render("cold")
	switch {
	case dist < t.Tolerance*0.4:
		closeness = sGood.Render("RIGHT ON IT")
	case dist < t.Tolerance:
		closeness = sWarn.Render("close")
	}
	info := strings.Join([]string{
		sText.Render("Keep your lure (◆) on the"),
		sText.Render("leviathan's sonar return"),
		sText.Render("(" + blip.Render("◄██►") + ") until it bites."),
		"",
		fmt.Sprintf("Lure  %4.0f m", e.LureDepth),
		fmt.Sprintf("Range %4.0f m  %s", dist, closeness),
		"",
		"Interest",
		bar(e.Interest, 18, colGold),
		"",
		fmt.Sprintf("It loses interest in %.0fs", e.TrackLeft),
		bar(e.TrackLeft/t.Duration, 18, colDim),
	}, "\n")
	return lipgloss.JoinHorizontal(lipgloss.Top, strings.Join(col, "\n"), "   ", info) + "\n\n" + sDim.Render(e.Message)
}

func (m Model) viewStruggle(w int) string {
	e := m.hunt.Enc
	bw := min(36, w-18)
	tCol := lipgloss.TerminalColor(colGood)
	switch {
	case e.Tension >= 0.95:
		tCol = colBad
	case e.Tension >= 0.75:
		tCol = colWarn
	}
	hullFrac := e.HullLeft() / math.Max(1, e.Gear.Hull)
	var alert string
	if e.RamIn > 0 {
		window := e.RamIn <= combat.BraceWindow
		ramBar := bar(1-e.RamIn/e.Def.Struggle.Telegraph, bw, colBad)
		switch {
		case e.Braced:
			alert = sGood.Bold(true).Render("BRACED! Hold on…")
		case e.Flinched:
			alert = sBad.Render("You flinched too early — brace for impact!")
		case window:
			alert = sBigWarn.Render(">>> BRACE NOW [B] <<<")
		default:
			alert = sWarn.Render("IT'S CHARGING THE HULL — get ready to brace…")
		}
		alert += "\n" + ramBar
	} else if next, soon := e.Telegraph(); soon {
		alert = sWarn.Render("⚠ It's about to start " + strings.ToLower(next.String()) + "!")
	}
	reel := ""
	for i := 1; i <= combat.MaxReel; i++ {
		if i <= e.ReelLevel {
			reel += sKey.Render("▮")
		} else {
			reel += sDim.Render("▯")
		}
	}
	wounds := strings.Repeat(sBad.Render("✚ "), e.Cycle) + strings.Repeat(sDim.Render("○ "), e.Def.Cycles-e.Cycle)
	return strings.Join([]string{
		fmt.Sprintf("It is %s   %s", sText.Bold(true).Render(e.Move.String()), sDim.Render("Wounds: ")+wounds),
		alert,
		"",
		fmt.Sprintf("Tension   %s %3.0f%%", bar(e.Tension, bw, tCol), e.Tension*100),
		fmt.Sprintf("Line out  %s %.0f/%.0fm", bar(e.Distance/e.Gear.LineLength, bw, colWater), e.Distance, e.Gear.LineLength),
		fmt.Sprintf("Stamina   %s", bar(e.Stamina/e.MaxStamina, bw, colWarn)),
		fmt.Sprintf("Hull      %s %.0f", bar(hullFrac, bw, hullColor(hullFrac)), e.HullLeft()),
		"",
		fmt.Sprintf("Reel speed %s  %d/%d", reel, e.ReelLevel, combat.MaxReel),
		"",
		sDim.Render(e.Message),
		sDim.Render("Wear it down to a quarter of its stamina and it will surface for the harpoon."),
	}, "\n")
}

func (m Model) viewHarpoon(w int) string {
	e := m.hunt.Enc
	hd := e.Def.Harpoon
	width := min(60, w-4)
	pos := int(math.Round(e.Reticle * float64(width-1)))
	ws := int(math.Round(e.WeakStart * float64(width)))
	we := int(math.Round((e.WeakStart + hd.WeakWidth) * float64(width)))
	weak := lipgloss.NewStyle().Foreground(colBad).Bold(true)
	var sweep strings.Builder
	for i := 0; i < width; i++ {
		switch {
		case i == pos:
			sweep.WriteString(lipgloss.NewStyle().Foreground(colGold).Bold(true).Render("╋"))
		case i >= ws && i < we:
			sweep.WriteString(weak.Render("█"))
		default:
			sweep.WriteString(sDim.Render("─"))
		}
	}
	ready := sGood.Render("READY")
	if e.ReloadLeft() > 0 {
		ready = sWarn.Render("reloading…")
	}
	return strings.Join([]string{
		sBigWarn.Render("IT HAS SURFACED! Fire when the sight (╋) is over the weak point (" + weak.Render("█") + ")."),
		"",
		"  " + sweep.String(),
		"",
		fmt.Sprintf("Hits %d/%d this wound   Bolts left %d   Harpoon %s", e.Hits, hd.Hits, e.Bolts, ready),
		fmt.Sprintf("It dives again in %.1fs  %s", e.SurfaceLeft, bar(e.SurfaceLeft/hd.Surface, 20, colWarn)),
		"",
		sDim.Render(e.Message),
	}, "\n")
}

func (m Model) viewHuntResult() string {
	hu := m.hunt
	e := hu.Enc
	if hu.Won {
		art := lipgloss.NewStyle().Foreground(colAccent).Render(strings.Join([]string{
			"                    __.......__",
			"        _____...--''           ''--..___",
			"  ><((((_____                         ___>  ~ ~",
			"             ''--..___________..--''",
		}, "\n"))
		return strings.Join([]string{
			sGold.Bold(true).Render("★ ★ ★  LEVIATHAN DEFEATED  ★ ★ ★"), "", art, "",
			sText.Render(hu.Report), "",
			sDim.Render(fmt.Sprintf("Rams braced %d, taken %d. Bolts fired %d. The fight lasted %dm%02ds.", e.RamsBraced, e.RamsTaken, e.BoltsFired, int(e.Elapsed)/60, int(e.Elapsed)%60)),
		}, "\n")
	}
	return strings.Join([]string{
		sBad.Render("The hunt has failed."), "",
		sText.Render(e.Reason), "",
		sDim.Render(fmt.Sprintf("Hull damage taken: %.0f. Rams braced %d, taken %d. Bolts fired %d.", e.HullDamage, e.RamsBraced, e.RamsTaken, e.BoltsFired)),
		sDim.Render("Craft more chum and try again when the conditions are right."),
	}, "\n")
}
