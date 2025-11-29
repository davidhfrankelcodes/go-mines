package game

import (
	"errors"
	"math/rand"
	"time"
)

var (
	ErrOutOfBounds = errors.New("coordinates out of bounds")
)

type Cell struct {
	Revealed      bool `json:"revealed"`
	Flagged       bool `json:"flagged"`
	Mine          bool `json:"mine"`
	NeighborMines int  `json:"neighbor_mines"`
}

type Board struct {
	Width  int
	Height int
	Mines  int
	Cells  []Cell
}

func NewBoard(w, h, mines int) *Board {
	rand.Seed(time.Now().UnixNano())
	if w <= 0 || h <= 0 {
		return &Board{}
	}
	if mines < 0 {
		mines = 0
	}
	if mines > w*h-1 {
		mines = w*h - 1
	}
	b := &Board{Width: w, Height: h, Mines: mines, Cells: make([]Cell, w*h)}
	// place mines
	placed := 0
	for placed < mines {
		x := rand.Intn(w)
		y := rand.Intn(h)
		idx := b.index(x, y)
		if b.Cells[idx].Mine {
			continue
		}
		b.Cells[idx].Mine = true
		placed++
	}
	// compute neighbor counts
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			idx := b.index(x, y)
			if b.Cells[idx].Mine {
				continue
			}
			count := 0
			for ny := y - 1; ny <= y+1; ny++ {
				for nx := x - 1; nx <= x+1; nx++ {
					if nx == x && ny == y {
						continue
					}
					if b.inBounds(nx, ny) && b.Cells[b.index(nx, ny)].Mine {
						count++
					}
				}
			}
			b.Cells[idx].NeighborMines = count
		}
	}
	return b
}

func (b *Board) inBounds(x, y int) bool {
	return x >= 0 && y >= 0 && x < b.Width && y < b.Height
}

func (b *Board) index(x, y int) int {
	return y*b.Width + x
}

// Reveal returns true if a mine was revealed, and a list of coordinates that are now revealed.
func (b *Board) Reveal(x, y int) (bool, [][2]int, error) {
	if !b.inBounds(x, y) {
		return false, nil, ErrOutOfBounds
	}
	idx := b.index(x, y)
	if b.Cells[idx].Revealed || b.Cells[idx].Flagged {
		return false, nil, nil
	}
	b.Cells[idx].Revealed = true
	if b.Cells[idx].Mine {
		return true, [][2]int{{x, y}}, nil
	}
	revealed := [][2]int{{x, y}}
	// flood fill if zero neighbors
	if b.Cells[idx].NeighborMines == 0 {
		queue := [][2]int{{x, y}}
		for i := 0; i < len(queue); i++ {
			x0, y0 := queue[i][0], queue[i][1]
			for ny := y0 - 1; ny <= y0+1; ny++ {
				for nx := x0 - 1; nx <= x0+1; nx++ {
					if !b.inBounds(nx, ny) {
						continue
					}
					nidx := b.index(nx, ny)
					if b.Cells[nidx].Revealed || b.Cells[nidx].Flagged {
						continue
					}
					b.Cells[nidx].Revealed = true
					revealed = append(revealed, [2]int{nx, ny})
					if b.Cells[nidx].NeighborMines == 0 && !b.Cells[nidx].Mine {
						queue = append(queue, [2]int{nx, ny})
					}
				}
			}
		}
	}
	return false, revealed, nil
}

func (b *Board) ToggleFlag(x, y int) error {
	if !b.inBounds(x, y) {
		return ErrOutOfBounds
	}
	idx := b.index(x, y)
	if b.Cells[idx].Revealed {
		return nil
	}
	b.Cells[idx].Flagged = !b.Cells[idx].Flagged
	return nil
}

// View returns a 2D slice of Cells suitable for JSON encoding; when showMines is false
// mines are hidden unless revealed.
func (b *Board) View(showMines bool) [][]Cell {
	out := make([][]Cell, b.Height)
	for y := 0; y < b.Height; y++ {
		row := make([]Cell, b.Width)
		for x := 0; x < b.Width; x++ {
			c := b.Cells[b.index(x, y)]
			cell := Cell{Revealed: c.Revealed, Flagged: c.Flagged, NeighborMines: c.NeighborMines}
			if showMines && c.Mine {
				cell.Mine = true
			}
			row[x] = cell
		}
		out[y] = row
	}
	return out
}
