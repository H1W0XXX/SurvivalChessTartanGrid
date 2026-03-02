package game

func GetValidMoves(g *GameState) []Move {
	if g.Status != "active" {
		return nil
	}
	var moves []Move
	hasCapture := false

	for i := 0; i < 64; i++ {
		p := g.Board[i]
		if p == 0 || (g.Turn == 1 && p < 0) || (g.Turn == -1 && p > 0) {
			continue
		}
		pieceMoves := getPieceMoves(g, i)
		for _, m := range pieceMoves {
			if m.IsCapture {
				hasCapture = true
			}
			moves = append(moves, m)
		}
	}

	// Rule 4.3: First move promotion mandatory
	if g.MoveCount == 0 && g.Turn == 1 {
		var startMoves []Move
		for _, m := range moves {
			if m.From.Y == 1 && m.To.Y == 0 && m.Promo != "" {
				startMoves = append(startMoves, m)
			}
		}
		return startMoves
	}

	var finalMoves []Move
	if hasCapture {
		for _, m := range moves {
			if m.IsCapture {
				finalMoves = append(finalMoves, m)
			}
		}
	} else {
		finalMoves = moves
	}
	return finalMoves
}

func getPieceMoves(g *GameState, pos int) []Move {
	x, y := pos%8, pos/8
	p := g.Board[pos]
	color := int8(1)
	if p < 0 {
		color = -1
	}
	typ := p
	if p < 0 {
		typ = -p
	}

	var moves []Move
	add := func(tx, ty int, isCap bool, promo string) {
		moves = append(moves, Move{
			From: Point{x, y}, To: Point{tx, ty},
			IsCapture: isCap, Promo: promo,
		})
	}

	switch typ {
	case 1: // Pawn
		dir := int(color * -1)
		startRank := 6
		promoRank := 0
		if color == -1 {
			startRank = 1
			promoRank = 7
		}
		targetPos := pos + dir*8
		if targetPos >= 0 && targetPos < 64 && g.Board[targetPos] == 0 {
			if targetPos/8 == promoRank {
				for _, pr := range []string{"Q", "R", "B", "N", "K"} {
					if g.CountPieces(color, StringToType(pr)) < 8 {
						add(targetPos%8, targetPos/8, false, pr)
					}
				}
			} else {
				add(targetPos%8, targetPos/8, false, "")
				if y == startRank && g.Board[pos+dir*16] == 0 {
					add(targetPos%8, (pos+dir*16)/8, false, "")
				}
			}
		}
		for _, dx := range []int{-1, 1} {
			tx := x + dx
			ty := y + dir
			if tx >= 0 && tx < 8 && ty >= 0 && ty < 8 {
				tPos := ty*8 + tx
				target := g.Board[tPos]
				isEp := tPos == g.EpSquare
				if (target != 0 && (target > 0) != (p > 0)) || isEp {
					if ty == promoRank {
						for _, pr := range []string{"Q", "R", "B", "N", "K"} {
							if g.CountPieces(color, StringToType(pr)) < 8 {
								add(tx, ty, true, pr)
							}
						}
					} else {
						add(tx, ty, true, "")
					}
				}
			}
		}
	case 2: // Knight
		deltas := []int{-17, -15, -10, -6, 6, 10, 15, 17}
		for _, d := range deltas {
			tPos := pos + d
			if tPos >= 0 && tPos < 64 {
				tx, ty := tPos%8, tPos/8
				if Abs(tx-x) <= 2 && Abs(ty-y) <= 2 {
					target := g.Board[tPos]
					if target == 0 || (target > 0) != (p > 0) {
						add(tx, ty, target != 0, "")
					}
				}
			}
		}
	case 3, 4, 5: // B, R, Q
		dirs := [][]int{}
		if typ == 3 || typ == 5 {
			dirs = append(dirs, []int{-1, -1}, []int{-1, 1}, []int{1, -1}, []int{1, 1})
		}
		if typ == 4 || typ == 5 {
			dirs = append(dirs, []int{-1, 0}, []int{1, 0}, []int{0, -1}, []int{0, 1})
		}
		for _, d := range dirs {
			for s := 1; s < 8; s++ {
				tx, ty := x+d[0]*s, y+d[1]*s
				if tx < 0 || tx >= 8 || ty < 0 || ty >= 8 {
					break
				}
				tPos := ty*8 + tx
				target := g.Board[tPos]
				if target == 0 {
					add(tx, ty, false, "")
				} else {
					if (target > 0) != (p > 0) {
						add(tx, ty, true, "")
					}
					break
				}
			}
		}
	case 6: // King
		for dx := -1; dx <= 1; dx++ {
			for dy := -1; dy <= 1; dy++ {
				if dx == 0 && dy == 0 { continue }
				tx, ty := x+dx, y+dy
				if tx >= 0 && tx < 8 && ty >= 0 && ty < 8 {
					tPos := ty*8 + tx
					target := g.Board[tPos]
					if target == 0 || (target > 0) != (p > 0) {
						add(tx, ty, target != 0, "")
					}
				}
			}
		}
	}
	return moves
}

func StringToType(s string) int8 {
	switch s {
	case "Q": return 5
	case "R": return 4
	case "B": return 3
	case "N": return 2
	case "K": return 6
	}
	return 1
}

func Abs(a int) int {
	if a < 0 { return -a }
	return a
}
