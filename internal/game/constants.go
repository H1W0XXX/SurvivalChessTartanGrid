package game

// Piece Constants
const (
	Empty = 0
	WP, WN, WB, WR, WQ, WK = 1, 2, 3, 4, 5, 6
	BP, BN, BB, BR, BQ, BK = -1, -2, -3, -4, -5, -6
)

// PieceValues for AI Evaluation
var PieceValues = map[int8]int{
	WP: 100, WN: 320, WB: 330, WR: 500, WQ: 900, WK: 400,
	BP: -100, BN: -320, BB: -330, BR: -500, BQ: -900, BK: -400,
}
