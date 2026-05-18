// Chess piece Unicode symbols
const PIECES = {
  wK: '♔', wQ: '♕', wR: '♖', wB: '♗', wN: '♘', wP: '♙',
  bK: '♚', bQ: '♛', bR: '♜', bB: '♝', bN: '♞', bP: '♟',
};

const params = new URLSearchParams(location.search);
const roomID = params.get('room') || 'default';
document.getElementById('roomCode').textContent = roomID;

let ws;
let myColor = null;
let board = null;
let currentTurn = null;
let selected = null;   // {row, col}
let lastMove = null;
let gameOver = false;

// Setup coordinate labels
const files = ['a','b','c','d','e','f','g','h'];
const coordsRow = document.getElementById('coordsRow');
const coordsCol = document.getElementById('coordsCol');
files.forEach(f => {
  const d = document.createElement('div');
  d.className = 'coord';
  d.textContent = f;
  coordsRow.appendChild(d);
});
for (let i = 1; i <= 8; i++) {
  const d = document.createElement('div');
  d.className = 'coord-side';
  d.textContent = i;
  coordsCol.appendChild(d);
}

function connect() {
  const proto = location.protocol === 'https:' ? 'wss' : 'ws';
  ws = new WebSocket(`${proto}://${location.host}/ws?room=${encodeURIComponent(roomID)}`);

  ws.onopen = () => setStatus('⏳ Ожидание второго игрока...', '#e2b96f');

  ws.onmessage = (evt) => {
    const msg = JSON.parse(evt.data);
    handleMessage(msg);
  };

  ws.onclose = () => {
    if (!gameOver) setStatus('❌ Соединение потеряно. Перезагрузите страницу.', '#e74c3c');
  };

  ws.onerror = () => setStatus('❌ Ошибка соединения', '#e74c3c');
}

function handleMessage(msg) {
  switch (msg.type) {
    case 'init':
      myColor = msg.color;
      board = msg.board;
      currentTurn = msg.turn;
      renderBoard();
      setStatus(myColor === 'white'
        ? '⚪ Вы играете белыми. Ожидание соперника...'
        : '⚫ Вы играете чёрными. Ожидание соперника...', '#e2b96f');
      break;

    case 'start':
      setStatus(getTurnStatus(), myColor === currentTurn ? '#2ecc71' : '#eee');
      break;

    case 'update':
      board = msg.board;
      currentTurn = msg.turn;
      renderBoard();
      setStatus(getTurnStatus(), myColor === currentTurn ? '#2ecc71' : '#eee');
      break;

    case 'gameover':
      board = msg.board;
      gameOver = true;
      renderBoard();
      showWinner(msg.winner);
      break;

    case 'error':
      setStatus('⚠️ ' + msg.message, '#e74c3c');
      break;
  }
}

function getTurnStatus() {
  if (currentTurn === myColor) {
    return myColor === 'white' ? '⚪ Ваш ход (белые)' : '⚫ Ваш ход (чёрные)';
  } else {
    return currentTurn === 'white' ? '⚪ Ход соперника (белые)' : '⚫ Ход соперника (чёрные)';
  }
}

function renderBoard() {
  const boardEl = document.getElementById('board');
  boardEl.innerHTML = '';

  // If player is black, flip the board
  const flip = myColor === 'black';

  for (let r = 0; r < 8; r++) {
    for (let c = 0; c < 8; c++) {
      const row = flip ? 7 - r : r;
      const col = flip ? 7 - c : c;

      const cell = document.createElement('div');
      cell.className = 'cell ' + ((row + col) % 2 === 0 ? 'light' : 'dark');
      cell.dataset.row = row;
      cell.dataset.col = col;

      if (lastMove && (
        (lastMove.fromRow === row && lastMove.fromCol === col) ||
        (lastMove.toRow === row && lastMove.toCol === col)
      )) {
        cell.classList.add('last-move');
      }

      if (selected && selected.row === row && selected.col === col) {
        cell.classList.add('selected');
      }

      const piece = board[row][col];
      if (piece) {
        cell.textContent = PIECES[piece] || piece;
        // Color the piece
        cell.style.color = piece.startsWith('w') ? '#fff' : '#111';
        cell.style.textShadow = piece.startsWith('w')
          ? '0 1px 3px rgba(0,0,0,0.6)'
          : '0 1px 3px rgba(255,255,255,0.3)';
      }

      cell.addEventListener('click', () => onCellClick(row, col));
      boardEl.appendChild(cell);
    }
  }
}

function onCellClick(row, col) {
  if (gameOver || currentTurn !== myColor) return;

  const piece = board[row][col];

  if (selected) {
    if (selected.row === row && selected.col === col) {
      // Deselect
      selected = null;
      renderBoard();
      return;
    }

    // Try to move
    const move = { fromRow: selected.row, fromCol: selected.col, toRow: row, toCol: col };
    ws.send(JSON.stringify({ type: 'move', move }));
    lastMove = move;
    selected = null;
    renderBoard();
    return;
  }

  // Select piece if it's ours
  if (piece && piece.startsWith(myColor === 'white' ? 'w' : 'b')) {
    selected = { row, col };
    renderBoard();
  }
}

function setStatus(text, color) {
  const el = document.getElementById('status');
  el.textContent = text;
  el.style.color = color || '#eee';
}

function showWinner(winner) {
  const overlay = document.getElementById('overlay');
  const text = document.getElementById('winnerText');
  const sub = document.getElementById('winnerSub');

  if (winner === myColor) {
    text.textContent = '🏆 Вы победили!';
    text.style.color = '#e2b96f';
    sub.textContent = 'Отличная партия!';
  } else {
    text.textContent = '💀 Вы проиграли';
    text.style.color = '#e74c3c';
    sub.textContent = `Победили ${winner === 'white' ? 'белые' : 'чёрные'}`;
  }

  overlay.classList.add('show');
  setStatus(winner === myColor ? '🏆 Победа!' : '💀 Поражение', winner === myColor ? '#e2b96f' : '#e74c3c');
}

function copyRoom() {
  const url = `${location.origin}/game.html?room=${roomID}`;
  navigator.clipboard.writeText(url).then(() => {
    const btn = event.target;
    btn.textContent = '✅ Скопировано!';
    setTimeout(() => btn.textContent = '📋 Скопировать ссылку', 2000);
  });
}

connect();
