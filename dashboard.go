package main

import "net/http"

func dashboardHandler(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "text/html; charset=utf-8")
w.Write([]byte(dashboardHTML))
}

const dashboardHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Load Balancer Dashboard</title>
<style>
  body{font-family:system-ui,sans-serif;max-width:720px;margin:2rem auto;padding:0 1rem;background:#0f172a;color:#e2e8f0}
  h1{font-size:1.4rem}
  .total{color:#94a3b8;margin-bottom:1rem}
  .card{background:#1e293b;border-radius:10px;padding:1rem;margin-bottom:.8rem}
  .row{display:flex;justify-content:space-between;align-items:center}
  .badge{padding:2px 10px;border-radius:99px;font-size:.8rem}
  .up{background:#166534;color:#bbf7d0}
  .down{background:#991b1b;color:#fecaca}
  .bar{height:8px;background:#334155;border-radius:4px;margin:.7rem 0 .4rem;overflow:hidden}
  .fill{height:100%;background:#38bdf8;transition:width .4s}
  small{color:#94a3b8}
  button{background:#38bdf8;border:0;border-radius:8px;padding:.6rem 1rem;font-size:1rem;cursor:pointer}
  #reply{margin-top:.8rem;color:#94a3b8}
</style>
</head>
<body>
<h1>Load Balancer Dashboard</h1>
<div class="total" id="total">Loading...</div>
<div id="list"></div>
<button id="send">Send test request</button>
<div id="reply"></div>
<script>
async function refresh() {
  try {
    const res = await fetch('/metrics');
    const data = await res.json();
    let total = 0;
    data.forEach(function (b) { total += b.requests; });
    document.getElementById('total').textContent = 'Total requests: ' + total;
    const list = document.getElementById('list');
    list.innerHTML = '';
    data.forEach(function (b) {
      const pct = total ? Math.round(b.requests * 100 / total) : 0;
      const card = document.createElement('div');
      card.className = 'card';
      card.innerHTML = '<div class="row"><strong></strong><span class="badge"></span></div>' +
        '<div class="bar"><div class="fill"></div></div><small></small>';
      card.querySelector('strong').textContent = b.url;
      const badge = card.querySelector('.badge');
      badge.textContent = b.alive ? 'UP' : 'DOWN';
      badge.className = 'badge ' + (b.alive ? 'up' : 'down');
      card.querySelector('.fill').style.width = pct + '%';
      card.querySelector('small').textContent = b.requests + ' requests (' + pct + '%)';
      list.appendChild(card);
    });
  } catch (e) {
    document.getElementById('total').textContent = 'Cannot reach /metrics';
  }
}
document.getElementById('send').onclick = async function () {
  try {
    const r = await fetch('/');
    const t = await r.text();
    document.getElementById('reply').textContent = 'Response: ' + t.trim();
  } catch (e) {
    document.getElementById('reply').textContent = 'Request failed';
  }
  refresh();
};
setInterval(refresh, 2000);
refresh();
</script>
</body>
</html>
`
