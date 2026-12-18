package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1620 — Cell Biology Explorer</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 500px at 12% -10%,#e879f933,transparent),radial-gradient(800px 500px at 110% 110%,#818cf82b,transparent),#070d16;color:#eef6ff}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#dbeafe;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#e879f9,#818cf8);color:#0b1220}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#a9c3d9;max-width:760px;line-height:1.55}
.grid{display:grid;grid-template-columns:minmax(300px,460px) 1fr;gap:18px;margin-top:22px}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:44px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);min-width:0}
.motif{width:100%;height:auto;display:block}
.wall{position:relative;display:flex;height:230px;border-radius:20px;overflow:hidden;border:1px solid rgba(255,255,255,.25)}
.wall .band{flex:1}.wall .hot{background:linear-gradient(180deg,#ef4444,#e879f9)}
.wall .slab{background:repeating-linear-gradient(45deg,#334155 0 14px,#1e293b 14px 28px)}
.wall .cold{background:linear-gradient(180deg,#38bdf8,#1d4ed8)}
.wall .arrows{position:absolute;inset:0;display:flex;align-items:center;justify-content:center;font-size:54px;letter-spacing:38px;color:#fff;text-shadow:0 0 18px #000}
.cellblob{position:relative;height:300px;border-radius:46% 54% 58% 42%/52% 44% 56% 48%;background:radial-gradient(circle at 35% 30%,#e879f955,rgba(255,255,255,.06) 65%);border:3px solid #e879f9;overflow:hidden}
.cellblob .org{position:absolute;border-radius:50%;opacity:.92}
.cellblob .nucleus{left:40%;top:36%;width:74px;height:74px;background:#e879f9;box-shadow:inset 0 0 0 14px rgba(0,0,0,.25)}
.helix{max-height:320px}
.big{font-size:clamp(44px,7vw,68px);font-weight:800;line-height:1.05;overflow-wrap:anywhere}
.unit{color:#e879f9;font-size:24px;font-weight:700}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px;min-width:0}
.kpi b{font-size:clamp(24px,4vw,34px);display:block;overflow-wrap:anywhere}
.kpi span{color:#a9c3d9;font-size:13px;text-transform:uppercase;letter-spacing:.06em}
.row{display:flex;flex-wrap:wrap;gap:8px 14px;justify-content:space-between;padding:12px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #e879f9}
.row .note{color:#a9c3d9;flex-basis:100%}
textarea{width:100%;min-height:120px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#050b13;color:#eef6ff;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#e879f9,#818cf8);color:#0b1220;cursor:pointer;margin-top:12px}
.note{color:#93aec4;font-size:14px;line-height:1.55;margin-top:16px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1620</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card"><h2 data-i18n="hero"></h2><div class="motif cellblob"><i class="org" style="left:30%;top:38%;width:54px;height:54px;background:#e879f9"></i><i class="org" style="left:58%;top:26%;width:30px;height:30px;background:#818cf8"></i><i class="org" style="left:66%;top:58%;width:38px;height:38px;background:#f472b6"></i><i class="org" style="left:42%;top:66%;width:24px;height:24px;background:#facc15"></i><i class="org" style="left:76%;top:36%;width:18px;height:18px;background:#4ade80"></i><i class="org" style="left:22%;top:60%;width:16px;height:16px;background:#38bdf8"></i><i class="org nucleus"></i></div>
<p class="note" data-i18n="headline"></p>
<div class="big"><span id="headline">–</span> <span class="unit" id="headline-unit"></span></div></section>
<section class="card"><h2 data-i18n="indicators"></h2><div class="kpis" id="kpis"></div>
<h2 data-i18n="details"></h2><div id="rows"></div></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="analyze"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={"en": {"title": "Cell Biology Explorer", "subtitle": "Pick a cell type, pin the organelles, and see what each one actually does.", "hero": "Cell cutaway", "headline": "Selected organelles", "indicators": "Indicators", "details": "Details", "try": "Try your own input", "tryhint": "Paste JSON with cell_type (animal|plant), selected [organelle ids] and analyze locally.", "analyze": "Analyze", "limits": "Honest limits: A study catalog of ten classic organelles with illustrative relative sizes. Real cells vary by tissue and state, some structures are debated or transient, and this does not replace a textbook, atlas or microscopy course.", "ok": "Analysis updated.", "err": "Invalid JSON or input values.", "m1": "Selected", "m2": "In catalog for this cell", "m3": "Energy organelles", "m4": "Membrane-bound", "nucleus": "Nucleus", "mitochondrion": "Mitochondrion", "ribosome": "Ribosome", "golgi": "Golgi apparatus", "lysosome": "Lysosome", "vacuole": "Vacuole", "chloroplast": "Chloroplast", "cell_wall": "Cell wall", "cytoskeleton": "Cytoskeleton", "endoplasmic_reticulum": "Endoplasmic reticulum", "nucleus_fn": "stores DNA and coordinates the cell", "mitochondrion_fn": "respiration: makes most ATP", "ribosome_fn": "builds proteins from mRNA", "golgi_fn": "modifies, sorts and ships proteins", "lysosome_fn": "digests worn-out material", "vacuole_fn": "stores water and solutes, turgor", "chloroplast_fn": "photosynthesis: light to sugars", "cell_wall_fn": "rigid support and protection", "cytoskeleton_fn": "shape, movement and transport tracks", "endoplasmic_reticulum_fn": "folds proteins and makes lipids"}, "pt": {"title": "Explorador de Biologia Celular", "subtitle": "Escolha o tipo de célula, fixe as organelas e veja o que cada uma realmente faz.", "hero": "Corte da célula", "headline": "Organelas selecionadas", "indicators": "Indicadores", "details": "Detalhes", "try": "Teste sua própria entrada", "tryhint": "Cole JSON com cell_type (animal|plant), selected [ids de organelas] e analise localmente.", "analyze": "Analisar", "limits": "Limites honestos: Catálogo de estudo com dez organelas clássicas e tamanhos relativos ilustrativos. Células reais variam por tecido e estado, algumas estruturas são debatidas ou transitórias, e isto não substitui livro, atlas ou curso de microscopia.", "ok": "Análise atualizada.", "err": "JSON ou valores de entrada inválidos.", "m1": "Selecionadas", "m2": "No catálogo desta célula", "m3": "Organelas de energia", "m4": "Com membrana", "nucleus": "Núcleo", "mitochondrion": "Mitocôndria", "ribosome": "Ribossomo", "golgi": "Complexo de Golgi", "lysosome": "Lisossomo", "vacuole": "Vacúolo", "chloroplast": "Cloroplasto", "cell_wall": "Parede celular", "cytoskeleton": "Citoesqueleto", "endoplasmic_reticulum": "Retículo endoplasmático", "nucleus_fn": "guarda o DNA e coordena a célula", "mitochondrion_fn": "respiração: produz a maior parte do ATP", "ribosome_fn": "monta proteínas a partir do mRNA", "golgi_fn": "modifica, separa e despacha proteínas", "lysosome_fn": "digere material desgastado", "vacuole_fn": "guarda água e solutos, turgescência", "chloroplast_fn": "fotossíntese: luz em açúcares", "cell_wall_fn": "suporte rígido e proteção", "cytoskeleton_fn": "forma, movimento e trilhos de transporte", "endoplasmic_reticulum_fn": "dobra proteínas e produz lipídios"}, "es": {"title": "Explorador de Biología Celular", "subtitle": "Elige un tipo de célula, fija los orgánulos y mira qué hace realmente cada uno.", "hero": "Corte de la célula", "headline": "Orgánulos seleccionados", "indicators": "Indicadores", "details": "Detalles", "try": "Prueba tu propia entrada", "tryhint": "Pega JSON con cell_type (animal|plant), selected [ids de orgánulos] y analiza localmente.", "analyze": "Analizar", "limits": "Límites honestos: Catálogo de estudio con diez orgánulos clásicos y tamaños relativos ilustrativos. Las células reales varían por tejido y estado, algunas estructuras se debaten o son transitorias, y esto no sustituye un libro, un atlas o un curso de microscopía.", "ok": "Análisis actualizado.", "err": "JSON o valores de entrada no válidos.", "m1": "Seleccionados", "m2": "En el catálogo de esta célula", "m3": "Orgánulos de energía", "m4": "Con membrana", "nucleus": "Núcleo", "mitochondrion": "Mitocondria", "ribosome": "Ribosoma", "golgi": "Aparato de Golgi", "lysosome": "Lisosoma", "vacuole": "Vacuola", "chloroplast": "Cloroplasto", "cell_wall": "Pared celular", "cytoskeleton": "Citoesqueleto", "endoplasmic_reticulum": "Retículo endoplasmático", "nucleus_fn": "guarda el ADN y coordina la célula", "mitochondrion_fn": "respiración: produce la mayor parte del ATP", "ribosome_fn": "construye proteínas desde el ARNm", "golgi_fn": "modifica, clasifica y envía proteínas", "lysosome_fn": "digiere material desgastado", "vacuole_fn": "guarda agua y solutos, turgencia", "chloroplast_fn": "fotosíntesis: luz a azúcares", "cell_wall_fn": "soporte rígido y protección", "cytoskeleton_fn": "forma, movimiento y vías de transporte", "endoplasmic_reticulum_fn": "pliega proteínas y produce lípidos"}};
let lang=localStorage.getItem("ara1620-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function fmt(v){if(typeof v!=="number")return String(v);
 return v.toLocaleString(lang==="pt"?"pt-BR":lang,{maximumFractionDigits:2});}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]||e.dataset.i18n);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const t=I18N[lang];
 document.getElementById("headline").textContent=fmt(data.headline);
 document.getElementById("headline-unit").textContent=data.headline_unit||"";
 document.getElementById("kpis").innerHTML=data.metrics.map(m=>
  '<div class="kpi"><span>'+(t[m.id]||m.id)+'</span><b>'+fmt(m.value)+' <small>'+(m.unit||"")+'</small></b></div>').join("");
 document.getElementById("rows").innerHTML=data.rows.map(r=>
  '<div class="row"><strong>'+(t[r.id]||r.id)+'</strong><span>'+(r.value_key?(t[r.value_key]||r.value):fmt(r.value))+' '+(r.unit||"")+'</span>'+
  (r.note_id?'<span class="note">'+(t[r.note_id]||"")+'</span>':"")+'</div>').join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1620-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/analyze",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({"cell_type": "plant", "selected": ["nucleus", "mitochondrion", "chloroplast", "vacuole", "cell_wall", "ribosome"]},null,2);
apply();
</script></body></html>`
