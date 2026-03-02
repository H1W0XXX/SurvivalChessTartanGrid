# Survival Chess: Tartan Grid

A digital implementation of **Survival Chess: Tartan Grid**, a hyper-dense chess variant where the goal is total elimination and capture is mandatory.

- **Designer:** Vadrya Pokshtya
- **Original Source:** [BoardGameGeek (BGG) - Survival Chess: Tartan Grid](https://boardgamegeek.com/boardgame/460618/survival-chess-tartan-grid)

---

## 🚀 How to Play

### PC / Desktop (Recommended)
The full game experience is currently optimized for **Windows**. To play:
1. Download the latest release.
2. Run `survivalchess.exe`.
3. Open your browser to the local address provided by the console (usually `http://127.0.0.1:2888`).

### Mobile Note
While this repository contains the source code for a mobile-responsive interface, the **Full Mobile Web Version** (including cloud-sync and touch-optimized server deployment) is considered an "Extended Feature." Currently, the standalone mobile experience is not included in the basic build. Further development or specialized support would be required to unlock a hosted mobile-web environment.

---

## 📜 Game Rules

### 1. The Objective
The goal is **Total Elimination**. The player who captures the opponent's **last remaining piece** wins immediately. There is no "Check" or "Checkmate."

### 2. The Tartan Grid (Setup)
The game starts with 48 pawns (24 per side) arranged in an interlocking, checkerboard-like "Tartan" pattern across ranks 2 through 7. The 1st and 8th ranks start empty.

### 3. The Immortal's Law: Mandatory Capture
- If you **can** capture a piece, you **must** capture.
- If multiple captures are available, you may choose which one to perform.
- This rule is absolute and overrides all other strategies.

### 4. Movement & Pieces
- All pieces move exactly as in standard Chess.
- **The King:** Is a regular piece with no special status. It can be captured, and you can have multiple Kings via promotion.
- **Pawn Promotion:** Pawns promote upon reaching the furthest rank. You may choose a Queen, Rook, Bishop, Knight, or even another King.
- **First Move Rule:** The game begins with White's first move, which **must** be a pawn promotion from one of their pawns already on the 7th rank.

---

## 🛠️ Tech Stack
- **Backend:** Go (Golang)
- **Frontend:** Vanilla JS, HTML5, CSS3
- **AI:** Minimax algorithm with alpha-beta pruning

---

## ⚖️ License & Credits
The game design is by **Vadrya Pokshtya**. This digital implementation respects the designer's open permission for adaptation. Please attribute the original designer when sharing this project.
