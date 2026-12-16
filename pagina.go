package main

import (
	"fmt"
	"html"
	"math"
	"strings"
)

// PaginaHTML: placa de Petri sobre a bancada de azulejos do laboratório —
// colônias vivas (mutantes sobreviventes) e murchas (mortos), etiqueta da
// placa com o mutation score e caderno de laboratório com o relatório.
func PaginaHTML() string {
	rel := RelatorioDemo()
	var mutantes []Mutante
	for _, regra := range rel.Regras {
		mutantes = append(mutantes, regra.Mutantes...)
	}
	var colonias strings.Builder
	for i, m := range mutantes {
		angulo := float64(i) * 2.399963
		raio := 8 + 38*math.Sqrt(float64(i+1)/float64(len(mutantes)))
		x := 50 + raio*math.Cos(angulo)
		y := 50 + raio*math.Sin(angulo)
		classe := "morta"
		if m.Status == "sobreviveu" {
			classe = "viva"
		}
		fmt.Fprintf(&colonias,
			`<span class="colonia %s" style="left:%.1f%%;top:%.1f%%" title="%s · %s — %s"></span>`,
			classe, x, y, m.ID, html.EscapeString(m.Operador), html.EscapeString(m.Descricao))
	}
	var linhas strings.Builder
	for _, regra := range rel.Regras {
		fmt.Fprintf(&linhas, `<h3>%s <code>%s</code></h3><p class="meta">casos no original: %d/%d · mutantes: %d mortos, %d vivos</p>`,
			html.EscapeString(regra.Nome), html.EscapeString(regra.Expressao),
			regra.CasosOkOriginal, regra.CasosTotal, regra.Mortos, regra.Sobreviventes)
		for _, m := range regra.Mutantes {
			if m.Status == "morto" {
				fmt.Fprintf(&linhas, `<div class="linha morto"><span class="selo morto">✗ morto</span> <b>%s</b> <code>%s</code> %s <small>(morto por “%s”)</small></div>`,
					m.ID, html.EscapeString(m.Operador), html.EscapeString(m.Descricao), html.EscapeString(m.MortoPor))
			} else {
				fmt.Fprintf(&linhas, `<div class="linha vivo"><span class="selo vivo">● vivo</span> <b>%s</b> <code>%s</code> %s<br><code class="mutada">%s</code></div>`,
					m.ID, html.EscapeString(m.Operador), html.EscapeString(m.Descricao), html.EscapeString(m.ExpressaoMutada))
			}
		}
	}
	return fmt.Sprintf(`<!DOCTYPE html><html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 736 — Testes de Mutação</title><style>
*{box-sizing:border-box}body{margin:0;font-family:Georgia,'Times New Roman',serif;color:#14532d;
background:repeating-linear-gradient(0deg,#cfe3dd 0 52px,#a8c8bf 52px 54px),
repeating-linear-gradient(90deg,#cfe3dd 0 52px,#a8c8bf 52px 54px)}
.bancada{max-width:1060px;margin:0 auto;padding:26px 20px 48px}
.topo{display:flex;gap:30px;flex-wrap:wrap;align-items:flex-start}
.placa-wrap{flex:0 0 auto;text-align:center}
.placa{position:relative;width:430px;height:430px;max-width:88vw;aspect-ratio:1;border-radius:50%%;
background:radial-gradient(circle at 36%% 30%%,#fdf6d8,#f4e9c8 62%%,#e8d9a8);
border:10px solid #7fb3a3;box-shadow:0 18px 38px rgba(20,60,45,.4),inset 0 0 60px rgba(160,130,60,.35)}
.placa::after{content:"";position:absolute;left:12%%;top:6%%;width:46%%;height:20%%;border-radius:50%%;
background:rgba(255,255,255,.4);transform:rotate(-24deg)}
.colonia{position:absolute;width:34px;height:34px;margin:-17px;border-radius:50%%;z-index:2}
.colonia.viva{background:radial-gradient(circle at 38%% 34%%,#a9dfbf,#2e9e5b 58%%,#1e6b3c);
border:3px solid #1e6b3c;box-shadow:0 0 14px rgba(46,158,91,.75)}
.colonia.morta{width:24px;height:24px;margin:-12px;background:#9a938a;border:2px solid #6e675e;opacity:.8}
.colonia.morta::before,.colonia.morta::after{content:"";position:absolute;left:2px;right:2px;top:50%%;
height:2px;background:#6e675e}
.colonia.morta::before{transform:rotate(45deg)}.colonia.morta::after{transform:rotate(-45deg)}
.legenda{margin-top:12px;font-style:italic;color:#2c5546}
.etiqueta{flex:1;min-width:290px;background:#fffdf4;border:3px solid #7fb3a3;border-radius:8px;
padding:22px 26px;transform:rotate(1.2deg);box-shadow:0 12px 28px rgba(20,60,45,.35)}
.etiqueta h1{margin:0;font-size:34px;line-height:1.12}
.etiqueta h1 small{display:block;font-size:13px;letter-spacing:.28em;color:#2e9e5b;text-transform:uppercase}
.etiqueta p{font-size:16.5px;line-height:1.5}
.score{font-family:ui-monospace,Menlo,monospace;font-size:21px;background:#eafaf1;
border:2px dashed #2e9e5b;border-radius:8px;padding:12px 16px}
.score b{font-size:34px;color:#1e6b3c}
.caderno{background:#fffdf4;border-radius:8px;box-shadow:0 12px 28px rgba(20,60,45,.35);
padding:8px 30px 24px;margin-top:34px;
background-image:repeating-linear-gradient(#fffdf4 0 30px,#e3ecd9 30px 31px)}
.caderno h2{margin:22px 0 6px}.caderno h3{margin:20px 0 2px}
.caderno code{font-family:ui-monospace,Menlo,monospace;font-size:13.5px;background:#eafaf1;padding:1px 6px;border-radius:4px}
.meta{margin:2px 0 8px;font-style:italic;color:#4a5d54}
.linha{padding:7px 10px;border-left:4px solid #9a938a;margin:5px 0;background:rgba(255,255,255,.65)}
.linha.vivo{border-left-color:#2e9e5b;background:#eafaf1}
.selo{font-family:ui-monospace,monospace;font-weight:bold;font-size:12.5px;color:#fff;
padding:2px 9px;border-radius:11px;white-space:nowrap}
.selo.morto{background:#6e675e}.selo.vivo{background:#2e9e5b}
.mutada{color:#1e6b3c}
.incubadora{background:linear-gradient(#2c5546,#1d3d31);color:#eafaf1;border-radius:14px;
padding:22px 26px;margin-top:34px;box-shadow:0 14px 30px rgba(20,60,45,.45);border:4px solid #7fb3a3}
.incubadora h2{margin-top:0;color:#a9dfbf}
.incubadora textarea{width:100%%;min-height:170px;font-family:ui-monospace,Menlo,monospace;font-size:13px;
background:#0f241b;color:#a9dfbf;border:2px solid #2e9e5b;border-radius:8px;padding:13px}
button{background:#2e9e5b;color:#fff;border:0;padding:13px 28px;font-family:Georgia,serif;
font-size:17px;font-weight:bold;cursor:pointer;border-radius:8px;box-shadow:0 4px 0 #14532d}
button:hover{background:#35b368}button:active{transform:translateY(3px);box-shadow:none}
footer{text-align:center;margin-top:26px;font-style:italic;color:#2c5546}
</style></head><body><div class="bancada">
<div class="topo">
  <div class="placa-wrap">
    <div class="placa" id="placa" role="img" aria-label="Placa de Petri com uma colônia por mutante da demonstração">%s</div>
    <p class="legenda">● colônia verde viva = mutante sobreviveu · ✗ murcha = algum caso matou</p>
  </div>
  <header class="etiqueta">
    <h1><small>ARA 736 · cultura de mutantes</small>Testes de Mutação</h1>
    <p><b>Seus testes testados: eles pegam o erro mesmo?</b> Cada regra vira uma
    cultura: trocamos operadores, mexemos na fronteira, somamos ±1 nas constantes
    e negamos condições. Se nenhum caso de teste percebe a mudança, o mutante
    <b>sobrevive</b> — e a colônia verde mostra onde falta teste.</p>
    <p class="score" id="score">mutation score da demo: <b>%.1f%%</b><br>
    %d mortos · %d sobreviventes de %d mutantes<br><i>%s</i></p>
  </header>
</div>

<main class="caderno" id="caderno">
  <h2>Caderno de laboratório — cultura da demonstração</h2>
  <div id="linhas">%s</div>
</main>

<section class="incubadora">
  <h2>Incubadora — cultive as suas regras</h2>
  <p>Edite o JSON (regras com expressão e casos) e incube: a mutação roda aqui,
     em 127.0.0.1, sem sair da máquina. Expressões aceitam <code>+ - * / %%</code>,
     comparações, <code>&amp;&amp;</code>, <code>||</code>, <code>!</code> e parênteses.</p>
  <textarea id="regras" spellcheck="false">%s</textarea>
  <p><button id="incubar" type="button">Incubar mutantes 🧫</button> <span id="aviso" role="status"></span></p>
</section>
<footer>ARA 736 · porta 7360 · nenhuma cultura sai deste laboratório</footer>
</div>
<script>
const $=id=>document.getElementById(id);
const esc=s=>String(s).replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
function renderizar(r){
  $('score').innerHTML='mutation score: <b>'+r.score.toFixed(1).replace('.',',')+'%%</b><br>'+
    r.mortos+' mortos · '+r.sobreviventes+' sobreviventes de '+r.total_mutantes+' mutantes<br><i>'+esc(r.veredito)+'</i>';
  const todos=r.regras.flatMap(g=>g.mutantes);
  $('placa').innerHTML=todos.map((m,i)=>{
    const ang=i*2.399963, raio=8+38*Math.sqrt((i+1)/Math.max(todos.length,1));
    const x=50+raio*Math.cos(ang), y=50+raio*Math.sin(ang);
    return '<span class="colonia '+(m.status==='sobreviveu'?'viva':'morta')+
      '" style="left:'+x.toFixed(1)+'%%;top:'+y.toFixed(1)+'%%" title="'+
      esc(m.id+' · '+m.operador+' — '+m.descricao)+'"></span>';
  }).join('');
  $('linhas').innerHTML=r.regras.map(g=>
    '<h3>'+esc(g.nome)+' <code>'+esc(g.expressao)+'</code></h3>'+
    '<p class="meta">casos no original: '+g.casos_ok_original+'/'+g.casos_total+
    ' · mutantes: '+g.mortos+' mortos, '+g.sobreviventes+' vivos</p>'+
    (g.erro?'<div class="linha vivo">erro na expressão: '+esc(g.erro)+'</div>':'')+
    g.mutantes.map(m=>m.status==='morto'
      ? '<div class="linha morto"><span class="selo morto">✗ morto</span> <b>'+m.id+'</b> <code>'+
        esc(m.operador)+'</code> '+esc(m.descricao)+' <small>(morto por “'+esc(m.morto_por)+'”)</small></div>'
      : '<div class="linha vivo"><span class="selo vivo">● vivo</span> <b>'+m.id+'</b> <code>'+
        esc(m.operador)+'</code> '+esc(m.descricao)+'<br><code class="mutada">'+esc(m.expressao_mutada)+'</code></div>'
    ).join('')
  ).join('');
}
$('incubar').onclick=async()=>{
  let corpo;
  try{ corpo=JSON.parse($('regras').value); }
  catch(e){ $('aviso').textContent='JSON inválido: '+e.message; return; }
  const r=await fetch('/api/mutar',{method:'POST',headers:{'Content-Type':'application/json'},
    body:JSON.stringify(corpo)});
  if(!r.ok){ $('aviso').textContent='A incubadora recusou: '+await r.text(); return; }
  const d=await r.json();
  $('aviso').textContent='cultura pronta: score '+d.score.toFixed(1).replace('.',',')+'%%.';
  renderizar(d);
  window.scrollTo({top:0,behavior:'smooth'});
};
</script></body></html>`,
		colonias.String(), rel.Score, rel.Mortos, rel.Sobreviventes, rel.TotalMutantes,
		html.EscapeString(rel.Veredito), linhas.String(),
		html.EscapeString(string(RegrasDemoJSON)))
}
