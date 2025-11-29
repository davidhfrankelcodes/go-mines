package game

import "testing"

func TestNewBoardCounts(t *testing.T) {
	b := NewBoard(10, 8, 12)
	if b == nil {
		t.Fatal("board is nil")
	}
	count := 0
	for _, c := range b.Cells {
		if c.Mine {
			count++
		}
	}
	if count != 12 {
		t.Fatalf("expected 12 mines, got %d", count)
	}
	// neighbor counts should be consistent
	for y := 0; y < b.Height; y++ {
		for x := 0; x < b.Width; x++ {
			idx := b.index(x, y)
			if b.Cells[idx].Mine {
				continue
			}
			// recompute
			exp := 0
			for ny := y - 1; ny <= y+1; ny++ {
				for nx := x - 1; nx <= x+1; nx++ {
					if nx == x && ny == y {
						continue
					}
					if b.inBounds(nx, ny) && b.Cells[b.index(nx, ny)].Mine {
						exp++
					}
				}
			}
			if b.Cells[idx].NeighborMines != exp {
				t.Fatalf("neighbor count mismatch at %d,%d: got %d want %d", x, y, b.Cells[idx].NeighborMines, exp)
			}
		}
	}
}

func TestRevealAndFlood(t *testing.T) {
	// small board with zero mines to test flood
	b := NewBoard(5, 4, 0)
	hit, revealed, err := b.Reveal(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	if hit {
		t.Fatal("should not hit mine")
	}
	// all cells should be revealed
	if len(revealed) != 5*4 {
		t.Fatalf("expected %d revealed, got %d", 5*4, len(revealed))
	}
}
