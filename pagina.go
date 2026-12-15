// pagina.go — a pasta de cartório: capa de papelão com aba, fita vermelha,
// selo dourado e folhas pautadas onde a análise é carimbada.
package main

const pagina = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 525 · Jurídico Pessoal — pasta de cartório</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; min-height:100vh; font-family: Georgia, "Times New Roman", serif;
    background: radial-gradient(ellipse at 50% 0%, #5d4630 0%, #3d2c1c 55%, #2a1e12 100%);
    color:#3b2a16; padding:34px 14px 60px; }
  .pasta { position:relative; max-width:980px; margin:0 auto; background:linear-gradient(160deg,#e7c98a,#d9b26c 60%,#cda355);
    border-radius:6px 18px 14px 14px; padding:26px 30px 34px;
    box-shadow: 0 24px 50px rgba(0,0,0,.55), inset 0 1px 0 #f6e3b4; }
  .aba { position:absolute; top:-26px; left:38px; background:linear-gradient(#e7c98a,#dcb96f);
    padding:8px 26px 10px; border-radius:10px 14px 0 0; font-variant:small-caps; letter-spacing:.14em;
    font-size:14px; box-shadow: inset 0 1px 0 #f6e3b4; }
  .fita { position:absolute; top:-8px; right:120px; width:26px; height:150px;
    background:linear-gradient(90deg,#8e1f1f,#c03434 45%,#8e1f1f); border-radius:0 0 4px 4px;
    box-shadow:2px 3px 6px rgba(0,0,0,.35); }
  .fita::after { content:""; position:absolute; bottom:-14px; left:0; border-left:13px solid transparent;
    border-right:13px solid transparent; border-top:14px solid #a52a2a; }
  .selo { position:absolute; top:96px; right:86px; width:104px; height:104px; border-radius:50%;
    background:radial-gradient(circle at 38% 34%, #ffe9a8, #d9a93c 55%, #a87a1e 85%);
    border:3px dashed #8a6414; display:flex; flex-direction:column; align-items:center; justify-content:center;
    text-align:center; font-variant:small-caps; letter-spacing:.08em; color:#5c430c;
    box-shadow:0 4px 10px rgba(0,0,0,.35), inset 0 0 0 6px rgba(255,244,200,.45); transform:rotate(-8deg); }
  .selo b { font-size:21px; line-height:1; } .selo span { font-size:10.5px; }
  h1 { margin:6px 0 2px; font-size:34px; font-variant:small-caps; letter-spacing:.04em; }
  .slogan { margin:0 0 4px; font-style:italic; color:#6b4d20; }
  .protocolo { font-family:"Courier New",monospace; font-size:13px; color:#6b4d20; margin-bottom:16px; }
  .folha { background: repeating-linear-gradient(#fffaf0 0 27px, #e9dcbc 27px 28px);
    border-radius:3px; padding:20px 24px 24px; box-shadow:0 6px 16px rgba(60,40,10,.35);
    transform:rotate(-.3deg); margin-bottom:20px; }
  .folha h2 { margin:0 0 10px; font-variant:small-caps; letter-spacing:.1em; font-size:19px;
    border-bottom:2px double #8a6d3b; padding-bottom:6px; }
  .botoes { display:flex; flex-wrap:wrap; gap:8px; margin-bottom:12px; }
  button { font-family:inherit; cursor:pointer; background:#fffaf0; border:1.5px solid #8a6d3b;
    border-radius:3px; padding:7px 14px; font-size:14.5px; color:#4a3419; }
  button:hover { background:#f3e9d2; }
  button.carimbar { background:#8e1f1f; color:#fff3e0; border-color:#6d1414; font-variant:small-caps; letter-spacing:.08em; }
  textarea { width:100%; min-height:150px; font-family:"Courier New",monospace; font-size:13.5px;
    background:rgba(255,255,255,.55); border:1px solid #b99b5f; border-radius:3px; padding:10px; color:#3b2a16; }
  .linha { display:flex; flex-wrap:wrap; gap:14px; align-items:flex-end; }
  label { font-size:13.5px; font-variant:small-caps; letter-spacing:.06em; display:block; margin-bottom:4px; }
  input { font-family:"Courier New",monospace; font-size:14px; padding:7px 9px; border:1px solid #b99b5f;
    border-radius:3px; background:rgba(255,255,255,.6); color:#3b2a16; }
  .nota { display:inline-block; border:3px solid #2e6b34; color:#2e6b34; border-radius:6px;
    padding:4px 16px; font-size:26px; font-weight:bold; transform:rotate(-4deg); letter-spacing:.05em;
    font-family:"Courier New",monospace; background:rgba(255,255,255,.35); }
  .nota.baixa { border-color:#a83232; color:#a83232; }
  .nota.media { border-color:#b07d2b; color:#b07d2b; }
  ul.clausulas { list-style:none; margin:12px 0; padding:0; columns:2; column-gap:34px; }
  ul.clausulas li { padding:3px 0; font-size:15px; break-inside:avoid; }
  .ok { color:#2e6b34; font-weight:bold; } .falta { color:#a83232; font-weight:bold; }
  .alerta { background:rgba(168,50,50,.08); border-left:4px solid #a83232; padding:7px 12px; margin:7px 0; font-size:14.5px; }
  .ficha { font-family:"Courier New",monospace; font-size:13.5px; line-height:1.65; }
  .ressalva { border:2px solid #8e1f1f; border-radius:4px; padding:12px 16px; background:rgba(255,250,240,.75);
    font-size:14.5px; }
  .ressalva b { color:#8e1f1f; font-variant:small-caps; letter-spacing:.06em; }
  table { width:100%; border-collapse:collapse; font-size:14.5px; }
  td, th { border-bottom:1px dotted #b99b5f; padding:6px 8px; text-align:left; vertical-align:top; }
  th { font-variant:small-caps; letter-spacing:.08em; }
  .rodape { text-align:center; color:#cbb27f; font-size:13px; margin-top:18px; font-style:italic; }
  @media (max-width:680px){ ul.clausulas{columns:1} .selo{display:none} .fita{right:26px} }
</style>
</head>
<body>
<div class="pasta">
  <div class="aba">Cartório · Pasta nº 525</div>
  <div class="fita"></div>
  <div class="selo"><span>fé pública</span><b>525</b><span>local &amp; privado</span></div>
  <h1>Jurídico Pessoal</h1>
  <p class="slogan">A pasta de cartório que lê o contrato com você, antes da assinatura.</p>
  <p class="protocolo">PROTOCOLO Nº 525/2026 · FOLHA 01 · NADA SAI DESTA MÁQUINA · 127.0.0.1:5250</p>

  <section class="folha">
    <h2>Folha 1 — o contrato sob a lupa</h2>
    <div class="botoes" id="exemplos"></div>
    <textarea id="texto" placeholder="Cole aqui o texto do contrato (ele fica só nesta máquina)…"></textarea>
    <p style="margin:12px 0 0"><button class="carimbar" id="analisar">Carimbar análise</button></p>
    <div id="resultado" style="margin-top:16px"></div>
  </section>

  <section class="folha">
    <h2>Folha 2 — agenda de vencimento</h2>
    <div class="linha">
      <div><label for="inicio">Início (dd/mm/aaaa)</label><input id="inicio" value="01/03/2026" size="12"></div>
      <div><label for="meses">Vigência (meses)</label><input id="meses" type="number" value="6" min="0" size="5"></div>
      <div><label for="ref">Contar a partir de</label><input id="ref" value="15/12/2026" size="12"></div>
      <button id="calcular">Anotar na agenda</button>
    </div>
    <p class="ficha" id="prazo"></p>
  </section>

  <section class="folha">
    <h2>Folha 3 — prazos do consumidor (conferência rápida)</h2>
    <table><thead><tr><th>Direito</th><th>Prazo</th><th>Nota</th></tr></thead><tbody id="direitos"></tbody></table>
  </section>

  <p class="ressalva"><b>Ressalva lavrada em ata:</b> esta pasta organiza a leitura e aponta o que conferir —
  <strong>não é aconselhamento jurídico e não substitui um advogado</strong>. Contrato importante ou dúvida real:
  leve a pasta a um profissional.</p>
</div>
<p class="rodape">ARA 525 · família de agentes de domínio · Go só com a biblioteca padrão · sem nuvem, sem conta, sem telemetria</p>

<script>
var textosDemo = [];
function esc(s){ return String(s).replace(/[&<>"]/g, function(c){ return {"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c]; }); }
function mostrarAnalise(a){
  var classe = a.completude >= 75 ? "" : (a.completude >= 50 ? "media" : "baixa");
  var html = '<span class="nota ' + classe + '">' + a.completude + '/100</span> ';
  html += '<strong>' + esc(a.titulo) + '</strong> · ' + a.palavras + ' palavras';
  html += '<ul class="clausulas">';
  a.clausulas.forEach(function(cl){
    html += '<li><span class="' + (cl.presente ? "ok" : "falta") + '">' + (cl.presente ? "✓" : "✗") + '</span> ' + esc(cl.nome) + '</li>';
  });
  html += '</ul><p class="ficha">VALORES: ' + esc(a.valores.join(", ") || "—") +
          '<br>PERCENTUAIS: ' + esc(a.percentuais.join(", ") || "—") +
          '<br>PRAZOS NO TEXTO: ' + esc(a.prazos.join(", ") || "—") +
          '<br>DATAS: ' + esc(a.datas.join(", ") || "—") + '</p>';
  if (a.alertas.length === 0) html += '<p>Nenhum alerta — pasta em ordem. ✓</p>';
  a.alertas.forEach(function(al){ html += '<p class="alerta">⚠ ' + esc(al) + '</p>'; });
  document.getElementById("resultado").innerHTML = html;
}
fetch("/api/demo").then(function(r){ return r.json(); }).then(function(d){
  var caixa = document.getElementById("exemplos");
  d.analises.forEach(function(a, i){
    var b = document.createElement("button");
    b.textContent = "Exemplo " + (i+1) + ": " + a.titulo.split("—")[0].trim() + " (" + a.completude + "/100)";
    b.onclick = function(){ mostrarAnalise(a); };
    caixa.appendChild(b);
  });
  mostrarAnalise(d.analises[0]);
  document.getElementById("direitos").innerHTML = d.direitos.map(function(x){
    return "<tr><td>" + esc(x.nome) + "</td><td><strong>" + esc(x.prazo) + "</strong></td><td>" + esc(x.nota) + "</td></tr>";
  }).join("");
});
document.getElementById("analisar").onclick = function(){
  var texto = document.getElementById("texto").value.trim();
  if (!texto) { document.getElementById("resultado").innerHTML = '<p class="alerta">Cole o texto do contrato na folha antes de carimbar.</p>'; return; }
  fetch("/api/analisar", { method:"POST", headers:{"Content-Type":"application/json"},
    body: JSON.stringify({ titulo:"contrato colado na pasta", texto:texto }) })
    .then(function(r){ return r.json(); }).then(mostrarAnalise);
};
document.getElementById("calcular").onclick = function(){
  fetch("/api/prazo", { method:"POST", headers:{"Content-Type":"application/json"},
    body: JSON.stringify({ inicio:document.getElementById("inicio").value,
      meses:Number(document.getElementById("meses").value),
      referencia:document.getElementById("ref").value }) })
    .then(function(r){ return r.json(); }).then(function(d){
      document.getElementById("prazo").textContent = d.erro ? ("Erro: " + d.erro)
        : ("VENCIMENTO: " + d.vencimento + " · faltam " + d.dias_restantes + " dias (" + d.nivel + ")");
    });
};
</script>
</body>
</html>
`
