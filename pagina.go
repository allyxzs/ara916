package main

// UI-objeto: bancada de laboratório com frascos borbulhando e caderno de campo.
const paginaHTML = `<!DOCTYPE html><html lang="pt-BR"><head><meta charset="utf-8">
<title>ARA 916 · Descoberta Científica</title><style>
body{margin:0;background:#dfe8d2;font-family:Georgia,serif;color:#2e4023}
.bancada{max-width:920px;margin:22px auto;background:linear-gradient(#f4f7ea,#e8efdb);border:3px solid #5a6b4a;border-radius:14px;padding:22px 30px 0;box-shadow:0 16px 44px #0003}
h1{margin:0;text-align:center;font-size:33px}.sub{text-align:center;color:#5a6b4a;margin:6px 0 10px}
.frascos{display:flex;justify-content:space-around;align-items:flex-end;border-bottom:22px solid #8a6b42;padding:10px 40px 0}
.frasco{text-align:center}
.corpo{width:170px;height:220px;margin:0 auto;clip-path:polygon(38% 0,62% 0,100% 100%,0 100%);background:#ffffff88;border:2px solid #5a6b4a;position:relative;overflow:hidden}
.liquido{position:absolute;bottom:0;left:0;right:0;transition:height .6s}
.bolha{position:absolute;border-radius:50%;background:#ffffffaa;animation:sobe 2.6s infinite ease-in}
@keyframes sobe{from{transform:translateY(0);opacity:.9}to{transform:translateY(-150px);opacity:0}}
.rotulo{padding:10px 0 14px;font-size:17px}
.caderno{background:#fffdf4;background-image:repeating-linear-gradient(#fffdf4,#fffdf4 27px,#d9e2c8 28px);border:1px solid #b9c4a4;border-left:8px solid #c46b7a;border-radius:4px;margin:22px 6px;padding:14px 22px;line-height:28px}
.caderno h2{margin:0;font-size:20px}
textarea{width:46%;height:52px;font-family:monospace;vertical-align:top}
button{background:#2e6b4a;color:#fff;border:0;border-radius:20px;padding:9px 22px;font-family:inherit;font-size:16px;cursor:pointer}
#resultado{font-weight:bold;white-space:pre-line}
.aviso{font-size:13px;color:#7a5a35}
input[type=text]{padding:6px;font-family:inherit;width:300px}
</style></head><body><div class="bancada">
<h1>🧪 Descoberta Científica</h1>
<p class="sub">bancada de laboratório e caderno de campo · ARA 916 · local e privado</p>
<div class="frascos">
 <div class="frasco"><div class="corpo"><div class="liquido" id="liqA" style="background:#7aa5c4cc;height:57%"></div></div>
 <div class="rotulo">controle<br><b id="mediaA">—</b></div></div>
 <div class="frasco"><div class="corpo"><div class="liquido" id="liqB" style="background:#c46b7acc;height:82%"></div></div>
 <div class="rotulo">tratamento<br><b id="mediaB">—</b></div></div>
</div>
<div class="caderno"><h2>Caderno de campo — hipóteses</h2>
<div id="hipoteses"></div>
<h2>Analisar dois grupos (seus dados ou simulados)</h2>
<textarea id="grupoA">10,12,11,13,12,11,10,12</textarea>
<textarea id="grupoB">15,17,16,18,15,17,16,17</textarea>
<p><button onclick="analisar()">Calcular efeito e teste de Welch</button></p>
<p id="resultado"></p>
<h2>Desenho fatorial 2^k</h2>
<input type="text" id="fatores" value="temperatura,dose,tempo">
<button onclick="fatorial()">Gerar corridas</button>
<p id="corridas" style="font-family:monospace;white-space:pre-line"></p>
<p class="aviso">Os valores iniciais são dados SIMULADOS de exemplo, rotulados — não são medições reais. Estatísticas clássicas (Cohen d, Hedges g, Welch) sobre os números que você fornecer; nada sai da máquina.</p>
</div></div>
<script>
document.querySelectorAll('.liquido').forEach(l=>{
  for(let i=0;i<9;i++){const b=document.createElement('span');b.className='bolha';
    const s=5+Math.random()*9;b.style.width=s+'px';b.style.height=s+'px';
    b.style.left=(15+Math.random()*70)+'%';b.style.bottom='4px';
    b.style.animationDelay=(Math.random()*2.4)+'s';l.appendChild(b);}
});
function nums(id){return document.getElementById(id).value.split(/[\s,;]+/).filter(x=>x).map(Number);}
async function analisar(){
  const r=await fetch('/api/analisar',{method:'POST',headers:{'Content-Type':'application/json'},
    body:JSON.stringify({a:nums('grupoA'),b:nums('grupoB')})});
  const j=await r.json();
  if(j.erro){document.getElementById('resultado').textContent=j.erro;return;}
  document.getElementById('mediaA').textContent=j.media_a.toFixed(2)+' ± '+j.desvio_a.toFixed(2);
  document.getElementById('mediaB').textContent=j.media_b.toFixed(2)+' ± '+j.desvio_b.toFixed(2);
  const max=Math.max(j.media_a,j.media_b)*1.25;
  document.getElementById('liqA').style.height=(j.media_a/max*100)+'%';
  document.getElementById('liqB').style.height=(j.media_b/max*100)+'%';
  document.getElementById('resultado').textContent=
    'Diferença: '+j.diferenca.toFixed(2)+' (IC95 aprox. '+j.ic95[0].toFixed(2)+' a '+j.ic95[1].toFixed(2)+')\n'+
    'Cohen d = '+j.cohen_d.toFixed(2)+' · Hedges g = '+j.hedges_g.toFixed(2)+' ('+j.interpretacao+')\n'+
    'Welch: t = '+j.t.toFixed(2)+', gl = '+j.gl.toFixed(1)+', p bilateral = '+j.p.toFixed(4);
}
async function fatorial(){
  const f=document.getElementById('fatores').value;
  const r=await fetch('/api/fatorial?fatores='+encodeURIComponent(f));
  const j=await r.json();
  document.getElementById('corridas').textContent=j.corridas.map(c=>
    'corrida '+c.ordem+' (padrão '+c.padrao+'): '+c.niveis.map(n=>n>0?'+':'−').join(' ')).join('\n');
}
fetch('/api/demo').then(r=>r.json()).then(j=>{
  document.getElementById('hipoteses').innerHTML=j.hipoteses.map(h=>
    h.id+' ['+h.status+'] '+h.enunciado).join('<br>');
  analisar();fatorial();
});
</script></body></html>`
