let gameId = null

async function newGame() {
    const w = +document.getElementById('w').value
    const h = +document.getElementById('h').value
    const m = +document.getElementById('m').value
    const res = await fetch(`/api/new?w=${w}&h=${h}&m=${m}`)
    const data = await res.json()
    gameId = data.id
    renderBoard(data.board)
}

function renderBoard(board) {
    const container = document.getElementById('board')
    container.innerHTML = ''
    for (let y = 0; y < board.length; y++) {
        const row = document.createElement('div')
        row.className = 'row'
        for (let x = 0; x < board[0].length; x++) {
            const cell = board[y][x]
            const el = document.createElement('div')
            el.className = 'cell'
            el.dataset.x = x
            el.dataset.y = y
            if (cell.revealed) {
                el.classList.add('revealed')
                if (cell.mine) {
                    el.textContent = '💣'
                    el.classList.add('mine')
                } else if (cell.neighbor_mines > 0) {
                    el.textContent = cell.neighbor_mines
                }
            } else if (cell.flagged) {
                el.textContent = '🚩'
            }
            el.addEventListener('click', onReveal)
            el.addEventListener('contextmenu', onFlag)
            row.appendChild(el)
        }
        container.appendChild(row)
    }
}

async function onReveal(e) {
    const x = +e.currentTarget.dataset.x
    const y = +e.currentTarget.dataset.y
    const res = await fetch('/api/reveal', {method: 'POST', headers: {'Content-Type': 'application/json'}, body: JSON.stringify({id: gameId, x, y})})
    const data = await res.json()
    renderBoard(data.board)
    if (data.over) alert('Game over')
}

async function onFlag(e) {
    e.preventDefault()
    const x = +e.currentTarget.dataset.x
    const y = +e.currentTarget.dataset.y
    const res = await fetch('/api/flag', {method: 'POST', headers: {'Content-Type': 'application/json'}, body: JSON.stringify({id: gameId, x, y})})
    const data = await res.json()
    renderBoard(data.board)
}

document.getElementById('new').addEventListener('click', newGame)

// start an initial game
newGame()
