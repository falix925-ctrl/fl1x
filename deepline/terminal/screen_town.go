package terminal

import (
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"deepline/economy"
	"deepline/equipment"
	"deepline/world"
)

// ---------------------------------------------------------- hold/market ----

func (m Model) keyHold(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	hold := m.g.Player.Hold
	switch k.String() {
	case "up", "w", "k":
		m.moveCursor(-1, len(hold))
	case "down", "s", "j":
		m.moveCursor(1, len(hold))
	case "enter", " ":
		if len(hold) == 0 {
			return m, nil
		}
		name := m.speciesName(hold[m.cursor()].SpeciesID)
		price, err := m.g.Sell(m.cursor())
		if err != nil {
			m.setFlash(err.Error(), true)
			return m, nil
		}
		m.g.Logf("Sold a %s for %d cr.", name, price)
		m.setFlash(fmt.Sprintf("Sold %s for %d cr.", name, price), false)
		m.clampCursor(len(m.g.Player.Hold))
		m.save()
	case "a":
		if !m.g.HasService(world.ServiceMarket) {
			m.setFlash("No fish buyer here — sail to a port to sell.", true)
			return m, nil
		}
		n, total := m.g.SellAll()
		if n == 0 {
			m.setFlash("Your hold is empty.", true)
		} else {
			m.setFlash(fmt.Sprintf("Sold %d fish for %d cr.", n, total), false)
		}
		m.clampCursor(0)
		m.save()
	case "x":
		if len(hold) == 0 {
			return m, nil
		}
		if err := m.g.Release(m.cursor()); err != nil {
			m.setFlash(err.Error(), true)
		}
		m.clampCursor(len(m.g.Player.Hold))
		m.save()
	case "esc", "q":
		m.go_(scrHub)
	}
	return m, nil
}

func (m *Model) clampCursor(n int) {
	m.cursors[m.scr] = max(0, min(m.cursors[m.scr], n-1))
}

func (m Model) speciesName(id string) string {
	if s, ok := m.content.Codex.Get(id); ok {
		return s.Name
	}
	return id
}

func (m Model) viewHold(w, h int) string {
	p := m.g.Player
	codex := m.content.Codex
	hot := economy.HotSpecies(codex, m.g.World.Day)
	var b strings.Builder
	fmt.Fprintf(&b, "Today's hot catch: %s %s\n\n", sGold.Render(m.speciesName(hot)), sDim.Render("(+50%)"))
	if len(p.Hold) == 0 {
		b.WriteString(sDim.Render("Your hold is empty. Go catch something!"))
		return panel(m.holdTitle(), b.String(), w)
	}
	fmt.Fprintf(&b, "%s\n", sDim.Render(fmt.Sprintf("  %-22s %9s %8s %-8s %9s", "FISH", "WEIGHT", "LENGTH", "STATE", "PRICE")))
	total := 0
	start, end := window(len(p.Hold), m.cursor(), max(3, h-9))
	for i, c := range p.Hold {
		price := m.g.Quote(c)
		total += price
		if i < start || i >= end {
			continue
		}
		sp, _ := codex.Get(c.SpeciesID)
		name := sp.Name
		if mut, ok := codex.Mutation(c.Mutation); ok {
			name = mut.Name + " " + name
		}
		if c.SpeciesID == hot {
			name += " ♨"
		}
		row := fmt.Sprintf("%-22s %9s %6.1fcm %-8s %9s", trunc(name, 22), weightStr(c.Weight), c.Length, c.Condition, commas(price)+" cr")
		if i == m.cursor() {
			b.WriteString(sSel.Render("▶ "+row) + "\n")
		} else {
			b.WriteString("  " + rarityStyle(sp.Rarity).Render(row) + "\n")
		}
	}
	if m.g.HasService(world.ServiceMarket) {
		fmt.Fprintf(&b, "\nHold value: %s  %s", money(total), sDim.Render("(selling many of one species lowers its price; fish from other waters fetch +20%)"))
	} else {
		fmt.Fprintf(&b, "\nEstimated value: %s  %s", money(total), sWarn.Render("No fish buyer here — sail to a port to sell."))
	}
	return panel(m.holdTitle(), b.String(), w)
}

func (m Model) holdTitle() string {
	p := m.g.Player
	if m.g.HasService(world.ServiceMarket) {
		return fmt.Sprintf("Fish hold & market — %d/%d", len(p.Hold), p.HoldCapacity)
	}
	return fmt.Sprintf("Fish hold — %d/%d", len(p.Hold), p.HoldCapacity)
}

func trunc(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

// ------------------------------------------------------------------ shop ----

func (m Model) keyShop(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	slot := equipment.Slots[m.tab]
	items := m.shopItems(slot)
	switch k.String() {
	case "left", "a":
		m.tab = (m.tab - 1 + len(equipment.Slots)) % len(equipment.Slots)
		m.cursors[scrShop] = 0
	case "right", "d", "tab":
		m.tab = (m.tab + 1) % len(equipment.Slots)
		m.cursors[scrShop] = 0
	case "up", "w", "k":
		m.moveCursor(-1, len(items))
	case "down", "s", "j":
		m.moveCursor(1, len(items))
	case "enter", " ":
		msg, err := m.g.Buy(slot, items[m.cursor()].ID)
		if err != nil {
			m.setFlash("Can't buy: "+err.Error(), true)
			return m, nil
		}
		m.setFlash(msg, false)
		m.save()
	case "esc", "q":
		m.go_(scrHub)
	}
	return m, nil
}

func (m Model) tabs() string {
	var parts []string
	for i, s := range equipment.Slots {
		if i == m.tab {
			parts = append(parts, sSel.Reverse(true).Render(" "+s.Title()+" "))
		} else {
			parts = append(parts, sDim.Render(" "+s.Title()+" "))
		}
	}
	return strings.Join(parts, " ")
}

func (m Model) viewShop(w, h int) string {
	p := m.g.Player
	cat := m.content.Equipment
	slot := equipment.Slots[m.tab]
	items := m.shopItems(slot)
	discount := m.g.Discount()
	var b strings.Builder
	b.WriteString(m.tabs() + "\n\n")
	for i, it := range items {
		var tag string
		switch {
		case slot == equipment.SlotBait:
			tag = sDim.Render(fmt.Sprintf("have %d", p.Bait[it.ID]))
		case p.Equipped[slot] == it.ID:
			tag = sGood.Render("equipped")
		case p.Owned[it.ID]:
			tag = sDim.Render("owned")
		case p.Level < it.MinLevel:
			tag = sBad.Render(fmt.Sprintf("needs Lv %d", it.MinLevel))
		}
		cost := economy.Price(it.Price, discount) // what Buy will charge
		price := commas(cost) + " cr"
		if cost == 0 {
			price = "—"
		}
		row := fmt.Sprintf("%-22s %10s  ", it.Name, price)
		if i == m.cursor() {
			b.WriteString(sSel.Render("▶ "+row) + tag + "\n")
		} else {
			b.WriteString("  " + sText.Render(row) + tag + "\n")
		}
	}
	if len(items) > 0 {
		it := items[m.cursor()]
		b.WriteString("\n" + sText.Bold(true).Render(it.Name) + "\n")
		b.WriteString(sKey.Render(cat.StatLine(slot, it.ID)) + "\n")
		b.WriteString(sDim.Render(it.Description) + "\n")
		if slot != equipment.SlotBait {
			b.WriteString("\n" + sDim.Render("Currently: "+cat.StatLine(slot, p.Equipped[slot])))
		}
	}
	return panel(m.g.LocationName()+" Tackle & Bait", b.String(), min(w, 80))
}

// ------------------------------------------------------------- equipment ----

func (m Model) ownedIn(slot equipment.Slot) []string {
	var ids []string
	for _, it := range m.content.Equipment.Items(slot) {
		if (slot == equipment.SlotBait && m.g.Player.Bait[it.ID] > 0) || (slot != equipment.SlotBait && m.g.Player.Owned[it.ID]) {
			ids = append(ids, it.ID)
		}
	}
	return ids
}

func (m Model) keyEquip(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.String() {
	case "up", "w", "k":
		m.moveCursor(-1, len(equipment.Slots))
	case "down", "s", "j":
		m.moveCursor(1, len(equipment.Slots))
	case "left", "right", "a", "d", "enter", " ":
		slot := equipment.Slots[m.cursor()]
		owned := m.ownedIn(slot)
		if len(owned) == 0 {
			m.setFlash("You don't own anything for that slot.", true)
			return m, nil
		}
		i := slices.Index(owned, m.g.Player.Equipped[slot])
		if k.String() == "left" || k.String() == "a" {
			i--
		} else {
			i++
		}
		i = (i + len(owned)) % len(owned)
		if err := m.g.Equip(slot, owned[i]); err != nil {
			m.setFlash(err.Error(), true)
		}
	case "esc", "q":
		m.save()
		m.go_(scrHub)
	}
	return m, nil
}

func (m Model) itemName(slot equipment.Slot, id string) string {
	for _, it := range m.content.Equipment.Items(slot) {
		if it.ID == id {
			return it.Name
		}
	}
	return "—"
}

func (m Model) viewEquip(w, h int) string {
	p := m.g.Player
	cat := m.content.Equipment
	var b strings.Builder
	for i, slot := range equipment.Slots {
		id := p.Equipped[slot]
		name := m.itemName(slot, id)
		if slot == equipment.SlotBait {
			if _, ok := p.ActiveBait(); !ok {
				name = sWarn.Render("none left")
			} else {
				name = fmt.Sprintf("%s ×%d", name, p.Bait[id])
			}
		}
		n := len(m.ownedIn(slot))
		head := fmt.Sprintf("%-6s %s", strings.ToUpper(string(slot)), name)
		if n > 1 {
			head += sDim.Render(fmt.Sprintf("   ◀ %d owned ▶", n))
		}
		if i == m.cursor() {
			b.WriteString(sSel.Render("▶ ") + head + "\n")
		} else {
			b.WriteString("  " + head + "\n")
		}
		b.WriteString("         " + sDim.Render(cat.StatLine(slot, id)) + "\n\n")
	}
	t := m.g.Tackle()
	b.WriteString(sDim.Render(fmt.Sprintf("Line breaks at %.0f kg of force. Drag slips at %.0f%% tension. Hook window ×%.2f.",
		t.Line.Strength, t.Reel.Drag*100, t.Hook.Hookset)))
	return panel("Equipment", b.String(), min(w, 80))
}

// --------------------------------------------------------------- bestiary --

func (m Model) keyBestiary(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	n := len(m.content.Codex.Species)
	if m.tab == 1 {
		n = len(m.content.Leviathans.Leviathans)
	}
	switch k.String() {
	case "left", "right", "a", "d", "tab":
		m.tab = 1 - m.tab
		m.cursors[scrBestiary] = 0
	case "up", "w", "k":
		m.moveCursor(-1, n)
	case "down", "s", "j":
		m.moveCursor(1, n)
	case "esc", "q":
		m.go_(scrHub)
	}
	return m, nil
}

func (m Model) viewBestiary(w, h int) string {
	if m.tab == 1 {
		return m.viewLeviathanBestiary(w, h)
	}
	codex := m.content.Codex
	best := m.g.Player.Bestiary
	listW := 30
	var lb strings.Builder
	start, end := window(len(codex.Species), m.cursor(), max(3, h-4))
	for i := start; i < end; i++ {
		s := codex.Species[i]
		var label string
		switch {
		case best.Discovered(s.ID):
			label = rarityStyle(s.Rarity).Render(trunc(s.Name, 22))
		case best.Seen(s.ID):
			label = sDim.Render(trunc(s.Name, 20) + " ?")
		default:
			label = sDim.Render("? ? ? ? ?")
		}
		num := sDim.Render(fmt.Sprintf("%02d ", i+1))
		if i == m.cursor() {
			lb.WriteString(sSel.Render("▶") + num + label + "\n")
		} else {
			lb.WriteString(" " + num + label + "\n")
		}
	}
	list := panel(fmt.Sprintf("Bestiary %d/%d", best.Count(), len(codex.Species)), strings.TrimRight(lb.String(), "\n"), listW)

	s := codex.Species[m.cursor()]
	var d strings.Builder
	if e, ok := best[s.ID]; ok && e.Caught > 0 {
		fmt.Fprintf(&d, "%s\n%s\n%s\n\n", rarityStyle(s.Rarity).Render(s.Name), sDim.Render(s.Scientific), rarityStyle(s.Rarity).Render(codex.Rarity(s.Rarity).Name))
		fmt.Fprintf(&d, "%s\n\n", sText.Render(s.Description))
		fmt.Fprintf(&d, "Caught       %d  (hooked %d)\n", e.Caught, e.Hooked)
		fmt.Fprintf(&d, "Heaviest     %s\n", weightStr(e.Heaviest))
		fmt.Fprintf(&d, "Longest      %.1f cm\n", e.Longest)
		fmt.Fprintf(&d, "Size range   %s – %s\n", weightStr(s.Weight[0]), weightStr(s.Weight[1]))
		fmt.Fprintf(&d, "Depth        %.0f–%.0f m\n", s.Depth[0], s.Depth[1])
		fmt.Fprintf(&d, "Habitat      %s\n", strings.Join(s.Habitats, ", "))
		fmt.Fprintf(&d, "Diet         %s\n", strings.Join(s.Diet, ", "))
		if len(s.Times) > 0 {
			fmt.Fprintf(&d, "Active       %s\n", strings.Join(s.Times, ", "))
		}
		if len(s.Weather) > 0 {
			fmt.Fprintf(&d, "Weather      %s\n", strings.Join(s.Weather, ", "))
		}
		spot := e.FirstSpot
		if r, ok := m.content.Atlas.Region(e.FirstRegion); ok {
			if sp, ok := r.Spot(e.FirstSpot); ok {
				spot = sp.Name + ", " + r.Name
			}
		}
		fmt.Fprintf(&d, "First caught Day %d at %s\n", e.FirstDay, spot)
		if len(e.Variants) > 0 {
			var names []string
			for _, v := range e.Variants {
				if mut, ok := codex.Mutation(v); ok {
					names = append(names, mut.Name)
				}
			}
			fmt.Fprintf(&d, "Variants     %s\n", sGold.Render(strings.Join(names, ", ")))
		}
	} else {
		title := "Undiscovered species"
		if best.Seen(s.ID) {
			title = s.Name + " (hooked, never landed)"
		}
		fmt.Fprintf(&d, "%s\n\n", sWarn.Render(title))
		fmt.Fprintf(&d, "%s\n%s\n", sDim.Render("Angler's rumour:"), sText.Render("“"+s.Hint+"”"))
	}
	detail := panel("", strings.TrimRight(d.String(), "\n"), max(30, min(w-listW-1, 60)))
	return lipgloss.JoinHorizontal(lipgloss.Top, list, " ", detail)
}

// shopItems lists what the tackle shop sells in a slot (crafted gear is
// made at the workshop instead).
func (m Model) shopItems(slot equipment.Slot) []equipment.Base {
	var out []equipment.Base
	for _, it := range m.content.Equipment.Items(slot) {
		if !it.CraftOnly {
			out = append(out, it)
		}
	}
	return out
}

func slotOf(s string) equipment.Slot { return equipment.Slot(s) }

func (m Model) viewLeviathanBestiary(w, h int) string {
	levs := m.content.Leviathans.Leviathans
	cur := min(m.cursor(), len(levs)-1)
	var list strings.Builder
	for i, l := range levs {
		rec := m.g.Player.Leviathans[l.ID]
		label := sDim.Render("? ? ? ? ?")
		switch {
		case rec != nil && rec.Defeats > 0:
			label = sGold.Render(trunc(l.Name, 22))
		case rec != nil && rec.Sightings > 0:
			label = sWarn.Render(trunc(l.Name, 20) + " ?")
		}
		if i == cur {
			list.WriteString(sSel.Render("▶ ") + label + "\n")
		} else {
			list.WriteString("  " + label + "\n")
		}
	}
	listPanel := panel("Leviathans", strings.TrimRight(list.String(), "\n"), 30)

	l := levs[cur]
	rec := m.g.Player.Leviathans[l.ID]
	region := l.Region
	if r, ok := m.content.Atlas.Region(l.Region); ok {
		region = r.Name
	}
	var d strings.Builder
	switch {
	case rec != nil && (rec.Defeats > 0 || rec.Sightings > 0):
		d.WriteString(sGold.Render(l.FullName()) + "\n" + sDim.Render(region) + "\n\n")
		d.WriteString(sText.Render(l.Description) + "\n\n")
		d.WriteString(fmt.Sprintf("Hunts %d   Hooked %d   Defeated %d\n", rec.Attempts, rec.Sightings, rec.Defeats))
		if rec.Defeats > 0 {
			d.WriteString(fmt.Sprintf("First defeated on day %d, best finish with %d%% hull\n", rec.FirstDay, rec.BestHull))
		}
		d.WriteString("\n" + sDim.Render(l.Lore))
	default:
		d.WriteString(sWarn.Render("An unknown leviathan") + "\n\n")
		d.WriteString(sDim.Render("Sailors' tales:") + "\n" + sText.Render("“"+l.Lore+"”") + "\n\n" + sDim.Render("Said to haunt: "+region))
	}
	detail := panel("", d.String(), max(30, min(w-31, 60)))
	return lipgloss.JoinHorizontal(lipgloss.Top, listPanel, " ", detail)
}
