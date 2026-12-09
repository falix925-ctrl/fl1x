package terminal

import (
	"fmt"
	"math"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"deepline/equipment"
	"deepline/fishing"
	"deepline/game"
)

// ------------------------------------------------------------- spot select --

func (m Model) ownedBaits() []string {
	var ids []string
	for _, b := range m.content.Equipment.Baits {
		if m.g.Player.Bait[b.ID] > 0 {
			ids = append(ids, b.ID)
		}
	}
	return ids
}

func (m Model) keySpot(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	spots := m.g.Spots()
	if len(spots) == 0 {
		m.go_(scrHub)
		return m, nil
	}
	m.clampCursor(len(spots))
	switch k.String() {
	case "up", "w", "k":
		m.moveCursor(-1, len(spots))
	case "down", "s", "j":
		m.moveCursor(1, len(spots))
	case "left", "right", "a", "d":
		baits := m.ownedBaits()
		if len(baits) == 0 {
			m.setFlash("You have no bait. Buy some at the tackle shop.", true)
			return m, nil
		}
		i := slices.Index(baits, m.g.Player.Equipped[equipment.SlotBait])
		if k.String() == "left" || k.String() == "a" {
			i--
		} else {
			i++
		}
		i = (i + len(baits)) % len(baits)
		if err := m.g.Equip(equipment.SlotBait, baits[i]); err != nil {
			m.setFlash(err.Error(), true)
		}
	case "esc", "q":
		m.go_(scrHub)
	case "enter", " ":
		return m.beginSession(spots[m.cursor()].ID)
	}
	return m, nil
}

func (m Model) beginSession(spotID string) (tea.Model, tea.Cmd) {
	s, err := m.g.StartSession(spotID)
	if err != nil {
		m.setFlash(err.Error(), true)
		if m.scr == scrFishing {
			m.go_(scrSpot)
		}
		return m, nil
	}
	m.session, m.spotID = s, spotID
	m.scr = scrFishing
	return m, m.startTicking()
}

func (m Model) viewSpot(w, h int) string {
	spots := m.g.Spots()
	if len(spots) == 0 {
		return panel("Fishing", sDim.Render("Nowhere to fish here."), min(w, 70))
	}
	var rows []string
	for _, s := range spots {
		label := fmt.Sprintf("%s  %-16s %4g–%-3gm", s.Marker, s.Name, s.Depth[0], s.Depth[1])
		if reason, locked := m.g.SpotLocked(&s); locked {
			label = sDim.Render(label + "  [locked] " + reason)
		}
		rows = append(rows, label)
	}
	cur := min(m.cursor(), len(spots)-1)
	spot := spots[cur]
	list := panel("Fishing spots — "+m.g.LocationName(), menuList(rows, cur), min(w, 70))

	var d strings.Builder
	fmt.Fprintf(&d, "%s\n%s\n\n", sText.Bold(true).Render(spot.Name), sDim.Render(spot.Description))
	fmt.Fprintf(&d, "Habitat: %s   Depth %.1f–%.0f m   Cast %.0f–%.0f m\n", spot.Habitat, spot.Depth[0], spot.Depth[1], spot.CastDistance[0], spot.CastDistance[1])
	var known []string
	unknown := 0
	for _, sp := range m.content.Codex.Species {
		if !slices.Contains(sp.Habitats, spot.Habitat) {
			continue
		}
		if m.g.Player.Bestiary.Discovered(sp.ID) {
			known = append(known, rarityStyle(sp.Rarity).Render(sp.Name))
		} else {
			unknown++
		}
	}
	if len(known) > 0 {
		fmt.Fprintf(&d, "Known here: %s\n", strings.Join(known, sDim.Render(", ")))
	}
	fmt.Fprintf(&d, "Undiscovered species here: %s\n\n", sWarn.Render(fmt.Sprint(unknown)))

	t := m.g.Tackle()
	if t.Bait != nil {
		fmt.Fprintf(&d, "Bait  %s %s ×%d  %s\n", sKey.Render("◀"), sText.Bold(true).Render(t.Bait.Name), m.g.Player.Bait[t.Bait.ID], sKey.Render("▶"))
		fmt.Fprintf(&d, "%s", sDim.Render("Attracts: "+strings.Join(t.Bait.Attracts, ", ")))
	} else {
		fmt.Fprintf(&d, "%s", sWarn.Render("No bait — fishing with a bare hook. Bites will be slow and rare."))
	}
	detail := panel("", d.String(), min(w, 70))

	if region, here := m.g.Here(); here && len(region.Map) > 0 && w >= 70+lipgloss.Width(region.Map[0])+5 {
		mapPanel := panel("Chart", renderMap(region, spot.Marker), lipgloss.Width(region.Map[0])+4)
		return lipgloss.JoinHorizontal(lipgloss.Top, lipgloss.JoinVertical(lipgloss.Left, list, detail), " ", mapPanel)
	}
	return lipgloss.JoinVertical(lipgloss.Left, list, detail)
}

// ------------------------------------------------------------- fishing ----

func (m Model) keyFishing(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	s := m.session
	key := k.String()
	switch s.Phase {
	case game.PhaseCasting:
		switch key {
		case " ", "enter":
			m.g.Cast(s)
		case "esc", "q":
			m.session = nil
			m.go_(scrSpot)
		}
	case game.PhaseWaiting:
		switch key {
		case " ", "enter":
			m.g.Strike(s)
		case "esc", "q":
			m.g.ReelIn(s)
		}
	case game.PhaseFighting:
		f := s.Fight
		switch key {
		case "up", "w", "k", "+", "=":
			m.g.SetReel(s, f.ReelLevel+1)
		case "down", "s", "j", "-":
			m.g.SetReel(s, f.ReelLevel-1)
		case "0", "1", "2", "3", "4", "5":
			m.g.SetReel(s, int(key[0]-'0'))
		case "x":
			m.g.CutLine(s)
		}
	case game.PhaseResult:
		switch key {
		case " ", "enter", "c":
			m.save()
			return m.beginSession(m.spotID)
		case "esc", "q":
			m.save()
			m.session = nil
			m.go_(scrHub)
		case "h":
			m.save()
			m.session = nil
			m.go_(scrHold)
		}
	}
	if s.Phase == game.PhaseResult {
		m.save()
	}
	return m, nil
}

func (m Model) fishingHints() string {
	if m.session == nil {
		return ""
	}
	switch m.session.Phase {
	case game.PhaseCasting:
		return hints("Space", "cast", "Esc", "back")
	case game.PhaseWaiting:
		return hints("Space", "strike!", "Esc", "reel in")
	case game.PhaseFighting:
		return hints("↑/W", "reel faster", "↓/S", "ease off", "0-5", "set speed", "X", "cut line")
	}
	return hints("Enter", "cast again", "H", "hold", "Esc", "back to console")
}

func (m Model) viewFishing(w, h int) string {
	s := m.session
	if s == nil {
		return ""
	}
	pw := min(w, 76)
	title := fmt.Sprintf("%s — %s", m.g.LocationName(), s.Spot.Name)
	switch s.Phase {
	case game.PhaseCasting:
		return panel(title, m.viewCast(pw-4), pw)
	case game.PhaseWaiting:
		return panel(title, m.viewWait(pw-4), pw)
	case game.PhaseFighting:
		return panel(title, m.viewFight(pw-4), pw)
	}
	return panel(title, m.viewResult(pw-4), pw)
}

func (m Model) viewCast(w int) string {
	s := m.session
	meter := s.Meter
	width := min(48, w-12)
	band := lipgloss.NewStyle().Foreground(colGood)
	var sonar, power strings.Builder
	filled := int(math.Round(meter.Power * float64(width)))
	for i := 0; i < width; i++ {
		x := (float64(i) + 0.5) / float64(width)
		in := x >= meter.BandStart && x <= meter.BandEnd
		if in {
			sonar.WriteString(band.Render("▓"))
		} else {
			sonar.WriteString(sDim.Render("·"))
		}
		switch {
		case i < filled && in:
			power.WriteString(band.Render("█"))
		case i < filled:
			power.WriteString(lipgloss.NewStyle().Foreground(colAccent).Render("█"))
		default:
			power.WriteString(sDim.Render("░"))
		}
	}
	depth := s.Spot.Depth[0] + meter.Power*(s.Spot.Depth[1]-s.Spot.Depth[0])
	dist := s.Spot.CastDistance[0] + meter.Power*(s.Spot.CastDistance[1]-s.Spot.CastDistance[0])
	status := sDim.Render("outside the activity band")
	if meter.InBand() {
		status = sGood.Render("◆ in the activity band")
	}
	return strings.Join([]string{
		sText.Render("Time your cast. Land inside the sonar's activity band for faster bites and better odds of rare fish."),
		"",
		"Sonar  " + sonar.String(),
		"Power  " + power.String(),
		"       " + sDim.Render("shallow / near") + strings.Repeat(" ", max(1, width-28)) + sDim.Render("deep / far"),
		"",
		fmt.Sprintf("Depth %s   Distance %s   %s", sText.Bold(true).Render(fmt.Sprintf("%.1f m", depth)), sText.Bold(true).Render(fmt.Sprintf("%.0f m", dist)), status),
		"",
		sKey.Render("Press SPACE to cast"),
	}, "\n")
}

func (m Model) viewWait(w int) string {
	s := m.session
	b := s.Bite
	width := min(56, w)
	waveOffset := m.frame % 4
	waterSt := lipgloss.NewStyle().Foreground(colWater)
	wave := func(row int) string { return waterSt.Render(waveRow(width, waveOffset+row*3)) }
	bobX := width * 2 / 3
	bob := "o"
	bobRow := 0
	var msg string
	switch b.State {
	case fishing.BiteNibble:
		bob, bobRow = "◦", 1
		msg = sWarn.Render("…the float twitches… (nibble — wait for it)")
	case fishing.BiteBiting:
		bob, bobRow = "●", 1
		left := b.WindowLeft()
		alert := sBigWarn.Render("!!! BITE !!!  STRIKE NOW [SPACE]")
		msg = alert + "\n" + bar(left, 30, colBad)
	default:
		if m.frame/6%2 == 1 {
			bobRow = 1 // gentle bobbing on the swell
		}
		msg = sDim.Render("Waiting for a bite" + strings.Repeat(".", m.frame/4%4))
	}
	sky := strings.Repeat(" ", bobX) + lipgloss.NewStyle().Foreground(colBad).Bold(true).Render(bob)
	if bobRow == 1 {
		sky = ""
	}
	water1 := wave(0)
	if bobRow == 1 {
		r := []rune(waveRow(width, waveOffset))
		water1 = waterSt.Render(string(r[:bobX])) +
			lipgloss.NewStyle().Foreground(colBad).Bold(true).Render(bob) +
			waterSt.Render(string(r[bobX+1:]))
	}
	sonar := sDim.Render("miss")
	if s.SonarHit {
		sonar = sGood.Render("in band ◆")
	}
	return strings.Join([]string{
		fmt.Sprintf("Line out %.0f m at %.1f m depth   Sonar: %s", s.Distance, s.Depth, sonar),
		"",
		sky,
		water1,
		wave(1),
		wave(2),
		"",
		msg,
		"",
		sDim.Render("Strike only when the fish takes the bait. Striking at a nibble spooks it."),
	}, "\n")
}

// waveRow returns a scrolling strip of water characters.
func waveRow(width, offset int) string {
	pat := []rune("~ ≈ ~  ")
	out := make([]rune, width)
	for i := range out {
		out[i] = pat[(i+offset)%len(pat)]
	}
	return string(out)
}

var behaviourTips = map[fishing.Behaviour]string{
	fishing.Rest:   "It's resting — reel hard and gain line!",
	fishing.Swim:   "Steady pressure. A medium reel speed works.",
	fishing.Run:    "It's running! Ease off or the line will snap.",
	fishing.Dive:   "It's diving for the bottom — keep a light hold.",
	fishing.Thrash: "Head-shaking! Keep some pressure or it throws the hook.",
}

func (m Model) viewFight(w int) string {
	f := m.session.Fight
	p := m.g.Player
	name := sWarn.Render("Unknown fish")
	if p.Bestiary.Discovered(f.Species.ID) {
		name = rarityStyle(f.Species.Rarity).Render(f.Species.Name)
	}
	bw := min(40, w-16)

	tCol := lipgloss.TerminalColor(colGood)
	switch {
	case f.Tension >= 0.95:
		tCol = colBad
	case f.Tension >= 0.75:
		tCol = colWarn
	}
	// Tension bar with a marker where the drag starts to slip.
	tb := []rune(stripTensionBar(f.Tension, bw))
	dragAt := int(f.Tackle.Reel.Drag * float64(bw))
	tension := ""
	for i, r := range tb {
		switch {
		case i == dragAt:
			tension += sKey.Render("┃")
		case r == '█':
			tension += lipgloss.NewStyle().Foreground(tCol).Render("█")
		default:
			tension += sDim.Render("░")
		}
	}
	behaviour := sText.Bold(true).Render(f.Behaviour.String())
	warn := ""
	if next, soon := f.Telegraph(); soon {
		warn = "  " + sWarn.Render("⚠ about to "+next.Verb()+"!")
	}
	reel := ""
	for i := 1; i <= fishing.MaxReel; i++ {
		if i <= f.ReelLevel {
			reel += sKey.Render("▮")
		} else {
			reel += sDim.Render("▯")
		}
	}
	danger := ""
	if f.Overload > 0 {
		danger = sBigWarn.Render("  LINE STRAINING!")
	} else if f.Slack > 0.3 {
		danger = sWarn.Render("  Slack line!")
	}
	return strings.Join([]string{
		"HOOKED: " + name + sDim.Render(fmt.Sprintf("   fighting %.0fs", f.Elapsed)),
		"",
		"Fish is " + behaviour + warn,
		sDim.Render(behaviourTips[f.Behaviour]),
		"",
		fmt.Sprintf("Tension  %s %3.0f%%%s", tension, f.Tension*100, danger),
		fmt.Sprintf("Line out %s %.0f/%.0fm", bar(f.Distance/f.Tackle.Line.Length, bw, colWater), f.Distance, f.Tackle.Line.Length),
		fmt.Sprintf("Stamina  %s", bar(f.Stamina/f.MaxStamina, bw, colWarn)),
		"",
		fmt.Sprintf("Reel speed %s  %d/%d", reel, f.ReelLevel, fishing.MaxReel),
		"",
		sDim.Render("Keep tension below the ┃ drag mark. Above it the drag slips line; at 100% the line snaps."),
	}, "\n")
}

func stripTensionBar(frac float64, width int) string {
	n := int(math.Round(math.Max(0, math.Min(1, frac)) * float64(width)))
	return strings.Repeat("█", n) + strings.Repeat("░", width-n)
}

func (m Model) viewResult(w int) string {
	r := m.session.Result
	switch r.Kind {
	case game.ResultLanded:
		c := r.Catch
		sp := r.Species
		var lines []string
		lines = append(lines, sGood.Bold(true).Render(r.Message), "")
		lines = append(lines, lipgloss.NewStyle().Foreground(colAccent).Render(fishArt(c.Weight)), "")
		name := rarityStyle(sp.Rarity).Render(sp.Name)
		if mut, ok := m.content.Codex.Mutation(c.Mutation); ok {
			name = sGold.Render(mut.Name) + " " + name
		}
		lines = append(lines,
			name+"  "+sDim.Render(sp.Scientific),
			fmt.Sprintf("%s   %s   %s   Condition: %s", rarityStyle(sp.Rarity).Render(m.content.Codex.Rarity(sp.Rarity).Name), weightStr(c.Weight), fmt.Sprintf("%.1f cm", c.Length), c.Condition),
			fmt.Sprintf("Market value today: %s    +%d XP", money(r.Value), r.XP),
		)
		var flags []string
		if r.Records.NewSpecies {
			flags = append(flags, sGold.Render("★ NEW SPECIES — added to the bestiary"))
		}
		if r.Records.NewHeaviest {
			flags = append(flags, sGold.Render("★ New weight record"))
		}
		if r.Records.NewLongest {
			flags = append(flags, sGold.Render("★ New length record"))
		}
		if r.Records.NewVariant {
			flags = append(flags, sGold.Render("★ New variant discovered"))
		}
		for _, d := range r.Drops {
			flags = append(flags, sKey.Render("◆ Recovered: "+d))
		}
		if r.LevelUps > 0 {
			flags = append(flags, sGood.Bold(true).Render(fmt.Sprintf("▲ LEVEL UP — you are now level %d", m.g.Player.Level)))
		}
		if len(flags) > 0 {
			lines = append(lines, "")
			lines = append(lines, flags...)
		}
		lines = append(lines, "", sDim.Render(fmt.Sprintf("%d minutes passed.", r.Minutes)))
		return strings.Join(lines, "\n")
	case game.ResultSnapped:
		return sBad.Render(r.Message) + "\n\n" + sDim.Render("Tip: ease off the reel when the fish runs, or buy a stronger line and a smoother reel.")
	case game.ResultNothing:
		return sWarn.Render(r.Message)
	case game.ResultReeledIn:
		return sDim.Render(r.Message)
	}
	return sWarn.Render(r.Message)
}
