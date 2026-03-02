package game

func ApplyMove(g *GameState, m Move) {
	fromPos := m.From.Y*8 + m.From.X
	toPos := m.To.Y*8 + m.To.X
	p := g.Board[fromPos]

	// En Passant Capture
	if (p == WP || p == BP) && m.IsCapture && g.Board[toPos] == 0 {
		epCapPos := m.From.Y*8 + m.To.X
		g.UpdateHash(epCapPos, g.Board[epCapPos])
		g.Board[epCapPos] = 0
	}

	g.UpdateHash(fromPos, p)
	if g.Board[toPos] != 0 {
		g.UpdateHash(toPos, g.Board[toPos])
	}
	
	g.Board[fromPos] = 0
	if m.Promo != "" {
		p = StringToType(m.Promo)
		if g.Turn == -1 { p = -p }
	}
	g.Board[toPos] = p
	g.UpdateHash(toPos, p)

	g.EpSquare = -1
	if (p == WP || p == BP) && Abs(m.From.Y-m.To.Y) == 2 {
		g.EpSquare = (m.From.Y + m.To.Y) / 2 * 8 + m.From.X
	}

	g.Turn *= -1
	g.Hash ^= zobristTurn
	g.MoveCount++

	// Win Check
	w, b := 0, 0
	for i := 0; i < 64; i++ {
		if g.Board[i] > 0 { w++ }
		if g.Board[i] < 0 { b++ }
	}
	if b == 0 { g.Status = "W_win" }
	if w == 0 { g.Status = "B_win" }
	if g.Status == "active" && len(GetValidMoves(g)) == 0 {
		g.Status = "draw"
	}
}
