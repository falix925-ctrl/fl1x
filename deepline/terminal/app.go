// Package terminal is the Bubble Tea user interface. It only reads game
// state and calls game actions; no gameplay rules live here.
package terminal

import (
	"errors"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"deepline/game"
	"deepline/player"
	"deepline/quests"
)

type screen int

const (
	scrTitle screen = iota
	scrName
	scrHub
	scrSpot
	scrFishing
	scrHold
	scrShop
	scrEquip
	scrBestiary
	scrNav
	scrPort
	scrLog
	scrHunt
	scrWorkshop
)

const (
	minWidth   = 80
	minHeight  = 24
	sidebarW   = 30
	tickPeriod = 100 * time.Millisecond
	tickDT     = 0.1
	maxNameLen = 18
)

type tickMsg struct{ id int }

// Model is the root Bubble Tea model.
type Model struct {
	content  *game.Content
	savePath string
	g        *game.Game

	scr     screen
	w, h    int
	cursors map[screen]int
	tab     int

	hasSave    bool
	confirmNew bool
	nameInput  string

	session *game.Session
	spotID  string
	tickID  int
	frame   int

	voyage *game.Voyage
	hunt   *game.Hunt
	helm   bool // navigation: steering by hand instead of plotting

	flash    string
	flashBad bool
}

// New creates the UI model. loadWarning, if set, is shown on the title screen.
func New(c *game.Content, savePath string, loadWarning string) Model {
	m := Model{content: c, savePath: savePath, cursors: map[screen]int{}}
	m.hasSave = game.SaveExists(savePath)
	if loadWarning != "" {
		m.setFlash(loadWarning, true)
	}
	return m
}

// Run starts the program in the alternate screen.
func Run(c *game.Content, savePath string) error {
	_, err := tea.NewProgram(New(c, savePath, ""), tea.WithAltScreen()).Run()
	return err
}

func (m Model) Init() tea.Cmd { return tea.SetWindowTitle("DEEPLINE — Terminal Fishing RPG") }

func (m *Model) setFlash(msg string, bad bool) { m.flash, m.flashBad = msg, bad }

func (m *Model) save() {
	if m.g == nil {
		return
	}
	if err := m.g.Save(m.savePath); err != nil {
		m.setFlash("Save failed: "+err.Error(), true)
		return
	}
	m.hasSave = true
}

func (m *Model) go_(s screen) {
	m.scr = s
	m.tab = 0
	// Remembered cursors can point past the end of a list that has changed.
	switch s {
	case scrShop:
		m.cursors[s] = 0 // back on the first category
	case scrHold:
		m.clampCursor(len(m.g.Player.Hold))
	}
}

func (m Model) cursor() int { return m.cursors[m.scr] }

func (m *Model) moveCursor(delta, n int) {
	if n <= 0 {
		m.cursors[m.scr] = 0
		return
	}
	c := (m.cursors[m.scr] + delta + n) % n
	m.cursors[m.scr] = c
}

func (m *Model) startTicking() tea.Cmd {
	m.tickID++
	id := m.tickID
	return tea.Tick(tickPeriod, func(time.Time) tea.Msg { return tickMsg{id: id} })
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		return m, nil
	case tickMsg:
		if msg.id != m.tickID {
			return m, nil
		}
		if m.scr == scrNav && m.voyage != nil {
			return m.voyageTick()
		}
		if m.scr == scrHunt && m.hunt != nil && !m.hunt.Done {
			return m.huntTick()
		}
		if m.scr != scrFishing || m.session == nil || m.session.Phase == game.PhaseResult {
			return m, nil
		}
		m.frame++
		m.g.Tick(m.session, tickDT)
		if m.session.Phase == game.PhaseResult {
			m.save()
			return m, nil
		}
		return m, m.startTicking()
	case tea.KeyMsg:
		if msg.Type == tea.KeyCtrlC {
			m.save()
			return m, tea.Quit
		}
		m.flash = ""
		return m.handleKey(msg)
	}
	return m, nil
}

func (m Model) handleKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.scr {
	case scrTitle:
		return m.keyTitle(k)
	case scrName:
		return m.keyName(k)
	case scrHub:
		return m.keyHub(k)
	case scrSpot:
		return m.keySpot(k)
	case scrFishing:
		return m.keyFishing(k)
	case scrHold:
		return m.keyHold(k)
	case scrShop:
		return m.keyShop(k)
	case scrEquip:
		return m.keyEquip(k)
	case scrBestiary:
		return m.keyBestiary(k)
	case scrNav:
		return m.keyNav(k)
	case scrPort:
		return m.keyPort(k)
	case scrLog:
		return m.keyLog(k)
	case scrHunt:
		return m.keyHunt(k)
	case scrWorkshop:
		return m.keyWorkshop(k)
	}
	return m, nil
}

// ----------------------------------------------------------- title/name ----

func (m Model) titleItems() []string {
	if m.hasSave {
		return []string{"Continue", "New game", "Quit"}
	}
	return []string{"New game", "Quit"}
}

func (m Model) keyTitle(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	items := m.titleItems()
	switch k.String() {
	case "up", "w", "k":
		m.moveCursor(-1, len(items))
		m.confirmNew = false
	case "down", "s", "j":
		m.moveCursor(1, len(items))
		m.confirmNew = false
	case "q", "esc":
		return m, tea.Quit
	case "enter", " ":
		switch items[m.cursor()] {
		case "Continue":
			g, warn, err := game.Load(m.content, m.savePath)
			if err != nil {
				msg := "Could not load save: " + err.Error()
				if errors.Is(err, game.ErrCorrupt) {
					msg += " — start a new game to replace it."
				}
				m.setFlash(msg, true)
				return m, nil
			}
			m.g = g
			if warn != "" {
				m.setFlash(warn, true)
			} else {
				m.setFlash(fmt.Sprintf("Welcome back, %s.", g.Player.Name), false)
			}
			m.go_(scrHub)
		case "New game":
			if m.hasSave && !m.confirmNew {
				m.confirmNew = true
				m.setFlash("This will overwrite your existing save. Press Enter again to confirm.", true)
				return m, nil
			}
			m.nameInput = ""
			m.go_(scrName)
		case "Quit":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m Model) keyName(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.Type {
	case tea.KeyEsc:
		m.go_(scrTitle)
	case tea.KeyEnter:
		name := strings.TrimSpace(m.nameInput)
		if name == "" {
			m.setFlash("Every angler needs a name.", true)
			return m, nil
		}
		m.g = game.New(m.content, name)
		m.save()
		m.go_(scrHub)
	case tea.KeyBackspace:
		if r := []rune(m.nameInput); len(r) > 0 {
			m.nameInput = string(r[:len(r)-1])
		}
	case tea.KeyRunes, tea.KeySpace:
		// A space arrives with its rune set, and a paste as many runes at once.
		r := append([]rune(m.nameInput), k.Runes...)
		m.nameInput = string(r[:min(len(r), maxNameLen)])
	}
	return m, nil
}

// ------------------------------------------------------------------ view ----

func (m Model) View() string {
	if m.w == 0 {
		return "Loading…"
	}
	if m.w < minWidth || m.h < minHeight {
		msg := fmt.Sprintf("DEEPLINE needs a terminal of at least %dx%d.\nCurrent size: %dx%d.\n\nEnlarge the window or reduce the font size.", minWidth, minHeight, m.w, m.h)
		return lipgloss.Place(m.w, m.h, lipgloss.Center, lipgloss.Center, sWarn.Render(msg))
	}
	if m.scr == scrTitle || m.scr == scrName || m.g == nil {
		return m.viewTitle()
	}

	header := m.viewHeader()
	footer := m.viewFooter()
	showSidebar := m.w >= 100
	if !showSidebar {
		header = lipgloss.JoinVertical(lipgloss.Left, header, m.compactStatus())
	}
	bodyH := m.h - lipgloss.Height(header) - lipgloss.Height(footer)
	mainW := m.w
	if showSidebar {
		mainW = m.w - sidebarW - 1
	}

	var main string
	switch m.scr {
	case scrHub:
		main = m.viewHub(mainW, bodyH)
	case scrSpot:
		main = m.viewSpot(mainW, bodyH)
	case scrFishing:
		main = m.viewFishing(mainW, bodyH)
	case scrHold:
		main = m.viewHold(mainW, bodyH)
	case scrShop:
		main = m.viewShop(mainW, bodyH)
	case scrEquip:
		main = m.viewEquip(mainW, bodyH)
	case scrBestiary:
		main = m.viewBestiary(mainW, bodyH)
	case scrNav:
		main = m.viewNav(mainW, bodyH)
	case scrPort:
		main = m.viewPort(mainW, bodyH)
	case scrLog:
		main = m.viewLog(mainW, bodyH)
	case scrHunt:
		main = m.viewHunt(mainW, bodyH)
	case scrWorkshop:
		main = m.viewWorkshop(mainW, bodyH)
	}
	body := lipgloss.NewStyle().Width(mainW).Height(bodyH).MaxHeight(bodyH).Render(main)
	if showSidebar {
		side := lipgloss.NewStyle().Width(sidebarW).Height(bodyH).MaxHeight(bodyH).Render(m.viewSidebar(bodyH))
		body = lipgloss.JoinHorizontal(lipgloss.Top, body, " ", side)
	}
	return lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
}

// compactStatus replaces the sidebar on narrow terminals.
func (m Model) compactStatus() string {
	p := m.g.Player
	bait := sWarn.Render("no bait")
	if t := m.g.Tackle(); t.Bait != nil {
		bait = fmt.Sprintf("%s ×%d", t.Bait.Name, p.Bait[t.Bait.ID])
	}
	boat := m.g.Boat()
	return fmt.Sprintf("%s Lv%d │ %s │ Hold %d/%d │ Fuel %.0fL │ Hull %.0f%% │ %s",
		sText.Bold(true).Render(p.Name), p.Level,
		money(p.Money), len(p.Hold), p.HoldCapacity, p.Fuel, p.Hull/boat.Hull*100, bait)
}

func (m Model) viewTitle() string {
	logo := sTitle.Render(strings.Join([]string{
		"██████  ███████ ███████ ██████  ██      ██ ███    ██ ███████",
		"██   ██ ██      ██      ██   ██ ██      ██ ████   ██ ██     ",
		"██   ██ █████   █████   ██████  ██      ██ ██ ██  ██ █████  ",
		"██   ██ ██      ██      ██      ██      ██ ██  ██ ██ ██     ",
		"██████  ███████ ███████ ██      ███████ ██ ██   ████ ███████",
	}, "\n"))
	sub := sDim.Render("~ ~ ~   a terminal fishing RPG   ~ ~ ~")
	var body string
	if m.scr == scrName {
		body = sText.Render("What is your name, angler?") + "\n\n" +
			lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(colAccent).Width(24).Render(m.nameInput+sKey.Render("▌")) +
			"\n\n" + hints("Enter", "begin", "Esc", "back")
	} else {
		body = menuList(m.titleItems(), m.cursor()) + "\n\n" + hints("↑↓", "select", "Enter", "confirm")
	}
	if m.flash != "" {
		st := sGood
		if m.flashBad {
			st = sWarn
		}
		body += "\n\n" + st.Render(m.flash)
	}
	return lipgloss.Place(m.w, m.h, lipgloss.Center, lipgloss.Center,
		lipgloss.JoinVertical(lipgloss.Center, logo, "", sub, "", "", body))
}

func (m Model) viewHeader() string {
	g := m.g
	tide, _ := g.World.Tide()
	title := sTitle.Render("DEEPLINE") + sDim.Render(" │ ") + sText.Render(strings.ToUpper(g.LocationName()))
	left := title + sDim.Render(fmt.Sprintf("  X:%03d Y:%03d", g.World.Pos.X, g.World.Pos.Y))
	right := sText.Render(fmt.Sprintf("Day %d  %s %s", g.World.Day, g.World.Clock(), strings.ToUpper(g.World.TimeOfDay()))) +
		sDim.Render(" │ ") + sText.Render(g.Weather().Name)
	if m.w >= 110 {
		right += sDim.Render(fmt.Sprintf(" │ Wind %s %dkn │ Tide %s", g.World.WindDir, g.World.WindKnots, tide))
	} else {
		right += sDim.Render(" │ Tide " + tide)
	}
	if lipgloss.Width(left)+1+lipgloss.Width(right) > m.w {
		left = title // the navigation screen shows the position too
	}
	gap := max(1, m.w-lipgloss.Width(left)-lipgloss.Width(right))
	return sHeader.Width(m.w).Render(left + strings.Repeat(" ", gap) + right)
}

func (m Model) viewFooter() string {
	var line string
	if m.flash != "" {
		st := sGood
		if m.flashBad {
			st = sWarn
		}
		line = st.Render("» " + m.flash)
	}
	return lipgloss.NewStyle().Width(m.w).Border(lipgloss.NormalBorder(), true, false, false, false).BorderForeground(colBorder).
		Render(m.screenHints() + "\n" + line)
}

func (m Model) screenHints() string {
	switch m.scr {
	case scrHub:
		return hints("↑↓", "select", "Enter", "choose", "N", "navigate", "F", "fish", "L", "logbook", "H", "hold", "B", "bestiary", "Q", "save & quit")
	case scrNav:
		return m.navHints()
	case scrPort:
		return hints("↑↓", "select", "Enter", "buy / do", "Esc", "back")
	case scrLog:
		return m.logHints()
	case scrHunt:
		return m.huntHints()
	case scrWorkshop:
		return hints("↑↓", "recipe", "Enter", "craft", "Esc", "back")
	case scrSpot:
		return hints("↑↓", "spot", "←→", "bait", "Enter", "cast here", "Esc", "back")
	case scrFishing:
		return m.fishingHints()
	case scrHold:
		if !m.g.HasService("market") {
			return hints("↑↓", "select", "X", "release", "Esc", "back")
		}
		return hints("↑↓", "select", "Enter", "sell", "A", "sell all", "X", "release", "Esc", "back")
	case scrShop:
		return hints("←→", "category", "↑↓", "item", "Enter", "buy", "Esc", "back")
	case scrEquip:
		return hints("↑↓", "slot", "←→", "change item", "Esc", "back")
	case scrBestiary:
		return hints("↑↓", "browse", "←→", "species / leviathans", "Esc", "back")
	}
	return ""
}

func (m Model) viewSidebar(height int) string {
	p := m.g.Player
	t := m.g.Tackle()
	need := player.XPForLevel(p.Level)
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", sText.Bold(true).Render(p.Name))
	fmt.Fprintf(&b, "Angler level %d\n", p.Level)
	fmt.Fprintf(&b, "%s %s\n", bar(float64(p.XP)/float64(need), 14, colAccent), sDim.Render(fmt.Sprintf("%d/%d", p.XP, need)))
	fmt.Fprintf(&b, "Balance  %s\n\n", money(p.Money))
	fmt.Fprintf(&b, "%s\n", sDim.Render("BOAT"))
	fmt.Fprintf(&b, "%s\n", p.BoatName)
	holdSt := sText
	if p.HoldFull() {
		holdSt = sBad
	}
	fmt.Fprintf(&b, "Hold %s\n", holdSt.Render(fmt.Sprintf("%d/%d fish", len(p.Hold), p.HoldCapacity)))
	boat := m.g.Boat()
	fmt.Fprintf(&b, "Fuel %s %s\n", bar(p.Fuel/boat.FuelCapacity, 10, colGold), sDim.Render(fmt.Sprintf("%.0fL", p.Fuel)))
	fmt.Fprintf(&b, "Hull %s %s\n\n", bar(p.Hull/boat.Hull, 10, hullColor(p.Hull/boat.Hull)), sDim.Render(fmt.Sprintf("%.0f%%", p.Hull/boat.Hull*100)))
	fmt.Fprintf(&b, "%s\n", sDim.Render("TACKLE"))
	fmt.Fprintf(&b, "%s\n%s\n", t.Rod.Name, t.Reel.Name)
	fmt.Fprintf(&b, "%s (%.0fm)\n%s\n", t.Line.Name, t.Line.Length, t.Hook.Name)
	if t.Bait != nil {
		fmt.Fprintf(&b, "%s ×%d\n\n", t.Bait.Name, p.Bait[t.Bait.ID])
	} else {
		fmt.Fprintf(&b, "%s\n\n", sWarn.Render("No bait (bare hook)"))
	}
	fmt.Fprintf(&b, "%s\n", sDim.Render("RECORDS"))
	fmt.Fprintf(&b, "Species %d/%d\n", p.Bestiary.Count(), len(m.content.Codex.Species))
	fmt.Fprintf(&b, "Landed %d  Lost %d\n", p.Stats.Landed, p.Stats.Lost)
	fmt.Fprintf(&b, "Quests %d  Contracts %d/%d\n", len(m.g.Quests.Active(m.content.Quests)), len(m.g.Quests.Contracts), quests.MaxContracts)
	if p.Stats.BiggestSpecies != "" {
		fmt.Fprintf(&b, "Biggest: %s\n", sDim.Render(weightStr(p.Stats.BiggestKg)+" "+p.Stats.BiggestSpecies))
	}
	return panel("", strings.TrimRight(b.String(), "\n"), sidebarW)
}
