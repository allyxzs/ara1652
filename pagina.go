package main
const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1652 — Crystallography Notebook</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 8% -10%,#818cf833,transparent),radial-gradient(800px 500px at 110% 110%,#818cf822,transparent),#07090f;color:#f4f6fb}
.wrap{max-width:1160px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:12px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.15);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#e8ecf5;font-weight:700;cursor:pointer}.pill button.on{background:#818cf8;color:#10131c}
h1{font-size:clamp(30px,5vw,54px);margin:20px 0 6px;line-height:1.05}.sub{color:#c3cad9;max-width:760px;line-height:1.55;font-size:18px}
.grid{display:grid;gap:18px;margin-top:18px}.layout-side{grid-template-columns:minmax(280px,5fr) 7fr}.layout-side2{grid-template-columns:7fr minmax(280px,5fr)}.layout-top,.layout-top2{grid-template-columns:1fr 1fr}.layout-top .heroCard,.layout-top2 .formCard{grid-column:1/-1}
@media(max-width:760px){.grid{grid-template-columns:1fr!important}}
.card{background:rgba(255,255,255,.065);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);min-width:0}
.hero{min-height:230px;display:flex;align-items:flex-end;gap:12px;flex-wrap:wrap;align-content:flex-end}.bar{flex:1;min-width:26px;border-radius:14px 14px 4px 4px;background:linear-gradient(180deg,#818cf8,#818cf855);box-shadow:0 0 24px #818cf844}
.tri{width:86px;height:78px;background:linear-gradient(180deg,#818cf8,#818cf866);clip-path:polygon(50% 0,100% 100%,0 100%);display:flex;align-items:flex-end;justify-content:center;color:#10131c;font-weight:900;font-size:26px}.tri span{padding-bottom:8px}
.cube{width:52px;height:52px;border:2px solid #818cf8;border-radius:10px;background:#818cf822;transform:rotate(8deg)}
.rung{height:30px;border-radius:999px;background:linear-gradient(90deg,#818cf8,#818cf844);color:#10131c;font-weight:800;display:flex;align-items:center;padding:0 14px;flex-basis:auto}
.gauge{width:128px;height:128px;border-radius:50%;background:conic-gradient(#818cf8 calc(var(--v)*1%),rgba(255,255,255,.12) 0);display:grid;place-items:center}.gauge b{background:#0b0e16;width:88px;height:88px;border-radius:50%;display:grid;place-items:center;font-size:24px}
.heroSvg{width:100%;height:220px}.heroSvg path{stroke:#818cf8}.heroSvg line{stroke:rgba(255,255,255,.35)}
.ped{width:100%;display:grid;gap:26px}.ped div{display:flex;gap:34px;justify-content:center}.ped i{width:44px;height:44px;border:3px solid #818cf8;background:#818cf833}.ped .ci{border-radius:50%}.ped .sq{border-radius:8px}
.plate{width:220px;height:220px;border-radius:50%;margin:auto;background:conic-gradient(#818cf8 0 42%,#38bdf8 42% 72%,#f472b6 72% 100%);display:grid;place-items:center;border:12px solid rgba(255,255,255,.18)}.plate span{background:#0b0e16;width:92px;height:92px;border-radius:50%;display:grid;place-items:center;font-size:40px}
label{display:block;margin:12px 0;color:#c3cad9;font-weight:650}input{width:100%;margin-top:6px;padding:12px 14px;border-radius:14px;border:1px solid rgba(255,255,255,.2);background:#0b0e16;color:#fff;font-size:16px}
.btn{border:0;border-radius:999px;padding:13px 24px;font-weight:900;background:#818cf8;color:#10131c;cursor:pointer;margin-top:10px}
.metrics{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px}.metric{background:rgba(255,255,255,.06);border:1px solid #818cf855;border-radius:20px;padding:16px;overflow-wrap:anywhere}.metric b{display:block;font-size:30px;color:#818cf8}.metric span{color:#c3cad9;font-size:13px}
pre{white-space:pre-wrap;overflow-wrap:anywhere;background:#0b0e16;border-radius:16px;padding:14px;color:#dbe4f5;max-height:340px;overflow:auto}
.note{color:#aeb8cb;line-height:1.55;font-size:14px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1652 · 127.0.0.1:16520</strong></div>
<nav class="pill"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<main class="grid layout-side2">
<section class="card heroCard"><h2 data-i18n="hero"></h2><div class="hero" id="hero"></div><p class="note" data-i18n="local"></p></section>
<section class="card formCard"><h2 data-i18n="run"></h2><label><span data-i18n="f_a_pm"></span><input id="in_a_pm" type="number" step="any" value="543"></label><label><span data-i18n="f_b_pm"></span><input id="in_b_pm" type="number" step="any" value="543"></label><label><span data-i18n="f_c_pm"></span><input id="in_c_pm" type="number" step="any" value="543"></label><label><span data-i18n="f_alpha_deg"></span><input id="in_alpha_deg" type="number" step="any" value="90"></label><label><span data-i18n="f_beta_deg"></span><input id="in_beta_deg" type="number" step="any" value="90"></label><label><span data-i18n="f_gamma_deg"></span><input id="in_gamma_deg" type="number" step="any" value="90"></label><label><span data-i18n="f_h"></span><input id="in_h" type="number" step="any" value="1"></label><label><span data-i18n="f_k"></span><input id="in_k" type="number" step="any" value="1"></label><label><span data-i18n="f_l"></span><input id="in_l" type="number" step="any" value="1"></label><label><span data-i18n="f_wavelength_pm"></span><input id="in_wavelength_pm" type="number" step="any" value="154"></label><button class="btn" id="run" data-i18n="run"></button><p class="note" id="msg"></p></section>
<section class="card"><h2 data-i18n="result"></h2><div class="metrics" id="metrics"></div><pre id="out"></pre></section>
</main><p class="note" data-i18n="limits"></p></div>
<script>
const I18N={"en": {"title": "Crystallography Notebook", "subtitle": "From lattice parameters to Bragg angles, offline.", "hero": "lattice cube stack", "run": "Run analysis", "result": "Result", "local": "Local & private — runs only on 127.0.0.1, no external network.", "limits": "d-spacing uses the cubic formula; other systems are classified but need their own metric tensor for exact spacings. Teaching tool, not a diffractometer.", "ok": "Updated locally.", "err": "Check the values and try again.", "demo": "Demo data", "f_a_pm": "a (pm)", "f_b_pm": "b (pm)", "f_c_pm": "c (pm)", "f_alpha_deg": "α (°)", "f_beta_deg": "β (°)", "f_gamma_deg": "γ (°)", "f_h": "h", "f_k": "k", "f_l": "l", "f_wavelength_pm": "Wavelength λ (pm)"}, "pt": {"title": "Caderno de Cristalografia", "subtitle": "Dos parâmetros de rede aos ângulos de Bragg, offline.", "hero": "lattice cube stack", "run": "Executar análise", "result": "Resultado", "local": "Local e privado — roda só em 127.0.0.1, sem rede externa.", "limits": "O espaçamento d usa a fórmula cúbica; outros sistemas são classificados, mas exigem seu tensor métrico para espaçamentos exatos. Ferramenta de ensino, não um difratômetro.", "ok": "Atualizado localmente.", "err": "Confira os valores e tente de novo.", "demo": "Dados da demo", "f_a_pm": "a (pm)", "f_b_pm": "b (pm)", "f_c_pm": "c (pm)", "f_alpha_deg": "α (°)", "f_beta_deg": "β (°)", "f_gamma_deg": "γ (°)", "f_h": "h", "f_k": "k", "f_l": "l", "f_wavelength_pm": "Comprimento de onda λ (pm)"}, "es": {"title": "Cuaderno de Cristalografía", "subtitle": "De los parámetros de red a los ángulos de Bragg, sin conexión.", "hero": "lattice cube stack", "run": "Ejecutar análisis", "result": "Resultado", "local": "Local y privado — funciona solo en 127.0.0.1, sin red externa.", "limits": "El espaciado d usa la fórmula cúbica; otros sistemas se clasifican pero necesitan su tensor métrico para espaciados exactos. Herramienta de enseñanza, no un difractómetro.", "ok": "Actualizado localmente.", "err": "Revisa los valores e inténtalo de nuevo.", "demo": "Datos de demostración", "f_a_pm": "a (pm)", "f_b_pm": "b (pm)", "f_c_pm": "c (pm)", "f_alpha_deg": "α (°)", "f_beta_deg": "β (°)", "f_gamma_deg": "γ (°)", "f_h": "h", "f_k": "k", "f_l": "l", "f_wavelength_pm": "Longitud de onda λ (pm)"}};
let lang=localStorage.getItem("ara1652-lang")||"en"; if(!I18N[lang])lang="en";
const KEYS=["a_pm","b_pm","c_pm","alpha_deg","beta_deg","gamma_deg","h","k","l","wavelength_pm"]; let data=null;
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));}
function render(){if(!data)return; const flat=[];
 (function walk(o,p){for(const k in o){const v=o[k]; if(typeof v==="number")flat.push([p+k,v]); else if(v&&typeof v==="object"&&!Array.isArray(v))walk(v,p+k+".");}})(data,"");
 document.getElementById("metrics").innerHTML=flat.slice(0,8).map(x=>'<div class="metric"><b>'+(Math.round(x[1]*1000)/1000)+'</b><span>'+x[0]+'</span></div>').join("");
 document.getElementById("out").textContent=JSON.stringify(data,null,2);}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1652-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const body={};KEYS.forEach(k=>body[k]=parseFloat(document.getElementById("in_"+k).value));
 const r=await fetch("/api/analyze",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
(function(){const h=document.getElementById("hero"); h.innerHTML=Array.from({length:27},(_,i)=>'<div class=cube style="opacity:'+(0.35+ (i%9)/14)+'"></div>').join('')})();
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;render();});
apply();
</script></body></html>
`
