package game

import (
	"math/rand"
)

type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type Move struct {
	From      Point  `json:"from"`
	To        Point  `json:"to"`
	Promo     string `json:"promo,omitempty"`
	IsCapture bool   `json:"isCapture"`
	Score     int    `json:"-"` // Internal AI scoring
}

type GameState struct {
	Board     [64]int8 `json:"-"`
	Turn      int8     `json:"turn"` // 1: White, -1: Black
	EpSquare  int      `json:"epSquare"` // -1 or 0-63
	Status    string   `json:"status"`
	MoveCount int      `json:"moveCount"`
	Hash      uint64   `json:"-"`
}

// Zobrist Table initialization
var zobristTable [64][13]uint64
var zobristTurn uint64

func init() {
	s1 := rand.NewSource(42)
	r := rand.New(s1)
	for i := 0; i < 64; i++ {
		for j := 0; j < 13; j++ {
			zobristTable[i][j] = r.Uint64()
		}
	}
	zobristTurn = r.Uint64()
}

func (g *GameState) UpdateHash(sq int, piece int8) {
	if piece == 0 {
		return
	}
	g.Hash ^= zobristTable[sq][piece+6]
}

func (g *GameState) GetPublicBoard() [8][8]string {
	var b [8][8]string
	mapping := map[int8]string{
		WP: "WP", WN: "WN", WB: "WB", WR: "WR", WQ: "WQ", WK: "WK",
		BP: "BP", BN: "BN", BB: "BB", BR: "BR", BQ: "BQ", BK: "BK",
	}
	for i := 0; i < 64; i++ {
		if g.Board[i] != 0 {
			b[i/8][i%8] = mapping[g.Board[i]]
		}
	}
	return b
}

func NewGame() *GameState {
	g := &GameState{
		Turn:     1,
		Status:   "active",
		EpSquare: -1,
	}
	for i := 0; i < 64; i++ {
		g.Board[i] = 0
	}
	// Tartan Grid Layout
	wPawns := []int{8, 10, 12, 14, 17, 19, 21, 23, 24, 26, 28, 30, 33, 35, 37, 39, 40, 42, 44, 46, 49, 51, 53, 55}
	bPawns := []int{9, 11, 13, 15, 16, 18, 20, 22, 25, 27, 29, 31, 32, 34, 36, 38, 41, 43, 45, 47, 48, 50, 52, 54}
	for _, p := range wPawns {
		g.Board[p] = WP
		g.UpdateHash(p, WP)
	}
	for _, p := range bPawns {
		g.Board[p] = BP
		g.UpdateHash(p, BP)
	}
	g.Hash ^= zobristTurn
	return g
}

func (g *GameState) CountPieces(color int8, typ int8) int {
	count := 0
	target := color * typ
	for i := 0; i < 64; i++ {
		if g.Board[i] == target {
			count++
		}
	}
	return count
}
