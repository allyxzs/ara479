package main

// UI-objeto: caderneta de poupança antiga, com pautas, margem vermelha,
// furos da espiral, abas de página e carimbos do banco. Sem fontes ou
// bibliotecas externas — só CSS/SVG desenhados à mão, funciona offline.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 479 Juros — caderneta</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; min-height:100vh; font-family: Georgia, 'Times New Roman', serif; color:#243447;
    background:
      radial-gradient(ellipse at 20% 10%, #2e5d46 0, transparent 55%),
      radial-gradient(ellipse at 85% 90%, #173d2c 0, transparent 50%),
      repeating-linear-gradient(93deg, #1d4a35 0 3px, #1a4230 3px 6px); }
  .mesa { max-width:1060px; margin:0 auto; padding:34px 18px 60px; position:relative; }
  /* capa da caderneta aparecendo atrás das páginas */
  .capa { position:absolute; inset:22px 4px 44px 4px; background:linear-gradient(160deg,#14532d,#0c3a20);
    border-radius:10px 18px 18px 10px; transform:rotate(-.6deg); box-shadow:0 24px 50px rgba(0,0,0,.55); }
  .capa span { position:absolute; right:26px; bottom:14px; color:#d9c98a; letter-spacing:.35em; font-size:12px; }
  .caderneta { position:relative; display:grid; grid-template-columns: 340px 1fr; min-height:640px;
    background:
      linear-gradient(90deg, transparent 0 62px, rgba(196,106,90,.75) 62px 64px, transparent 64px),
      repeating-linear-gradient(0deg, transparent 0 27px, rgba(120,140,100,.45) 27px 28px),
      linear-gradient(105deg, #f7eed2, #f1e3ba 55%, #ead9a8);
    border-radius:6px 14px 14px 6px; box-shadow: inset 0 0 60px rgba(140,110,50,.35), 0 10px 30px rgba(0,0,0,.4);
    overflow:hidden; }
  /* furos da espiral */
  .furos { position:absolute; left:14px; top:0; bottom:0; width:22px;
    background-image: radial-gradient(circle at 11px 11px, #20402f 7px, #cbbd8d 8px, transparent 9px);
    background-size:22px 46px; background-repeat:repeat-y; opacity:.9; }
  .pagina-esq { padding:30px 26px 30px 84px; border-right:2px dashed rgba(120,95,45,.45); position:relative; }
  .pagina-dir { padding:30px 34px 30px 30px; position:relative; min-width:0; }
  .banco { text-align:center; border:3px double #1e5c3a; padding:10px 6px 8px; margin-bottom:18px; background:rgba(255,252,235,.5); }
  .banco .nome { font-size:21px; letter-spacing:.14em; color:#14532d; font-weight:bold; }
  .banco .sub { font-size:11px; letter-spacing:.28em; color:#7a6430; margin-top:3px; }
  h1 { font-size:30px; margin:6px 0 2px; color:#1e3a5f; }
  h1 .num { color:#a33327; }
  .slogan { font-style:italic; color:#5a4a2a; margin:0 0 20px; font-size:15px; }
  /* abas de página */
  .abas { display:flex; flex-wrap:wrap; gap:6px; margin-bottom:20px; }
  .abas button { font-family:inherit; cursor:pointer; border:1.5px solid #8a7a4a; border-bottom:none;
    background:#e4d29c; color:#4a3d1e; padding:7px 11px 5px; border-radius:8px 8px 0 0; font-size:13.5px;
    box-shadow:0 -2px 4px rgba(90,70,20,.25); }
  .abas button.ativa { background:#fdf6da; color:#14532d; font-weight:bold; transform:translateY(2px); }
  label { display:block; font-size:12.5px; letter-spacing:.08em; color:#6b5726; margin:14px 0 3px; text-transform:uppercase; }
  input { width:100%; font-family:'Courier New',monospace; font-size:19px; color:#1e3a5f; background:transparent;
    border:none; border-bottom:2px dotted #8a7a4a; padding:3px 2px; outline:none; }
  input:focus { border-bottom:2px solid #14532d; background:rgba(255,252,235,.6); }
  .dica { font-size:12px; color:#8a7a4a; font-style:italic; margin-top:2px; }
  #carimbar { margin-top:26px; width:100%; cursor:pointer; font-family:'Courier New',monospace; font-weight:bold;
    font-size:17px; letter-spacing:.12em; color:#fdf6da; background:linear-gradient(180deg,#1e5c3a,#14532d);
    border:2px solid #0c3a20; border-radius:8px; padding:13px; box-shadow:0 4px 0 #0c3a20; }
  #carimbar:active { transform:translateY(3px); box-shadow:0 1px 0 #0c3a20; }
  .privado { margin-top:18px; font-size:12.5px; color:#6b5726; font-style:italic; line-height:1.5; }
  /* carimbos */
  .carimbo { display:inline-block; border:3px solid #a33327; color:#a33327; border-radius:6px;
    font-family:'Courier New',monospace; font-weight:bold; padding:6px 14px; text-align:center;
    transform:rotate(-7deg); opacity:.88; mix-blend-mode:multiply; letter-spacing:.06em; }
  .carimbo.roxo { border-color:#7a3b8f; color:#7a3b8f; transform:rotate(5deg); }
  .carimbo.verde { border-color:#1e5c3a; color:#1e5c3a; transform:rotate(-3deg); }
  .carimbo small { display:block; font-size:10px; letter-spacing:.3em; font-weight:normal; }
  .carimbo .valor { font-size:21px; }
  @keyframes bater { 0%{transform:scale(2.4) rotate(-16deg);opacity:0} 60%{transform:scale(.94) rotate(-7deg);opacity:1} 100%{transform:scale(1) rotate(-7deg)} }
  .bate { animation:bater .28s ease-out; }
  .resumo { display:flex; flex-wrap:wrap; gap:18px 26px; align-items:center; min-height:96px; margin-bottom:8px; }
  .titulo-dir { font-size:13px; letter-spacing:.3em; color:#7a6430; border-bottom:1px solid #b3a06a; padding-bottom:6px; margin-bottom:14px; }
  .erro { color:#a33327; font-family:'Courier New',monospace; font-weight:bold; min-height:22px; }
  .livro { max-height:430px; overflow:auto; border-top:2px solid #8a7a4a; }
  table { width:100%; border-collapse:collapse; font-family:'Courier New',monospace; font-size:13.5px; }
  th { text-align:right; color:#6b5726; font-size:11px; letter-spacing:.1em; padding:7px 8px; position:sticky; top:0; background:#f1e3ba; }
  th:first-child, td:first-child { text-align:left; }
  td { text-align:right; padding:4.5px 8px; color:#1e3a5f; border-bottom:1px solid rgba(150,130,80,.35); }
  tr:nth-child(even) td { background:rgba(255,252,235,.45); }
  .assinatura { margin-top:20px; text-align:right; color:#5a4a2a; font-style:italic; font-size:14px; }
  .assinatura b { font-family:'Segoe Script','Brush Script MT',cursive; font-size:21px; color:#1e3a5f; font-weight:normal; }
  .oculto { display:none; }
  @media (max-width:820px){ .caderneta{grid-template-columns:1fr} .pagina-esq{border-right:none;border-bottom:2px dashed rgba(120,95,45,.45)} }
</style>
</head>
<body>
<div class="mesa">
  <div class="capa"><span>CADERNETA DE POUPANÇA · ARA</span></div>
  <main class="caderneta">
    <div class="furos"></div>
    <section class="pagina-esq">
      <div class="banco"><div class="nome">BANCO ARA</div><div class="sub">AGÊNCIA 479 · DESDE SEMPRE LOCAL</div></div>
      <h1><span class="num">479</span> Juros</h1>
      <p class="slogan">Cada mês carimbado, cada real explicado.</p>
      <nav class="abas" id="abas">
        <button data-modo="composto" class="ativa">Poupança</button>
        <button data-modo="price">Price</button>
        <button data-modo="sac">SAC</button>
        <button data-modo="comparar">Price × SAC</button>
      </nav>
      <label id="rot-principal" for="principal">Depósito inicial (R$)</label>
      <input id="principal" type="number" step="any" value="10000">
      <label for="taxa">Taxa (% ao mês)</label>
      <input id="taxa" type="number" step="any" value="0.8">
      <div class="dica" id="dica-taxa"></div>
      <label for="meses">Meses</label>
      <input id="meses" type="number" step="1" value="24">
      <div id="extras">
        <label for="aporte">Aporte mensal (R$)</label>
        <input id="aporte" type="number" step="any" value="500">
        <label for="inflacao">Inflação (% ao mês)</label>
        <input id="inflacao" type="number" step="any" value="0.4">
        <div class="dica">O saldo real desconta a inflação acumulada.</div>
      </div>
      <button id="carimbar">CARIMBAR CÁLCULO</button>
      <p class="privado">Esta caderneta nunca sai da sua mesa: o cálculo roda em 127.0.0.1:4790, na sua máquina, sem nuvem e sem conta.</p>
    </section>
    <section class="pagina-dir">
      <div class="titulo-dir">LANÇAMENTOS · MÊS A MÊS</div>
      <div class="resumo" id="resumo"></div>
      <p class="erro" id="erro"></p>
      <div class="livro"><table id="tabela"></table></div>
      <p class="assinatura">conferido por <b>F.R.I.D.A.Y, gerente da agência 479</b></p>
    </section>
  </main>
</div>
<script>
var modo = 'composto';
var $ = function(id){ return document.getElementById(id); };
function brl(v){ return v.toLocaleString('pt-BR',{style:'currency',currency:'BRL'}); }
function num(id){ return parseFloat($(id).value.replace(',','.')); }
function carimbo(rotulo, valor, classe){
  return '<span class="carimbo bate ' + (classe||'') + '"><small>' + rotulo + '</small><span class="valor">' + valor + '</span></span>';
}
function dicaTaxa(){
  var t = num('taxa');
  if (isFinite(t)) $('dica-taxa').textContent = 'equivale a ' + ((Math.pow(1+t/100,12)-1)*100).toFixed(2).replace('.',',') + '% ao ano';
}
$('taxa').addEventListener('input', dicaTaxa); dicaTaxa();

var padroes = {
  composto: {principal:10000, taxa:0.8, meses:24, rotulo:'Depósito inicial (R$)'},
  price:    {principal:300000, taxa:0.85, meses:360, rotulo:'Valor financiado (R$)'},
  sac:      {principal:300000, taxa:0.85, meses:360, rotulo:'Valor financiado (R$)'},
  comparar: {principal:300000, taxa:0.85, meses:360, rotulo:'Valor financiado (R$)'}
};
$('abas').addEventListener('click', function(ev){
  var b = ev.target.closest('button'); if (!b) return;
  modo = b.dataset.modo;
  document.querySelectorAll('#abas button').forEach(function(x){ x.classList.toggle('ativa', x===b); });
  var p = padroes[modo];
  $('principal').value = p.principal; $('taxa').value = p.taxa; $('meses').value = p.meses;
  $('rot-principal').textContent = p.rotulo;
  $('extras').classList.toggle('oculto', modo !== 'composto');
  dicaTaxa(); calcular();
});

function tabela(cabecalho, linhas){
  var html = '<tr>' + cabecalho.map(function(c){ return '<th>'+c+'</th>'; }).join('') + '</tr>';
  html += linhas.map(function(l){ return '<tr>' + l.map(function(c){ return '<td>'+c+'</td>'; }).join('') + '</tr>'; }).join('');
  $('tabela').innerHTML = html;
}

function calcular(){
  $('erro').textContent = '';
  var corpo = {principal:num('principal'), taxa_mensal_pct:num('taxa'), meses:parseInt($('meses').value,10)};
  if (modo === 'composto'){ corpo.aporte_mensal = num('aporte'); corpo.inflacao_mensal_pct = num('inflacao'); }
  fetch('/api/' + modo, {method:'POST', headers:{'Content-Type':'application/json'}, body:JSON.stringify(corpo)})
    .then(function(r){ return r.json().then(function(j){ return {ok:r.ok, j:j}; }); })
    .then(function(res){
      if (!res.ok){ $('erro').textContent = '⚠ ' + (res.j.erro || 'não deu para carimbar'); return; }
      var j = res.j;
      if (modo === 'composto'){
        $('resumo').innerHTML =
          carimbo('SALDO FINAL', brl(j.saldo_final)) +
          carimbo('SALDO REAL', brl(j.saldo_real), 'roxo') +
          carimbo('JUROS GANHOS', brl(j.juros_totais), 'verde');
        tabela(['MÊS','JUROS','APORTE','SALDO','SALDO REAL'], j.tabela.map(function(l){
          return [l.mes, brl(l.juros), brl(l.aporte), brl(l.saldo), brl(l.saldo_real)]; }));
      } else if (modo === 'comparar'){
        $('resumo').innerHTML =
          carimbo('PRICE · JUROS', brl(j.price.juros_totais)) +
          carimbo('SAC · JUROS', brl(j.sac.juros_totais), 'verde') +
          carimbo('SAC ECONOMIZA', brl(j.economia_juros_sac), 'roxo');
        tabela(['MÊS','PRICE','SALDO PRICE','SAC','SALDO SAC'], j.price.tabela.map(function(l, idx){
          var s = j.sac.tabela[idx];
          return [l.mes, brl(l.prestacao), brl(l.saldo_devedor), brl(s.prestacao), brl(s.saldo_devedor)]; }));
      } else {
        $('resumo').innerHTML =
          carimbo('1ª PRESTAÇÃO', brl(j.primeira_prestacao)) +
          carimbo('ÚLTIMA', brl(j.ultima_prestacao), 'roxo') +
          carimbo('JUROS TOTAIS', brl(j.juros_totais), 'verde');
        tabela(['MÊS','PRESTAÇÃO','JUROS','AMORTIZAÇÃO','SALDO DEVEDOR'], j.tabela.map(function(l){
          return [l.mes, brl(l.prestacao), brl(l.juros), brl(l.amortizacao), brl(l.saldo_devedor)]; }));
      }
    })
    .catch(function(){ $('erro').textContent = '⚠ a agência não respondeu (servidor local fora do ar?)'; });
}
$('carimbar').addEventListener('click', calcular);
calcular();
</script>
</body>
</html>
`
