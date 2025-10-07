// main.go
package main

import (
	"log"
	"net/http"
	"text/template"
)

const page = `<!doctype html>
<html>
<head>
  <meta charset="utf-8" />
  <title>Pong (served by Go)</title>
  <style>
    html,body { height:100%; margin:0; background:#111; color:#ddd; font-family:system-ui,Segoe UI,Roboto,Helvetica,Arial;}
    .wrap { display:flex; flex-direction:column; height:100vh; align-items:center; justify-content:center; }
    canvas { background:#000; box-shadow:0 6px 20px rgba(0,0,0,0.6); border-radius:8px; }
    .info { margin-top:12px; opacity:.85; font-size:14px; }
    button { margin-left:8px; padding:6px 10px; border-radius:6px; border:none; cursor:pointer; background:#1e90ff; color:white; }
  </style>
</head>
<body>
  <div class="wrap">
    <canvas id="c" width="800" height="480"></canvas>
    <div class="info">
      Use W/S or Up/Down to move your paddle. First to 7 wins.
      <button id="restart">Restart</button>
    </div>
  </div>

<script>
(() => {
  const canvas = document.getElementById('c');
  const ctx = canvas.getContext('2d');

  const W = canvas.width, H = canvas.height;

  // Game state
  let left = { x: 30, y: H/2 - 50, w: 12, h: 100, score: 0 };
  let right = { x: W - 42, y: H/2 - 50, w: 12, h: 100, score: 0 };
  let ball = { x: W/2, y: H/2, r: 8, vx: 6*(Math.random()>0.5?1:-1), vy: 3*(Math.random()>0.5?1:-1) };
  const maxScore = 7;
  let running = true;
  let keys = {};

  function resetBall(direction=0){
    ball.x = W/2; ball.y = H/2;
    // Randomize velocity; direction: -1 left, 1 right, 0 random
    const speed = 6 + Math.random()*2;
    const angle = (Math.random()*1.0 - 0.5) * Math.PI/4;
    const dir = direction || (Math.random()>0.5?1:-1);
    ball.vx = speed * dir * Math.cos(angle);
    ball.vy = speed * Math.sin(angle);
  }

  function resetGame(){
    left.score = 0; right.score = 0;
    left.y = right.y = H/2 - left.h/2;
    resetBall();
    running = true;
  }

  function draw(){
    // background
    ctx.fillStyle = '#000';
    ctx.fillRect(0,0,W,H);

    // center line
    ctx.fillStyle = 'rgba(255,255,255,0.06)';
    for(let i=10;i<H;i+=30) ctx.fillRect(W/2 - 2, i, 4, 20);

    // paddles
    ctx.fillStyle = '#f5f5f5';
    ctx.fillRect(left.x, left.y, left.w, left.h);
    ctx.fillRect(right.x, right.y, right.w, right.h);

    // ball
    ctx.beginPath();
    ctx.arc(ball.x, ball.y, ball.r, 0, Math.PI*2);
    ctx.fill();

    // scores
    ctx.fillStyle = '#ddd';
    ctx.font = '48px system-ui, Arial';
    ctx.textAlign = 'center';
    ctx.fillText(left.score, W*0.25, 70);
    ctx.fillText(right.score, W*0.75, 70);

    // small HUD
    ctx.font = '14px system-ui, Arial';
    ctx.textAlign = 'left';
    ctx.fillText('You (Left) — Controls: W/S or Up/Down', 12, H - 12);
  }

  function clamp(v, a, b){ return Math.max(a, Math.min(b, v)); }

  function step(){
    if(!running) return;

    // Player control (left)
    const speed = 8;
    if(keys['w'] || keys['ArrowUp']) left.y -= speed;
    if(keys['s'] || keys['ArrowDown']) left.y += speed;
    left.y = clamp(left.y, 0, H - left.h);

    // Simple AI for right paddle
    // Follow ball with some delay and max speed
    const aiSpeed = 5;
    const target = ball.y - right.h/2;
    if(right.y + right.h/2 < ball.y - 6) right.y += aiSpeed;
    else if(right.y + right.h/2 > ball.y + 6) right.y -= aiSpeed;
    right.y = clamp(right.y, 0, H - right.h);

    // Move ball
    ball.x += ball.vx;
    ball.y += ball.vy;

    // Collide top/bottom
    if(ball.y - ball.r <= 0 || ball.y + ball.r >= H){
      ball.vy *= -1;
      // small tweak so it doesn't get stuck near edges
      ball.y = clamp(ball.y, ball.r+1, H - ball.r -1);
    }

    // Collide paddles
    function hitPaddle(p){
      return ball.x - ball.r < p.x + p.w && ball.x + ball.r > p.x &&
             ball.y + ball.r > p.y && ball.y - ball.r < p.y + p.h;
    }

    if(hitPaddle(left) && ball.vx < 0){
      // reflect with angle based on hit position
      const rel = (ball.y - (left.y + left.h/2)) / (left.h/2); // -1..1
      const speed = Math.hypot(ball.vx, ball.vy) * 1.05; // slightly increase speed
      const angle = rel * Math.PI/3; // +/- 60deg
      ball.vx = Math.abs(speed * Math.cos(angle));
      ball.vy = speed * Math.sin(angle);
      ball.x = left.x + left.w + ball.r + 1;
    } else if(hitPaddle(right) && ball.vx > 0){
      const rel = (ball.y - (right.y + right.h/2)) / (right.h/2);
      const speed = Math.hypot(ball.vx, ball.vy) * 1.05;
      const angle = rel * Math.PI/3;
      ball.vx = -Math.abs(speed * Math.cos(angle));
      ball.vy = speed * Math.sin(angle);
      ball.x = right.x - ball.r - 1;
    }

    // Score?
    if(ball.x + ball.r < 0){
      right.score++;
      if(right.score >= maxScore){ running = false; showWin('Computer'); }
      resetBall(1);
    } else if(ball.x - ball.r > W){
      left.score++;
      if(left.score >= maxScore){ running = false; showWin('You'); }
      resetBall(-1);
    }
  }

  function showWin(winner){
    setTimeout(()=> {
      alert(winner + ' won! Press Restart to play again.');
    }, 100);
  }

  // game loop
  function loop(){
    step();
    draw();
    requestAnimationFrame(loop);
  }

  // input handlers
  window.addEventListener('keydown', (e) => {
    keys[e.key] = true;
    // prevent page scroll for arrows
    if(["ArrowUp","ArrowDown"," "].includes(e.key)) e.preventDefault();
  });
  window.addEventListener('keyup', (e) => { keys[e.key] = false; });

  document.getElementById('restart').addEventListener('click', () => {
    resetGame();
  });

  // start
  resetGame();
  loop();
})();
</script>
</body>
</html>
`

var tmpl = template.Must(template.New("page").Parse(page))

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.Execute(w, nil); err != nil {
			http.Error(w, "template error", http.StatusInternalServerError)
		}
	})

	addr := ":8083"
	log.Printf("Starting server on %s — open http://localhost%s in your browser\n", addr, addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}
