package game

import "strings"

type Move struct {
	FromRow int `json:"fromRow"`
	FromCol int `json:"fromCol"`
	ToRow   int `json:"toRow"`
	ToCol   int `json:"toCol"`
}

// IsValidMove checks if a move is valid for the given piece
func IsValidMove(b Board, m Move, currentTurn string) bool {
	piece := b[m.FromRow][m.FromCol]
	if piece == Empty {
		return false
	}
	// Check turn
	if PieceColor(piece) != currentTurn {
		return false
	}
	// Can't capture own piece
	target := b[m.ToRow][m.ToCol]
	if target != Empty && PieceColor(target) == currentTurn {
		return false
	}

	pType := strings.ToUpper(string(piece[1]))
	switch pType {
	case "P":
		return validPawn(b, m, piece)
	case "R":
		return validRook(b, m)
	case "N":
		return validKnight(m)
	case "B":
		return validBishop(b, m)
	case "Q":
		return validRook(b, m) || validBishop(b, m)
	case "K":
		return validKing(m)
	}
	return false
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func validPawn(b Board, m Move, piece string) bool {
	dr := m.ToRow - m.FromRow
	dc := m.ToCol - m.FromCol
	target := b[m.ToRow][m.ToCol]

	if IsWhite(piece) {
		// Move forward (up the board)
		if dc == 0 && dr == -1 && target == Empty {
			return true
		}
		// Initial two-square move
		if dc == 0 && dr == -2 && m.FromRow == 6 && target == Empty && b[m.FromRow-1][m.FromCol] == Empty {
			return true
		}
		// Capture diagonally
		if abs(dc) == 1 && dr == -1 && IsBlack(target) {
			return true
		}
	} else {
		if dc == 0 && dr == 1 && target == Empty {
			return true
		}
		if dc == 0 && dr == 2 && m.FromRow == 1 && target == Empty && b[m.FromRow+1][m.FromCol] == Empty {
			return true
		}
		if abs(dc) == 1 && dr == 1 && IsWhite(target) {
			return true
		}
	}
	return false
}

func validRook(b Board, m Move) bool {
	if m.FromRow != m.ToRow && m.FromCol != m.ToCol {
		return false
	}
	return pathClear(b, m)
}

func validKnight(m Move) bool {
	dr := abs(m.ToRow - m.FromRow)
	dc := abs(m.ToCol - m.FromCol)
	return (dr == 2 && dc == 1) || (dr == 1 && dc == 2)
}

func validBishop(b Board, m Move) bool {
	dr := abs(m.ToRow - m.FromRow)
	dc := abs(m.ToCol - m.FromCol)
	if dr != dc {
		return false
	}
	return pathClear(b, m)
}

func validKing(m Move) bool {
	dr := abs(m.ToRow - m.FromRow)
	dc := abs(m.ToCol - m.FromCol)
	return dr <= 1 && dc <= 1
}

func pathClear(b Board, m Move) bool {
	rowStep := 0
	colStep := 0
	if m.ToRow > m.FromRow {
		rowStep = 1
	} else if m.ToRow < m.FromRow {
		rowStep = -1
	}
	if m.ToCol > m.FromCol {
		colStep = 1
	} else if m.ToCol < m.FromCol {
		colStep = -1
	}
	r, c := m.FromRow+rowStep, m.FromCol+colStep
	for r != m.ToRow || c != m.ToCol {
		if b[r][c] != Empty {
			return false
		}
		r += rowStep
		c += colStep
	}
	return true
}

// ApplyMove applies a move and returns the new board
func ApplyMove(b Board, m Move) Board {
	piece := b[m.FromRow][m.FromCol]
	b[m.ToRow][m.ToCol] = piece
	b[m.FromRow][m.FromCol] = Empty

	// Pawn promotion to Queen
	if piece == WPawn && m.ToRow == 0 {
		b[m.ToRow][m.ToCol] = WQueen
	}
	if piece == BPawn && m.ToRow == 7 {
		b[m.ToRow][m.ToCol] = BQueen
	}
	return b
}

// CheckGameOver returns winner if king is captured
func CheckGameOver(b Board) string {
	wKing, bKing := false, false
	for r := 0; r < 8; r++ {
		for c := 0; c < 8; c++ {
			if b[r][c] == WKing {
				wKing = true
			}
			if b[r][c] == BKing {
				bKing = true
			}
		}
	}
	if !wKing {
		return "black"
	}
	if !bKing {
		return "white"
	}
	return ""
}
