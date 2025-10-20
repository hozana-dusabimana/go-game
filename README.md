# Go Pong (served by Go)

A tiny single-file web game (classic Pong) served by a Go HTTP server. The UI is rendered on an HTML5 canvas with simple JavaScript.

## Requirements
- Go 1.20+ (any recent version should work)
- A modern browser (Chrome, Edge, Firefox, Safari)

## Run locally
```bash
# from the project root
go run game.go
```
Then open `http://localhost:8083` in your browser.

If the port is busy, change the `addr` constant in `game.go` or free the port and run again.

## Controls
- W / S or Up / Down arrows: move the left paddle
- First to 7 points wins
- Click “Restart” to reset the match

## Customize
You can tweak visuals and gameplay directly inside `game.go`:
- Colors and styles: edit the `<style>` CSS and `colors` object in the inline script
- Ball speed and angle: see `resetBall` and the bounce logic in `step()`
- AI difficulty: adjust `aiSpeed`
- Win condition: `maxScore`

## Project structure
```
.
├── game.go     # Go server + HTML template + JS game loop
└── README.md   # This file
```

## Credits
- Developed by dusabimana hozana (LinkedIn: https://www.linkedin.com/in/hozana-dusabimana-3896aa2b8)

## License
MIT — do whatever you want; attribution appreciated.
