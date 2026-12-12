package wordhunt

const (
	// Size is the number of rows and of columns.
	Size  = 4
	cells = Size * Size
)

// Grid is the sixteen upper-case letters, row by row.
type Grid [cells]byte

// Adjacent reports whether two cells touch, diagonals included.
func Adjacent(a, b int) bool {
	dr, dc := a/Size-b/Size, a%Size-b%Size
	return a != b && dr >= -1 && dr <= 1 && dc >= -1 && dc <= 1
}

// Traceable reports whether word can be spelled by a path of touching cells,
// each used once.
func (g Grid) Traceable(word string) bool {
	if word == "" || len(word) > cells {
		return false
	}
	var used [cells]bool
	var walk func(cell, i int) bool
	walk = func(cell, i int) bool {
		if g[cell] != word[i] {
			return false
		}
		if i == len(word)-1 {
			return true
		}
		used[cell] = true
		defer func() { used[cell] = false }()
		for next := range g {
			if !used[next] && Adjacent(cell, next) && walk(next, i+1) {
				return true
			}
		}
		return false
	}
	for cell := range g {
		if walk(cell, 0) {
			return true
		}
	}
	return false
}
