package game

import "strings"

// Piece types
const (
	Empty  = ""
	WPawn  = "wP"
	WRook  = "wR"
	WKnight = "wN"
	WBishop = "wB"
	WQueen = "wQ"
	WKing  = "wK"
	BPawn  = "bP"
	BRook  = "bR"
	BKnight = "bN"
	BBishop = "bB"
	BQueen = "bQ"
	BKing  = "bK"
)

type Board [8][8]string

func NewBoard() Board {
	var b Board
	// Black pieces
	b[0] = [8]string{BRook, BKnight, BBishop, BQueen, BKing, BBishop, BKnight, BRook}
	b[1] = [8]string{BPawn, BPawn, BPawn, BPawn, BPawn, BPawn, BPawn, BPawn}
	// White pieces
	b[6] = [8]string{WPawn, WPawn, WPawn, WPawn, WPawn, WPawn, WPawn, WPawn}
	b[7] = [8]string{WRook, WKnight, WBishop, WQueen, WKing, WBishop, WKnight, WRook}
	return b
}

func IsWhite(piece string) bool {
	return strings.HasPrefix(piece, "w")
}

func IsBlack(piece string) bool {
	return strings.HasPrefix(piece, "b")
}

func PieceColor(piece string) string {
	if IsWhite(piece) {
		return "white"
	}
	if IsBlack(piece) {
		return "black"
	}
	return ""
}
