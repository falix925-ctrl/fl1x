package world

import (
	"container/heap"
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

// Point is a tile coordinate on the world chart. Y grows southward.
type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

func (p Point) Add(dx, dy int) Point { return Point{p.X + dx, p.Y + dy} }

// Terrain describes a kind of chart tile and the boat tier it needs.
type Terrain struct {
	Char    string `json:"char"`
	Name    string `json:"name"`
	MinTier int    `json:"minTier"`
	Spot    *Spot  `json:"spot,omitempty"` // open-water fishing here, if any
}

// SeaEvent is a random find while sailing.
type SeaEvent struct {
	ID     string  `json:"id"`
	Chance float64 `json:"chance"` // per tile sailed
	Text   string  `json:"text"`
	Money  [2]int  `json:"money,omitempty"`
}

// Current is a rectangular zone of moving water, in knots.
type Current struct {
	Name   string     `json:"name"`
	Rect   [4]int     `json:"rect"` // x0, y0, x1, y1 inclusive
	Vector [2]float64 `json:"vector"`
}

func (c *Current) contains(p Point) bool {
	return p.X >= c.Rect[0] && p.Y >= c.Rect[1] && p.X <= c.Rect[2] && p.Y <= c.Rect[3]
}

// Knots is the current's strength.
func (c *Current) Knots() float64 { return math.Hypot(c.Vector[0], c.Vector[1]) }

// Heading is the compass direction the current flows toward.
func (c *Current) Heading() string {
	_, compass := bearing(0, 0, c.Vector[0], c.Vector[1])
	return compass
}

// Landmark is a discoverable point of interest.
type Landmark struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Pos         [2]int `json:"pos"`
	Reward      int    `json:"reward"`
	XP          int    `json:"xp"`
	Description string `json:"description"`
}

// Point returns the landmark's position.
func (l *Landmark) Point() Point { return Point{l.Pos[0], l.Pos[1]} }

// Chart is the world map: terrain grid, currents and landmarks.
type Chart struct {
	TileNm    float64    `json:"tileNm"`
	Terrain   []Terrain  `json:"terrain"`
	Rows      []string   `json:"chart"`
	Currents  []Current  `json:"currents"`
	Landmarks []Landmark `json:"landmarks"`
	SeaEvents []SeaEvent `json:"seaEvents"`

	terrain map[byte]*Terrain
}

// LoadChart parses and validates the world chart.
func LoadChart(raw []byte) (*Chart, error) {
	var c Chart
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("parse world: %w", err)
	}
	if c.TileNm <= 0 || len(c.Rows) == 0 {
		return nil, fmt.Errorf("world: need tileNm and chart rows")
	}
	c.terrain = map[byte]*Terrain{}
	for i := range c.Terrain {
		t := &c.Terrain[i]
		if len(t.Char) != 1 {
			return nil, fmt.Errorf("world: terrain char %q must be one ASCII character", t.Char)
		}
		c.terrain[t.Char[0]] = t
	}
	w := len(c.Rows[0])
	for y, row := range c.Rows {
		if len(row) != w {
			return nil, fmt.Errorf("world: chart row %d has width %d, want %d", y, len(row), w)
		}
		for x := 0; x < len(row); x++ {
			if c.terrain[row[x]] == nil {
				return nil, fmt.Errorf("world: unknown terrain %q at %d,%d", row[x], x, y)
			}
		}
	}
	for _, l := range c.Landmarks {
		if !c.InBounds(l.Point()) {
			return nil, fmt.Errorf("landmark %q is off the chart", l.ID)
		}
	}
	return &c, nil
}

func (c *Chart) W() int { return len(c.Rows[0]) }
func (c *Chart) H() int { return len(c.Rows) }

// InBounds reports whether p lies on the chart.
func (c *Chart) InBounds(p Point) bool { return p.X >= 0 && p.Y >= 0 && p.X < c.W() && p.Y < c.H() }

// Char returns the raw terrain character at p.
func (c *Chart) Char(p Point) byte { return c.Rows[p.Y][p.X] }

// TerrainAt returns the terrain at p.
func (c *Chart) TerrainAt(p Point) *Terrain { return c.terrain[c.Char(p)] }

// Passable reports whether a boat of the given tier can enter p.
func (c *Chart) Passable(p Point, tier int) bool {
	return c.InBounds(p) && c.TerrainAt(p).MinTier <= tier
}

// CanStep reports whether a boat can move between two adjacent tiles. A
// diagonal move may not squeeze between two impassable tiles.
func (c *Chart) CanStep(a, b Point, tier int) bool {
	dx, dy := b.X-a.X, b.Y-a.Y
	if max(abs(dx), abs(dy)) != 1 || !c.Passable(b, tier) {
		return false
	}
	if dx != 0 && dy != 0 && !c.Passable(Point{a.X + dx, a.Y}, tier) && !c.Passable(Point{a.X, a.Y + dy}, tier) {
		return false
	}
	return true
}

// CurrentAt returns the current flowing at p, if any.
func (c *Chart) CurrentAt(p Point) (*Current, bool) {
	for i := range c.Currents {
		if c.Currents[i].contains(p) {
			return &c.Currents[i], true
		}
	}
	return nil, false
}

// StepNm is the length of one move between adjacent tiles.
func (c *Chart) StepNm(a, b Point) float64 {
	if a.X != b.X && a.Y != b.Y {
		return c.TileNm * math.Sqrt2
	}
	return c.TileNm
}

// DistanceNm is the straight-line distance between two points.
func (c *Chart) DistanceNm(a, b Point) float64 {
	return math.Hypot(float64(b.X-a.X), float64(b.Y-a.Y)) * c.TileNm
}

// Bearing returns the compass bearing in degrees and as a point name.
func Bearing(from, to Point) (float64, string) {
	return bearing(float64(from.X), float64(from.Y), float64(to.X), float64(to.Y))
}

func bearing(x0, y0, x1, y1 float64) (float64, string) {
	if x0 == x1 && y0 == y1 {
		return 0, "—"
	}
	deg := math.Mod(math.Atan2(x1-x0, y0-y1)*180/math.Pi+360, 360)
	return deg, compass[int(math.Round(deg/45))%8]
}

// Path finds the shortest navigable route from a to b (excluding a).
func (c *Chart) Path(a, b Point, tier int) ([]Point, bool) {
	if !c.InBounds(a) || !c.Passable(b, tier) {
		return nil, false
	}
	if a == b {
		return nil, true
	}
	w := c.W()
	idx := func(p Point) int { return p.Y*w + p.X }
	dist := make([]float64, w*c.H())
	prev := make([]int, w*c.H())
	for i := range dist {
		dist[i], prev[i] = math.Inf(1), -1
	}
	dist[idx(a)] = 0
	pq := &pathQueue{{a, 0}}
	for pq.Len() > 0 {
		cur := heap.Pop(pq).(pathNode)
		if cur.p == b {
			break
		}
		if cur.d > dist[idx(cur.p)] {
			continue
		}
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				n := cur.p.Add(dx, dy)
				if (dx == 0 && dy == 0) || !c.CanStep(cur.p, n, tier) {
					continue
				}
				nd := cur.d + c.StepNm(cur.p, n)
				if nd < dist[idx(n)] {
					dist[idx(n)], prev[idx(n)] = nd, idx(cur.p)
					heap.Push(pq, pathNode{n, nd})
				}
			}
		}
	}
	if math.IsInf(dist[idx(b)], 1) {
		return nil, false
	}
	var path []Point
	for i := idx(b); i != idx(a); i = prev[i] {
		path = append(path, Point{i % w, i / w})
	}
	for l, r := 0, len(path)-1; l < r; l, r = l+1, r-1 {
		path[l], path[r] = path[r], path[l]
	}
	return path, true
}

type pathNode struct {
	p Point
	d float64
}
type pathQueue []pathNode

func (q pathQueue) Len() int           { return len(q) }
func (q pathQueue) Less(i, j int) bool { return q[i].d < q[j].d }
func (q pathQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *pathQueue) Push(x any)        { *q = append(*q, x.(pathNode)) }
func (q *pathQueue) Pop() any {
	old := *q
	n := old[len(old)-1]
	*q = old[:len(old)-1]
	return n
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// ------------------------------------------------------------------ fog ----

// Fog records which chart tiles the player has seen, as rows of '0'/'1'.
type Fog []string

// NewFog creates an all-unseen fog for a chart.
func NewFog(c *Chart) Fog {
	f := make(Fog, c.H())
	for y := range f {
		f[y] = strings.Repeat("0", c.W())
	}
	return f
}

// Seen reports whether p has been seen.
func (f Fog) Seen(p Point) bool {
	return p.Y >= 0 && p.Y < len(f) && p.X >= 0 && p.X < len(f[p.Y]) && f[p.Y][p.X] == '1'
}

// Reveal marks every tile within radius of center as seen.
func (f Fog) Reveal(center Point, radius int) {
	for y := center.Y - radius; y <= center.Y+radius; y++ {
		if y < 0 || y >= len(f) {
			continue
		}
		row := []byte(f[y])
		for x := center.X - radius; x <= center.X+radius; x++ {
			if x < 0 || x >= len(row) {
				continue
			}
			if (x-center.X)*(x-center.X)+(y-center.Y)*(y-center.Y) <= radius*radius+radius {
				row[x] = '1'
			}
		}
		f[y] = string(row)
	}
}

// Valid reports whether the fog matches the chart's dimensions.
func (f Fog) Valid(c *Chart) bool {
	if len(f) != c.H() {
		return false
	}
	for _, row := range f {
		if len(row) != c.W() {
			return false
		}
	}
	return true
}
