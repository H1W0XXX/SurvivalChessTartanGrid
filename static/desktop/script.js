const UI = {
    board: document.getElementById('board'),
    status: document.getElementById('status'),
    moveCount: document.getElementById('move-count'),
    uuidDisplay: document.getElementById('uuid-display'),
    promoDialog: document.getElementById('promo-dialog'),
    btnRestart: document.getElementById('btn-restart'),
    btnAi: document.getElementById('btn-ai'),
    selectDepth: document.getElementById('select-depth'),
};

const PIECE_SYMBOLS = {
    "WP": "♟", "WN": "♞", "WB": "♝", "WR": "♜", "WQ": "♛", "WK": "♚",
    "BP": "♟", "BN": "♞", "BB": "♝", "BR": "♜", "BQ": "♛", "BK": "♚"
};

let gameUuid = localStorage.getItem('tartan_uuid');
let gameState = null;
let validMoves = [];
let selectedSquare = null;
let pendingMove = null;
let isAnimating = false;

async function init() {
    if (gameUuid) {
        const res = await fetch(`/api/game/${gameUuid}`);
        if (res.ok) {
            const data = await res.json();
            updateState(data);
        } else {
            await startNewGame();
        }
    } else {
        await startNewGame();
    }
}

async function startNewGame() {
    const res = await fetch('/api/new', { method: 'POST' });
    const data = await res.json();
    gameUuid = data.uuid;
    localStorage.setItem('tartan_uuid', gameUuid);
    updateState(data);
}

async function updateState(data) {
    const executedMove = data.executedMove;
    const newState = data.state;
    const newMoves = data.moves || [];

    if (executedMove) {
        isAnimating = true;
        await animateMove(executedMove);
        if (executedMove.promo) {
            await animatePromote(executedMove.to, newState.board[executedMove.to.y][executedMove.to.x]);
        }
        isAnimating = false;
    }

    gameState = newState;
    validMoves = newMoves;

    UI.moveCount.innerText = gameState.moveCount;
    localStorage.setItem('tartan_move', gameState.moveCount);

    let turnText = gameState.turn === 'W' 
        ? '<span class="turn-W">Blue</span>' 
        : '<span class="turn-B">Red</span>';
    
    if (gameState.status !== 'active') {
        let winner = gameState.status === 'W_win' ? '<span class="turn-W">Blue</span>' : '<span class="turn-B">Red</span>';
        if (gameState.status === 'draw') winner = 'Draw';
        turnText = `Game Over - ${winner} wins!`;
        if (gameState.status === 'draw') turnText = "Game Over - Draw";
    } else {
        turnText += "'s Turn";
    }
    UI.status.innerHTML = turnText;

    selectedSquare = null;
    renderBoard();
}

// 动画逻辑：物理移动 DOM 元素
function animateMove(move) {
    return new Promise(resolve => {
        const pieceEl = UI.board.querySelector(`.piece[data-x="${move.from.x}"][data-y="${move.from.y}"]`);
        if (!pieceEl) return resolve();

        // 处理吃子逻辑：如果是吃子（包含过路兵），目标位置或被吃棋子位置的元素淡出
        const targetPieceEl = UI.board.querySelector(`.piece[data-x="${move.to.x}"][data-y="${move.to.y}"]`);
        if (targetPieceEl) {
            targetPieceEl.style.opacity = '0';
        } else if (move.isCapture) {
            // 过路兵处理
            const epPieceEl = UI.board.querySelector(`.piece[data-x="${move.to.x}"][data-y="${move.from.y}"]`);
            if (epPieceEl) epPieceEl.style.opacity = '0';
        }

        // 移动棋子
        pieceEl.style.left = `${move.to.x * 60}px`;
        pieceEl.style.top = `${move.to.y * 60}px`;
        pieceEl.dataset.x = move.to.x;
        pieceEl.dataset.y = move.to.y;

        setTimeout(resolve, 350); // 与 CSS transition 时间一致
    });
}

// 升变动画
function animatePromote(pos, newPiece) {
    return new Promise(resolve => {
        const pieceEl = UI.board.querySelector(`.piece[data-x="${pos.x}"][data-y="${pos.y}"]`);
        if (!pieceEl) return resolve();

        pieceEl.classList.add('promoting');
        setTimeout(() => {
            pieceEl.innerText = PIECE_SYMBOLS[newPiece];
            setTimeout(resolve, 300);
        }, 300);
    });
}

function renderBoard() {
    // 渲染格子
    if (UI.board.querySelectorAll('.square').length === 0) {
        UI.board.innerHTML = '';
        for (let y = 0; y < 8; y++) {
            for (let x = 0; x < 8; x++) {
                const sq = document.createElement('div');
                sq.className = `square ${(x + y) % 2 === 0 ? 'light' : 'dark'}`;
                sq.dataset.x = x;
                sq.dataset.y = y;
                sq.addEventListener('click', () => handleSquareClick(x, y));
                UI.board.appendChild(sq);
            }
        }
    }

    const squares = UI.board.querySelectorAll('.square');
    const anyCaptureAvailable = validMoves.some(m => m.isCapture);
    
    squares.forEach(sq => {
        const x = parseInt(sq.dataset.x);
        const y = parseInt(sq.dataset.y);
        sq.className = `square ${(x + y) % 2 === 0 ? 'light' : 'dark'}`;

        if (selectedSquare && selectedSquare.x === x && selectedSquare.y === y) {
            sq.classList.add('selected');
        }

        const canMoveThis = validMoves.some(m => m.from.x === x && m.from.y === y);
        if (canMoveThis) {
            sq.classList.add(anyCaptureAvailable ? 'must-capture-hint' : 'can-move-hint');
        }

        if (selectedSquare) {
            const movesForSelected = validMoves.filter(m => m.from.x === selectedSquare.x && m.from.y === selectedSquare.y);
            const isTarget = movesForSelected.find(m => m.to.x === x && m.to.y === y);
            if (isTarget) {
                sq.classList.add(isTarget.isCapture ? 'capture-hint' : 'highlight');
            }
        }
    });

    // 渲染棋子
    if (!isAnimating) {
        UI.board.querySelectorAll('.piece').forEach(p => p.remove());
        for (let y = 0; y < 8; y++) {
            for (let x = 0; x < 8; x++) {
                const piece = gameState.board[y][x];
                if (piece) {
                    const pEl = document.createElement('div');
                    pEl.className = `piece piece-${piece[0]}`;
                    pEl.dataset.x = x;
                    pEl.dataset.y = y;
                    pEl.innerText = PIECE_SYMBOLS[piece];
                    pEl.style.left = `${x * 60}px`;
                    pEl.style.top = `${y * 60}px`;
                    UI.board.appendChild(pEl);
                }
            }
        }
    }
}

async function handleSquareClick(x, y) {
    if (gameState.status !== 'active' || isAnimating) return;

    if (selectedSquare) {
        const move = validMoves.find(m => m.from.x === selectedSquare.x && m.from.y === selectedSquare.y && m.to.x === x && m.to.y === y);
        if (move) {
            if (move.promo) {
                pendingMove = move;
                updatePromoDialog();
                UI.promoDialog.showModal();
            } else {
                await sendMove(move);
            }
            return;
        }
    }

    const piece = gameState.board[y][x];
    if (piece && piece.startsWith(gameState.turn)) {
        selectedSquare = { x, y };
        renderBoard();
    } else {
        selectedSquare = null;
        renderBoard();
    }
}

function updatePromoDialog() {
    const counts = { "Q": 0, "R": 0, "B": 0, "N": 0, "K": 0 };
    const color = gameState.turn;
    for (let y = 0; y < 8; y++) {
        for (let x = 0; x < 8; x++) {
            const p = gameState.board[y][x];
            if (p && p.startsWith(color)) {
                const type = p[1];
                if (counts.hasOwnProperty(type)) counts[type]++;
            }
        }
    }
    document.querySelectorAll('.promo-options button').forEach(btn => {
        const type = btn.dataset.piece;
        const current = counts[type] || 0;
        const remaining = 8 - current;
        btn.innerHTML = `${btn.dataset.label} (${remaining} left)`;
        btn.disabled = remaining <= 0;
    });
}

async function sendMove(move) {
    const res = await fetch(`/api/game/${gameUuid}/move`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(move)
    });
    if (res.ok) {
        const data = await res.json();
        await updateState(data);
    }
}

UI.btnRestart.addEventListener('click', startNewGame);

if (UI.selectDepth) {
    UI.selectDepth.addEventListener('input', (e) => {
        const valDisp = document.getElementById('depth-val');
        if (valDisp) valDisp.innerText = e.target.value;
    });
}

UI.btnAi.addEventListener('click', async () => {
    if (isAnimating) return;
    UI.btnAi.disabled = true;
    const depth = UI.selectDepth ? UI.selectDepth.value : 2;
    const res = await fetch(`/api/game/${gameUuid}/ai?depth=${depth}`, { method: 'POST' });
    if (res.ok) {
        const data = await res.json();
        await updateState(data);
    }
    UI.btnAi.disabled = false;
});

document.querySelectorAll('.promo-options button').forEach(btn => {
    btn.addEventListener('click', async (e) => {
        const promoPiece = e.target.closest('button').dataset.piece;
        pendingMove.promo = promoPiece;
        UI.promoDialog.close();
        await sendMove(pendingMove);
        pendingMove = null;
    });
});

init();
