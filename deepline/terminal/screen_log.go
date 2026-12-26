package terminal

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"deepline/equipment"
	"deepline/quests"
	"deepline/world"
)

var logTabs = []string{"Quests", "Contracts", "Reputation"}

// questEntry is a row in the quests tab: offered here, or already taken.
type questEntry struct {
	q       *quests.Quest
	offered bool
}

func (m Model) questEntries() []questEntry {
	g := m.g
	var out []questEntry
	for _, q := range g.Quests.Offered(g.Content.Quests, g.World.RegionID) {
		out = append(out, questEntry{q, true})
	}
	for _, q := range g.Quests.Active(g.Content.Quests) {
		out = append(out, questEntry{q, false})
	}
	return out
}

// contractEntry is a row in the contracts tab: a board offer or one held.
type contractEntry struct {
	c     quests.Contract
	offer bool
	index int // into g.Quests.Contracts when held
}

func (m Model) contractEntries() []contractEntry {
	var out []contractEntry
	for _, c := range m.g.ContractOffers() {
		out = append(out, contractEntry{c: c, offer: true})
	}
	for i, c := range m.g.Quests.Contracts {
		out = append(out, contractEntry{c: c, index: i})
	}
	return out
}

func (m Model) keyLog(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.String() {
	case "left", "a":
		m.tab = (m.tab + len(logTabs) - 1) % len(logTabs)
		m.cursors[scrLog] = 0
		return m, nil
	case "right", "d", "tab":
		m.tab = (m.tab + 1) % len(logTabs)
		m.cursors[scrLog] = 0
		return m, nil
	case "esc", "q":
		m.go_(scrHub)
		return m, nil
	}
	switch m.tab {
	case 0:
		entries := m.questEntries()
		switch k.String() {
		case "up", "w", "k":
			m.moveCursor(-1, len(entries))
		case "down", "s", "j":
			m.moveCursor(1, len(entries))
		case "enter", " ":
			if len(entries) == 0 {
				return m, nil
			}
			e := entries[min(m.cursor(), len(entries)-1)]
			if !e.offered {
				return m, nil
			}
			if err := m.g.AcceptQuest(e.q.ID); err != nil {
				m.setFlash(err.Error(), true)
			} else {
				m.setFlash("Quest accepted: "+e.q.Title, false)
				m.save()
			}
		}
	case 1:
		entries := m.contractEntries()
		switch k.String() {
		case "up", "w", "k":
			m.moveCursor(-1, len(entries))
		case "down", "s", "j":
			m.moveCursor(1, len(entries))
		case "enter", " ":
			if len(entries) == 0 {
				return m, nil
			}
			e := entries[min(m.cursor(), len(entries)-1)]
			if e.offer {
				if err := m.g.AcceptContract(e.c); err != nil {
					m.setFlash(err.Error(), true)
					return m, nil
				}
				m.setFlash("Contract accepted.", false)
			} else {
				n, done, err := m.g.DeliverContract(e.index)
				switch {
				case err != nil:
					m.setFlash(err.Error(), true)
					return m, nil
				case done:
					m.setFlash(fmt.Sprintf("Contract fulfilled! Delivered %d fish.", n), false)
				default:
					m.setFlash(fmt.Sprintf("Delivered %d fish; %d still owed.", n, e.c.Remaining()-n), false)
				}
			}
			m.clampCursor(len(m.contractEntries()))
			m.save()
		case "x":
			if len(entries) == 0 {
				return m, nil
			}
			e := entries[min(m.cursor(), len(entries)-1)]
			if e.offer {
				return m, nil
			}
			if err := m.g.AbandonContract(e.index); err != nil {
				m.setFlash(err.Error(), true)
				return m, nil
			}
			m.setFlash("Contract abandoned.", true)
			m.clampCursor(len(m.contractEntries()))
			m.save()
		}
	}
	return m, nil
}

func (m Model) logHints() string {
	switch m.tab {
	case 0:
		return hints("←→", "tab", "↑↓", "select", "Enter", "accept quest", "Esc", "back")
	case 1:
		return hints("←→", "tab", "↑↓", "select", "Enter", "accept / deliver", "X", "abandon", "Esc", "back")
	}
	return hints("←→", "tab", "Esc", "back")
}

func (m Model) logTabBar() string {
	var parts []string
	for i, t := range logTabs {
		if i == m.tab {
			parts = append(parts, sSel.Reverse(true).Render(" "+t+" "))
		} else {
			parts = append(parts, sDim.Render(" "+t+" "))
		}
	}
	return strings.Join(parts, " ")
}

func (m Model) viewLog(w, h int) string {
	title := "Logbook"
	if m.g.HasService(world.ServiceMarket) {
		title = "Notice board & logbook — " + m.g.LocationName()
	}
	var body string
	switch m.tab {
	case 0:
		body = m.viewQuests(w-4, h-4)
	case 1:
		body = m.viewContracts(w-4, h-4)
	default:
		body = m.viewReputation()
	}
	return panel(title, m.logTabBar()+"\n\n"+body, min(w, 100))
}

func (m Model) viewQuests(w, h int) string {
	g := m.g
	entries := m.questEntries()
	if len(entries) == 0 {
		return sDim.Render(fmt.Sprintf("No quests in progress. Completed: %d. Visit other ports' notice boards for more.", g.Quests.Completed()))
	}
	ctx := g.QuestContext()
	cur := min(m.cursor(), len(entries)-1)
	listW := min(36, w/2)
	var list strings.Builder
	start, end := window(len(entries), cur, max(3, h-3))
	for i := start; i < end; i++ {
		e := entries[i]
		tag := "  "
		switch {
		case e.offered:
			tag = sGold.Render("! ")
		case g.Quests.Status(e.q.ID) == quests.StatusReady:
			tag = sGood.Render("✓ ")
		}
		label := trunc(e.q.Title, listW-4)
		if i == cur {
			list.WriteString(sSel.Render("▶") + tag + sSel.Render(label) + "\n")
		} else {
			list.WriteString(" " + tag + label + "\n")
		}
	}
	list.WriteString("\n" + sDim.Render(fmt.Sprintf("Completed: %d", g.Quests.Completed())))

	e := entries[cur]
	q := e.q
	var d strings.Builder
	d.WriteString(sText.Bold(true).Render(q.Title) + "\n")
	d.WriteString(lipgloss.NewStyle().Width(max(20, w-listW-3)).Foreground(colDim).Render(q.Description) + "\n\n")
	st := g.Quests.States[q.ID]
	for i, o := range q.Objectives {
		mark, prog := "○", ""
		if st != nil {
			prog = quests.ProgressText(q, st, i, ctx)
			if quests.ObjectiveDone(q, st, i, ctx) {
				mark = sGood.Render("●")
			}
		}
		d.WriteString(fmt.Sprintf("%s %s %s\n", mark, o.Text, sDim.Render(prog)))
	}
	d.WriteString("\n" + sGold.Render(fmt.Sprintf("Reward: %d cr, %d XP", q.Reward.Money, q.Reward.XP)))
	for _, it := range q.Reward.Items {
		d.WriteString(sGold.Render(fmt.Sprintf(", %d × %s", it.Count, m.itemName(equipment.Slot(it.Slot), it.ID))))
	}
	if q.TurnIn != "" {
		if r, ok := g.Content.Atlas.Region(q.TurnIn); ok {
			d.WriteString("\n" + sKey.Render("Hand in at "+r.Name))
		}
	}
	if e.offered {
		d.WriteString("\n\n" + sGood.Render("[Enter] accept this quest"))
	} else if g.Quests.Status(q.ID) == quests.StatusReady {
		d.WriteString("\n\n" + sGood.Render("Objectives complete — return to hand it in."))
	}
	left := lipgloss.NewStyle().Width(listW).Render(strings.TrimRight(list.String(), "\n"))
	return lipgloss.JoinHorizontal(lipgloss.Top, left, " ", d.String())
}

func (m Model) viewContracts(w, h int) string {
	g := m.g
	entries := m.contractEntries()
	var b strings.Builder
	if !g.HasService(world.ServiceMarket) {
		b.WriteString(sDim.Render("Notice boards are only found at ports with a fish market.") + "\n\n")
	}
	if len(entries) == 0 {
		b.WriteString(sDim.Render("No contracts on offer or in hand."))
		return b.String()
	}
	cur := min(m.cursor(), len(entries)-1)
	header := false
	held := false
	for i, e := range entries {
		if e.offer && !header {
			b.WriteString(sDim.Render("ON THE BOARD") + "\n")
			header = true
		}
		if !e.offer && !held {
			if header {
				b.WriteString("\n")
			}
			b.WriteString(sDim.Render(fmt.Sprintf("YOUR CONTRACTS (%d/%d)", len(g.Quests.Contracts), quests.MaxContracts)) + "\n")
			held = true
		}
		c := e.c
		sp, _ := g.Content.Codex.Get(c.Species)
		name := c.Species
		rar := "common"
		if sp != nil {
			name, rar = sp.Name, sp.Rarity
		}
		what := fmt.Sprintf("%d × %s", c.Count, name)
		if c.MinWeight > 0 {
			what += fmt.Sprintf(" (≥ %s)", weightStr(c.MinWeight))
		}
		days := c.Deadline - g.World.Day
		due := fmt.Sprintf("%dd left", days)
		if days <= 1 {
			due = sWarn.Render(due)
		}
		region := c.Region
		if r, ok := g.Content.Atlas.Region(c.Region); ok {
			region = r.Name
		}
		have := 0
		for _, f := range g.Player.Hold {
			if c.Accepts(f) {
				have++
			}
		}
		status := ""
		if !e.offer {
			status = sDim.Render(fmt.Sprintf(" %d/%d delivered, %d in hold", c.Delivered, c.Count, have))
		}
		row := fmt.Sprintf("%-34s %8s  %-14s %s", trunc(what, 34), commas(c.Reward)+" cr", trunc(region, 14), due)
		if i == cur {
			b.WriteString(sSel.Render("▶ ") + rarityStyle(rar).Render(row) + status + "\n")
		} else {
			b.WriteString("  " + rarityStyle(rar).Render(row) + status + "\n")
		}
	}
	e := entries[cur]
	if e.offer {
		b.WriteString("\n" + sDim.Render(fmt.Sprintf("Deliver here by day %d. +%d reputation with %s. Failing costs reputation.", e.c.Deadline, e.c.Rep, g.LocationName())))
	} else if g.World.RegionID == e.c.Region {
		b.WriteString("\n" + sGood.Render("[Enter] deliver qualifying fish from your hold"))
	}
	return strings.TrimRight(b.String(), "\n")
}

func (m Model) viewReputation() string {
	g := m.g
	var b strings.Builder
	b.WriteString(sDim.Render("Fulfil contracts and quests to earn standing with a port. Higher standing means\ndiscounts on tackle, fuel, repairs and fittings, and better-paying contracts.") + "\n\n")
	for _, r := range g.Content.Atlas.Regions {
		if !g.World.Discovered[r.ID] || len(r.Services) == 0 {
			continue
		}
		rep := g.Quests.Rep[r.ID]
		t := quests.TierFor(rep)
		line := fmt.Sprintf("%-16s %-9s %4d", r.Name, t.Name, rep)
		frac := 1.0
		next := "max"
		if n, ok := quests.NextTier(rep); ok {
			frac = float64(rep-t.Min) / float64(n.Min-t.Min)
			next = fmt.Sprintf("%d to %s", n.Min-rep, n.Name)
		}
		b.WriteString(line + " " + bar(frac, 12, colGood) + " " + sDim.Render(fmt.Sprintf("%s · -%.0f%% price · +%.0f%% pay", next, t.Discount*100, t.Bonus*100)) + "\n")
	}
	b.WriteString("\n" + sDim.Render(fmt.Sprintf("Contracts fulfilled: %d   failed: %d", g.Quests.ContractsDone, g.Quests.ContractsFailed)))
	return b.String()
}
