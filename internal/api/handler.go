package api

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"SurvivalChessTartanGrid/internal/game"
)

type GameSession struct {
	State      *game.GameState
	LastActive time.Time
	Mu         sync.Mutex
}

type SessionManager struct {
	sessions sync.Map
}

func NewSessionManager() *SessionManager {
	sm := &SessionManager{}
	sm.initSessionCleaner()
	return sm
}

func generateUUID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func (sm *SessionManager) initSessionCleaner() {
	go func() {
		for {
			time.Sleep(5 * time.Minute)
			now := time.Now()
			sm.sessions.Range(func(key, value interface{}) bool {
				session := value.(*GameSession)
				session.Mu.Lock()
				if now.Sub(session.LastActive) > 30*time.Minute {
					sm.sessions.Delete(key)
					fmt.Printf("Session %s released due to timeout\n", key)
				}
				session.Mu.Unlock()
				return true
			})
		}
	}()
}

// 封装响应，将内部GameState转换为前端易读的JSON
func respondWithState(w http.ResponseWriter, g *game.GameState, uuid string, executedMove *game.Move) {
	w.Header().Set("Content-Type", "application/json")
	
	// 转换 Turn 格式
	turnStr := "W"
	if g.Turn == -1 {
		turnStr = "B"
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"uuid": uuid,
		"state": map[string]interface{}{
			"board":     g.GetPublicBoard(),
			"turn":      turnStr,
			"status":    g.Status,
			"moveCount": g.MoveCount,
		},
		"moves":        game.GetValidMoves(g),
		"executedMove": executedMove, // 新增：返回刚才执行的步
	})
}

func (sm *SessionManager) HandleNewGame(w http.ResponseWriter, r *http.Request) {
	uuid := generateUUID()
	session := &GameSession{
		State:      game.NewGame(),
		LastActive: time.Now(),
	}
	sm.sessions.Store(uuid, session)
	respondWithState(w, session.State, uuid, nil)
}

func (sm *SessionManager) HandleGetGame(w http.ResponseWriter, r *http.Request) {
	uuid := strings.TrimPrefix(r.URL.Path, "/api/game/")
	if val, ok := sm.sessions.Load(uuid); ok {
		session := val.(*GameSession)
		session.Mu.Lock()
		session.LastActive = time.Now()
		state := session.State
		session.Mu.Unlock()
		respondWithState(w, state, uuid, nil)
		return
	}
	http.Error(w, "Game not found", http.StatusNotFound)
}

func (sm *SessionManager) HandleMove(w http.ResponseWriter, r *http.Request) {
	uuid := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/game/"), "/")[0]
	val, ok := sm.sessions.Load(uuid)
	if !ok {
		http.Error(w, "Game not found", http.StatusNotFound)
		return
	}
	session := val.(*GameSession)
	session.Mu.Lock()
	defer session.Mu.Unlock()

	session.LastActive = time.Now()

	var reqMove game.Move
	json.NewDecoder(r.Body).Decode(&reqMove)

	validMoves := game.GetValidMoves(session.State)
	var executedMove *game.Move
	for _, m := range validMoves {
		if m.From == reqMove.From && m.To == reqMove.To && m.Promo == reqMove.Promo {
			executedMove = &m
			break
		}
	}

	if executedMove == nil {
		http.Error(w, "Invalid move", http.StatusBadRequest)
		return
	}

	game.ApplyMove(session.State, *executedMove)
	respondWithState(w, session.State, uuid, executedMove)
}

func (sm *SessionManager) HandleAIMove(w http.ResponseWriter, r *http.Request) {
	uuid := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/game/"), "/")[0]
	val, ok := sm.sessions.Load(uuid)
	if !ok {
		http.Error(w, "Game not found", http.StatusNotFound)
		return
	}
	session := val.(*GameSession)
	session.Mu.Lock()
	defer session.Mu.Unlock()

	if session.State.Status != "active" {
		http.Error(w, "Game over", http.StatusBadRequest)
		return
	}

	depth := 2
	depthStr := r.URL.Query().Get("depth")
	if d, err := strconv.Atoi(depthStr); err == nil && d > 0 && d <= 8 {
		depth = d
	}

	bestMove := game.SearchAI(session.State, depth)
	if bestMove.From.X == 0 && bestMove.From.Y == 0 && bestMove.To.X == 0 && bestMove.To.Y == 0 {
		http.Error(w, "No moves available", http.StatusInternalServerError)
		return
	}

	game.ApplyMove(session.State, bestMove)
	respondWithState(w, session.State, uuid, &bestMove)
}
