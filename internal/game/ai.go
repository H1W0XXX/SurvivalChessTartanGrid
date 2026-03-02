package game

import (
	"math"
	"runtime"
	"sync"
)

// Transposition Table Entry
type ttEntry struct {
	hash  uint64
	depth int
	score int
}

var (
	transpositionTable = make(map[uint64]ttEntry)
	ttMu               sync.RWMutex
)

func (g *GameState) Evaluate() int {
	score := 0
	for i := 0; i < 64; i++ {
		score += PieceValues[g.Board[i]]
	}
	return score * int(g.Turn)
}

func AlphaBeta(g *GameState, depth int, alpha, beta int) int {
	ttMu.RLock()
	if entry, ok := transpositionTable[g.Hash]; ok && entry.depth >= depth {
		ttMu.RUnlock()
		return entry.score
	}
	ttMu.RUnlock()

	if depth <= 0 || g.Status != "active" {
		return g.Evaluate()
	}

	moves := GetValidMoves(g)
	if len(moves) == 0 {
		return g.Evaluate()
	}

	bestVal := math.MinInt32
	for _, m := range moves {
		nextG := *g
		ApplyMove(&nextG, m)
		val := -AlphaBeta(&nextG, depth-1, -beta, -alpha)
		if val > bestVal {
			bestVal = val
		}
		if val > alpha {
			alpha = val
		}
		if alpha >= beta {
			break
		}
	}

	ttMu.Lock()
	transpositionTable[g.Hash] = ttEntry{g.Hash, depth, bestVal}
	ttMu.Unlock()
	return bestVal
}

func SearchAI(g *GameState, depth int) Move {
	moves := GetValidMoves(g)
	if len(moves) == 0 {
		return Move{}
	}

	// 多核并行搜索逻辑
	numCores := runtime.NumCPU() - 1
	if numCores < 1 {
		numCores = 1
	}

	type moveResult struct {
		move  Move
		score int
	}

	results := make(chan moveResult, len(moves))
	var wg sync.WaitGroup

	// 限制并发协程数量
	sem := make(chan struct{}, numCores)

	for _, m := range moves {
		wg.Add(1)
		go func(move Move) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			nextG := *g
			ApplyMove(&nextG, move)
			// 首层搜索后进入 AlphaBeta
			score := -AlphaBeta(&nextG, depth-1, math.MinInt32+1, math.MaxInt32-1)
			results <- moveResult{move, score}
		}(m)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	bestMove := moves[0]
	bestScore := math.MinInt32

	for res := range results {
		if res.score > bestScore {
			bestScore = res.score
			bestMove = res.move
		}
	}

	return bestMove
}
