# go-mines

Minimal Minesweeper webapp in Go.

Run (PowerShell):

```powershell
cd C:\Users\david\Git\go-mines
go run .
# open http://localhost:8080 in your browser
```

Run tests:

```powershell
cd C:\Users\david\Git\go-mines
go test ./...
```

The server serves the static UI from `web/` and exposes the API endpoints:
- `GET /api/new?w=10&h=8&m=10` create a new game
- `POST /api/reveal` JSON `{id,x,y}` reveal a cell
- `POST /api/flag` JSON `{id,x,y}` toggle a flag
