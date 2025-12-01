package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

const DEFAULT_PROXY_CLIENT_ID = "cid_c182430636ba"
const DEFAULT_PROXY_API_KEY = "7a282e78661b9aff15c0488ff4558fb23fb6f86a0841f6aa406dcf5b5d04cce8"

const htmlContent = `
<!doctype html>
<html lang="pt-br">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>WordSearch • Cliente</title>
<style>
  :root { --bg:#0f172a; --panel:#111827; --ink:#e5e7eb; --muted:#9ca3af; --accent:#22c55e; --warn:#ef4444; --chip:#334155; --found:#16a34a; --sel:#38bdf8; }
  *{box-sizing:border-box}
  body{margin:0;background:var(--bg);color:var(--ink);font:16px/1.4 system-ui,-apple-system,Segoe UI,Roboto,Ubuntu,"Helvetica Neue",Arial}
  header{padding:16px 20px;border-bottom:1px solid #1f2937;background:#0b1220;position:sticky;top:0;z-index:10}
  header h1{margin:0;font-size:18px}
  .wrap{max-width:1100px;margin:24px auto;padding:0 16px;display:grid;grid-template-columns:2fr 1fr;gap:20px}
  .card{background:var(--panel);border:1px solid #1f2937;border-radius:14px;box-shadow:0 6px 30px rgba(0,0,0,.25)}
  .card .hd{display:flex;align-items:center;justify-content:space-between;padding:14px 16px;border-bottom:1px solid #1f2937}
  .card .bd{padding:14px 16px}
  label{font-size:13px;color:var(--muted);Margin-right:8px}
  input[type="number"],select{background:#0b1220;border:1px solid #1f2937;color:var(--ink);border-radius:10px;padding:8px 10px;outline:none}
  input[type="checkbox"]{vertical-align:middle;margin-right:6px}
  button{background:#2563eb;border:0;color:#fff;border-radius:10px;padding:10px 14px;cursor:pointer}
  button:disabled{opacity:.6;cursor:not-allowed}
  .grid{display:grid;gap:4px;user-select:none;touch-action:none}
  .cell{width:36px;height:36px;display:flex;align-items:center;justify-content:center;background:#0b1220;border:1px solid #1f2937;border-radius:8px;font-weight:700;text-transform:uppercase;transition:transform .06s}
  .cell:hover{transform:scale(1.04)}
  .cell.sel{outline:2px solid var(--sel);outline-offset:0}
  .cell.found{background:rgba(22,163,74,.18);border-color:rgba(22,163,74,.55)}
  .list{display:flex;flex-wrap:wrap;gap:8px}
  .chip{background:var(--chip);border:1px solid #1f2937;color:#e2e8f0;padding:6px 10px;border-radius:999px;font-size:13px}
  .chip.ok{background:rgba(22,163,74,.18);border-color:rgba(22,163,74,.55);color:#a7f3d0;text-decoration:line-through}
  .muted{color:var(--muted)}
  .row{display:flex;flex-wrap:wrap;gap:10px;align-items:center}
  .row+.row{margin-top:10px}
  .score{font-weight:700}
  .msg{margin-top:10px;font-size:13px}
  .msg.err{color:var(--warn)}
  .msg.ok{color:var(--accent)}
</style>
</head>
<body>
<header><h1>WordSearch • Cliente</h1></header>

<div class="wrap">

  <section class="card">
    <div class="hd">
      <div class="row">
        <label for="category">Categoria</label>
        <select id="category">
          <option value="animais">animais</option>
          <option value="frutas">frutas</option>
          <option value="cores">cores</option>
          <option value="Cultura e Época">Cultura e Época</option>
        </select>
        <label for="rows">Linhas</label><input id="rows" type="number" min="6" max="40" value="15">
        <label for="cols">Colunas</label><input id="cols" type="number" min="6" max="40" value="15">
      </div>
      <div class="row">
        <label><input id="h" type="checkbox" checked>Horizontal</label>
        <label><input id="v" type="checkbox" checked>Vertical</label>
        <label><input id="d" type="checkbox" checked>Diagonal</label>
        <label><input id="b" type="checkbox" checked>Ao contrário</label>
        <button id="btnNew">Novo Tabuleiro</button>
      </div>
    </div>
    <div class="bd">
      <div id="grid" class="grid"></div>
      <div id="feedback" class="msg muted"></div>
    </div>
  </section>

  <aside class="card">
    <div class="hd">
      <div>Palavras</div>
      <div class="score">Pontos: <span id="score">0</span></div>
    </div>
    <div class="bd">
      <div id="words" class="list"></div>
      <div class="msg muted" id="progress"></div>
    </div>
  </aside>

</div>

<script>
(function(){
  // chama o proxy local (frontend), que injetará os headers
  var API_BASE = "http://127.0.0.1:3003";

  var gridEl = document.getElementById("grid");
  var wordsEl = document.getElementById("words");
  var scoreEl = document.getElementById("score");
  var feedbackEl = document.getElementById("feedback");
  var progressEl = document.getElementById("progress");
  var catEl = document.getElementById("category");
  var rowsEl = document.getElementById("rows");
  var colsEl = document.getElementById("cols");
  var hEl = document.getElementById("h");
  var vEl = document.getElementById("v");
  var dEl = document.getElementById("d");
  var bEl = document.getElementById("b");
  var btnNew = document.getElementById("btnNew");

  var matrix = [];
  var allowedSet = new Set();   // normalizadas
  var displayWords = [];        // originais para UI
  var foundSet = new Set();     // normalizadas
  var score = 0;

  // seleção
  var dragging = false;
  var startCell = null;
  var lastHover = null;

  function nrm(s){
    return String(s||"").toLowerCase().normalize("NFD").replace(/[\u0300-\u036f]/g,"");
  }

  function setMsg(txt, kind){
    feedbackEl.className = "msg " + (kind||"muted");
    feedbackEl.textContent = txt||"";
  }

  function setProgress(){
    progressEl.textContent = "Encontradas: " + foundSet.size + " / " + displayWords.length;
  }

  function kebab(s){ return nrm(s).replace(/[^a-z0-9]+/g,"-"); }

  function renderWordList(){
    wordsEl.innerHTML = "";
    for (var i=0;i<displayWords.length;i++){
      var w = displayWords[i];
      var chip = document.createElement("span");
      chip.className = "chip";
      chip.id = "chip-" + kebab(w);
      chip.textContent = w;
      wordsEl.appendChild(chip);
    }
    setProgress();
  }

  function markFound(wordNorm, cells){
    if(foundSet.has(wordNorm)) return;
    foundSet.add(wordNorm);
    // pinta as células
    for (var i=0;i<cells.length;i++){
      cells[i].classList.add("found");
    }
    // risca a palavra
    for (var j=0;j<displayWords.length;j++){
      var w = displayWords[j];
      if(nrm(w) === wordNorm){
        var chip = document.getElementById("chip-" + kebab(w));
        if(chip){ chip.classList.add("ok"); }
        break;
      }
    }
    // pontuação simples: + tamanho da palavra
    score += wordNorm.length;
    scoreEl.textContent = String(score);
    setProgress();
    if(foundSet.size === displayWords.length){
      setMsg("Parabéns! Você encontrou todas as palavras.", "ok");
    }
  }

  function clearSelectionVisual(){
    var sel = gridEl.querySelectorAll(".cell.sel");
    for (var i=0;i<sel.length;i++){ sel[i].classList.remove("sel"); }
  }

  function buildGrid(){
    var rows = matrix.length;
    var cols = rows ? matrix[0].length : 0;
    gridEl.style.gridTemplateColumns = "repeat(" + cols + ", 36px)";
    gridEl.innerHTML = "";
    for (var y=0;y<rows;y++){
      for (var x=0;x<cols;x++){
        var div = document.createElement("div");
        div.className = "cell";
        div.setAttribute("data-row", String(y));
        div.setAttribute("data-col", String(x));
        div.textContent = String(matrix[y][x]||" ").toUpperCase();
        gridEl.appendChild(div);
      }
    }
  }

  function cellFromEvent(evt){
    var t = evt.target;
    if(!t || !t.classList || !t.classList.contains("cell")) return null;
    var r = parseInt(t.getAttribute("data-row"), 10);
    var c = parseInt(t.getAttribute("data-col"), 10);
    if(isNaN(r) || isNaN(c)) return null;
    return { el:t, row:r, col:c };
  }

  function collectWord(from, to){
    var dx = to.col - from.col;
    var dy = to.row - from.row;
    var sx = dx === 0 ? 0 : (dx > 0 ? 1 : -1);
    var sy = dy === 0 ? 0 : (dy > 0 ? 1 : -1);

    // precisa ser linha reta nas 8 direções
    var ax = Math.abs(dx), ay = Math.abs(dy);
    if(!(ax === 0 || ay === 0 || ax === ay)) return { ok:false };

    var steps = Math.max(ax, ay) + 1;
    var letters = [];
    var cells = [];
    var x = from.col, y = from.row;

    for (var i=0;i<steps;i++){
      letters.push(String(matrix[y][x]||""));
      var cellEl = gridEl.querySelector('.cell[data-row="'+y+'"][data-col="'+x+'"]');
      if(cellEl) cells.push(cellEl);
      x += sx; y += sy;
    }

    var joined = letters.join("");
    return { ok:true, text:joined, cells:cells };
  }

  gridEl.addEventListener("mousedown", function(evt){
    var c = cellFromEvent(evt);
    if(!c) return;
    dragging = true;
    startCell = c;
    lastHover = c;
    clearSelectionVisual();
    c.el.classList.add("sel");
    setMsg("", "muted");
  });

  gridEl.addEventListener("mousemove", function(evt){
    if(!dragging || !startCell) return;
    var c = cellFromEvent(evt);
    if(!c || (c.row === lastHover.row && c.col === lastHover.col)) return;
    clearSelectionVisual();
    lastHover = c;
    // pré-visualizar seleção válida
    var col = collectWord(startCell, c);
    if(col.ok){
      for (var i=0;i<col.cells.length;i++){
        col.cells[i].classList.add("sel");
      }
    }
  });

  function tryMatchSelection(from, to){
    var bundle = collectWord(from, to);
    if(!bundle.ok){ setMsg("Seleção inválida. Use linhas, colunas ou diagonais.", "err"); return; }

    var word = bundle.text;
    var norm = nrm(word);
    var rev = nrm(word.split("").reverse().join(""));

    if(allowedSet.has(norm) && !foundSet.has(norm)){
      markFound(norm, bundle.cells);
      setMsg("Boa! Encontrou: " + word.toUpperCase(), "ok");
    } else if(allowedSet.has(rev) && !foundSet.has(rev)){
      markFound(rev, bundle.cells);
      setMsg("Boa! Encontrou: " + word.toUpperCase(), "ok");
    } else {
      setMsg("Seleção não corresponde a uma palavra alvo.", "err");
    }
  }

  window.addEventListener("mouseup", function(evt){
    if(!dragging){ return; }
    dragging = false;
    var end = cellFromEvent(evt);
    if(startCell && end){
      tryMatchSelection(startCell, end);
    }
    startCell = null;
    lastHover = null;
    clearSelectionVisual();
  });

  function fetchBoard(){
    setMsg("Carregando...", "muted");
    btnNew.disabled = true;
    matrix = [];
    allowedSet.clear();
    displayWords = [];
    foundSet.clear();
    score = 0;
    scoreEl.textContent = "0";
    wordsEl.innerHTML = "";
    gridEl.innerHTML = "";

    var cat = catEl.value || "animais";
    var linhas = rowsEl.value || "15";
    var colunas = colsEl.value || "15";
    var horizontal = hEl.checked ? "true" : "false";
    var vertical = vEl.checked ? "true" : "false";
    var diagonal = dEl.checked ? "true" : "false";
    var backwards = bEl.checked ? "true" : "false";

    var url = API_BASE + "/api/v1/wordsearch?category=" + encodeURIComponent(cat) +
      "&linhas=" + encodeURIComponent(linhas) +
      "&colunas=" + encodeURIComponent(colunas) +
      "&quantity=" + encodeURIComponent("999") + // deixa o back limitar
      "&horizontal=" + horizontal +
      "&vertical=" + vertical +
      "&diagonal=" + diagonal +
      "&backwards=" + backwards;

    fetch(url, { method:"GET" })
      .then(function(r){ if(!r.ok) throw new Error("HTTP " + r.status); return r.json(); })
      .then(function(data){
        // aceita dois formatos: matriz direta ([][]string) ou {matrix, words}
        if(Array.isArray(data)){
          matrix = data;
          displayWords = []; // sem lista, jogo sem pontuação
          setMsg("O backend não retornou a lista de palavras (campo 'words'). A seleção visual funciona, mas não há pontuação.", "err");
        } else {
          matrix = data.board || [];
          var words = data.words || [];
          for (var i=0;i<words.length;i++){
            var w = String(words[i]||"").trim();
            if(!w) continue;
            displayWords.push(w);
            allowedSet.add(nrm(w));
          }
        }

        if(!matrix || !matrix.length){ throw new Error("Matriz vazia"); }
        buildGrid();
        renderWordList();
        setMsg("Arraste para selecionar palavras.", "muted");
      })
      .catch(function(err){
        setMsg("Erro ao carregar: " + err.message, "err");
      })
      .finally(function(){ btnNew.disabled = false; });
  }

  btnNew.addEventListener("click", fetchBoard);
  // primeiro load
  fetchBoard();
})();
</script>
</body>
</html>
`

func proxyHandler(w http.ResponseWriter, r *http.Request) {
	// encaminha para backend preservando path e query; se caminho for apenas /api ou /api/,
	// mapeia para /api/v1/wordsearch.
	backendBase := "http://127.0.0.1:8080"

	// forma a URL de destino
	var backendPath string
	if r.URL.Path == "/api" || r.URL.Path == "/api/" {
		backendPath = "/api/v1/wordsearch"
	} else {
		// encaminha o path exatamente como recebido (ex: /api/v1/wordsearch -> /api/v1/wordsearch)
		backendPath = r.URL.Path
	}
	target := backendBase + backendPath
	if r.URL.RawQuery != "" {
		target = target + "?" + r.URL.RawQuery
	}

	// cria a requisição ao backend e injeta headers de autorização
	req, err := http.NewRequest(r.Method, target, nil)
	if err != nil {
		http.Error(w, "Erro interno ao criar requisição: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// copiar alguns headers úteis (User-Agent, Accept)
	if ua := r.Header.Get("User-Agent"); ua != "" {
		req.Header.Set("User-Agent", ua)
	}
	if accept := r.Header.Get("Accept"); accept != "" {
		req.Header.Set("Accept", accept)
	}

	// escolhe client_id / api_key: primeiro tenta variáveis de ambiente, senão usa DEFAULTs
	clientID := os.Getenv("PROXY_CLIENT_ID")
	if clientID == "" {
		clientID = DEFAULT_PROXY_CLIENT_ID
	}
	apiKey := os.Getenv("PROXY_API_KEY")
	if apiKey == "" {
		apiKey = DEFAULT_PROXY_API_KEY
	}

	req.Header.Set("X-Client-Id", clientID)
	req.Header.Set("X-API-Key", apiKey)

	// faz a chamada
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		http.Error(w, "Erro ao conectar com a API: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// repassa content-type e status para o cliente
	if ct := resp.Header.Get("Content-Type"); ct != "" {
		w.Header().Set("Content-Type", ct)
	} else {
		w.Header().Set("Content-Type", "application/json")
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// Em produção substitua "*" por sua lista de domínios permitidos
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	// permitir headers do client_id e api key
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Client-Id, X-API-Key")
	fmt.Fprint(w, htmlContent)
}

func main() {
	// registra o handler para "/api" e "/api/" (aceita /api e /api/xxxx)
	http.HandleFunc("/api", proxyHandler)
	http.HandleFunc("/api/", proxyHandler)

	http.HandleFunc("/", indexHandler)

	log.Println("Frontend tester rodando em http://127.0.0.1:3003")
	log.Fatal(http.ListenAndServe(":3003", nil))
}
