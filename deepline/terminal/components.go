package terminal

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	colAccent = lipgloss.AdaptiveColor{Light: "#00707A", Dark: "#3FC1C9"}
	colDim    = lipgloss.AdaptiveColor{Light: "#6B7280", Dark: "#7C8794"}
	colText   = lipgloss.AdaptiveColor{Light: "#1F2937", Dark: "#D8DEE9"}
	colGold   = lipgloss.AdaptiveColor{Light: "#A16207", Dark: "#F2C14E"}
	colGood   = lipgloss.AdaptiveColor{Light: "#15803D", Dark: "#7BD88F"}
	colWarn   = lipgloss.AdaptiveColor{Light: "#B45309", Dark: "#F5A15A"}
	colBad    = lipgloss.AdaptiveColor{Light: "#B91C1C", Dark: "#FF6B6B"}
	colWater  = lipgloss.AdaptiveColor{Light: "#1D4ED8", Dark: "#4C8DFF"}
	colLand   = lipgloss.AdaptiveColor{Light: "#78716C", Dark: "#6B5B45"}
	colBorder = lipgloss.AdaptiveColor{Light: "#94A3B8", Dark: "#3B4A5A"}
	colIce    = lipgloss.AdaptiveColor{Light: "#0E7490", Dark: "#DDF4FF"}

	sTitle   = lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	sDim     = lipgloss.NewStyle().Foreground(colDim)
	sText    = lipgloss.NewStyle().Foreground(colText)
	sGold    = lipgloss.NewStyle().Foreground(colGold).Bold(true)
	sGood    = lipgloss.NewStyle().Foreground(colGood)
	sWarn    = lipgloss.NewStyle().Foreground(colWarn).Bold(true)
	sBad     = lipgloss.NewStyle().Foreground(colBad).Bold(true)
	sKey     = lipgloss.NewStyle().Foreground(colAccent).Bold(true)
	sSel     = lipgloss.NewStyle().Foreground(colAccent).Bold(true)
	sHeader  = lipgloss.NewStyle().Bold(true).Foreground(colAccent).Border(lipgloss.DoubleBorder(), false, false, true, false).BorderForeground(colBorder)
	sBigWarn = lipgloss.NewStyle().Bold(true).Foreground(colBad).Blink(true)
)

var rarityColors = map[string]lipgloss.AdaptiveColor{
	"common":    {Light: "#4B5563", Dark: "#C0C7D0"},
	"uncommon":  {Light: "#15803D", Dark: "#7BD88F"},
	"rare":      {Light: "#1D4ED8", Dark: "#6CA6FF"},
	"epic":      {Light: "#7E22CE", Dark: "#C792EA"},
	"legendary": {Light: "#C2410C", Dark: "#FFA94D"},
}

func rarityStyle(id string) lipgloss.Style {
	c, ok := rarityColors[id]
	if !ok {
		return sText
	}
	return lipgloss.NewStyle().Foreground(c).Bold(id != "common")
}

// panel draws a titled, bordered box of fixed outer width.
func panel(title, body string, width int) string {
	st := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(colBorder).Padding(0, 1).Width(max(10, width-2))
	if title != "" {
		body = sTitle.Render(strings.ToUpper(title)) + "\n" + body
	}
	return st.Render(body)
}

// bar renders a horizontal gauge filled to frac (0..1).
func bar(frac float64, width int, fill lipgloss.TerminalColor) string {
	frac = math.Max(0, math.Min(1, frac))
	n := int(math.Round(frac * float64(width)))
	return lipgloss.NewStyle().Foreground(fill).Render(strings.Repeat("█", n)) +
		sDim.Render(strings.Repeat("░", width-n))
}

// keyHint formats "[key] label".
func keyHint(key, label string) string { return sKey.Render("["+key+"]") + " " + sDim.Render(label) }

func hints(pairs ...string) string {
	var parts []string
	for i := 0; i+1 < len(pairs); i += 2 {
		parts = append(parts, keyHint(pairs[i], pairs[i+1]))
	}
	return strings.Join(parts, "  ")
}

func money(n int) string { return sGold.Render(commas(n) + " cr") }

func commas(n int) string {
	s := fmt.Sprintf("%d", n)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

func weightStr(kg float64) string {
	if kg < 1 {
		return fmt.Sprintf("%.0f g", kg*1000)
	}
	return fmt.Sprintf("%.2f kg", kg)
}

// menuList renders selectable lines with a cursor.
func menuList(items []string, cursor int) string {
	var b strings.Builder
	for i, it := range items {
		if i == cursor {
			b.WriteString(sSel.Render("▶ " + it))
		} else {
			b.WriteString("  " + it)
		}
		if i < len(items)-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// window keeps the cursor visible in a list taller than the space for it.
func window(n, cursor, height int) (start, end int) {
	if n <= height {
		return 0, n
	}
	start = max(0, min(cursor-height/2, n-height))
	return start, start + height
}

func hullColor(frac float64) lipgloss.TerminalColor {
	switch {
	case frac < 0.3:
		return colBad
	case frac < 0.6:
		return colWarn
	}
	return colGood
}

func fishArt(kg float64) string {
	switch {
	case kg < 1:
		return "   ><(((º>"
	case kg < 15:
		return "     _,/|_\n ><((((___°>\n      `\\|"
	default:
		return "          __/|___\n   _.--''        `'-.\n ><_       ((((     °>\n    `'--.._____..--'\n            \\|"
	}
}
