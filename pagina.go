package main

// pageHTML is the trilingual (EN default / PT / ES) violet body-map diary UI.
// Dark premium glass dashboard; heat points on the silhouette encode the mean
// discomfort per region. No external assets, no CDN, no telemetry.
const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1132 — Posture Diary</title>
<style>
*{box-sizing:border-box}
body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;color:#f3e8ff;
background:radial-gradient(900px 540px at 8% -12%,#4c1d95,transparent),radial-gradient(820px 520px at 112% 108%,#701a75,transparent),radial-gradient(600px 400px at 85% -10%,#312e81,transparent),#12081f}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(196,181,253,.35);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#ddd6fe;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#a78bfa,#e879f9);color:#2e1065}
.brand{padding:8px 12px;font-weight:800;letter-spacing:.06em}
h1{font-size:clamp(32px,5.4vw,56px);margin:20px 0 4px;line-height:1.05}
h1 .grad{background:linear-gradient(90deg,#c4b5fd,#e879f9,#fb7185);-webkit-background-clip:text;background-clip:text;color:transparent}
.sub{color:#c4b5fd;max-width:760px;line-height:1.55;margin:6px 0 0}
.limits{margin-top:18px;padding:16px 20px;border-radius:20px;line-height:1.55;font-size:15px;
background:linear-gradient(90deg,rgba(244,63,94,.16),rgba(232,121,249,.10));border:1px solid rgba(251,113,133,.55)}
.limits strong{color:#fda4af}
.grid{display:grid;grid-template-columns:minmax(290px,400px) 1fr;gap:18px;margin-top:18px;align-items:start}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(196,181,253,.28);border-radius:28px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.4)}
.card h2{margin:0 0 6px;font-size:20px}
.hint{color:#b7a6e8;font-size:13.5px;line-height:1.5;margin:0 0 10px}
.bodymap{display:block;margin:auto;max-width:300px;width:100%;height:auto}
.pt{cursor:pointer}
.pt .glow{opacity:.38;transition:r .5s,fill .5s}
.pt .core{stroke:#fff;stroke-width:1.6;transition:r .5s,fill .5s}
.pt:hover .core{stroke-width:3}
.legend{display:flex;align-items:center;gap:10px;margin-top:8px;font-size:12.5px;color:#c4b5fd;flex-wrap:wrap}
.legend .bar{flex:1;min-width:110px;height:10px;border-radius:999px;background:linear-gradient(90deg,#7c5cd6,#a78bfa,#e879f9,#fb7185,#f43f5e)}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(148px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(196,181,253,.25);border-radius:22px;padding:16px}
.kpi b{font-size:34px;display:block;line-height:1.1;background:linear-gradient(90deg,#ddd6fe,#f0abfc);-webkit-background-clip:text;background-clip:text;color:transparent}
.kpi span{color:#b7a6e8;font-size:12px;text-transform:uppercase;letter-spacing:.09em}
.signal{margin-top:16px;padding:16px 20px;border-radius:20px;line-height:1.55;border:1px solid rgba(167,139,250,.5);background:rgba(124,92,214,.16)}
.signal.seek_professional{border-color:rgba(244,63,94,.7);background:rgba(244,63,94,.15)}
.signal.monitor{border-color:rgba(251,191,36,.6);background:rgba(251,191,36,.10)}
form .fields{display:grid;grid-template-columns:repeat(auto-fit,minmax(158px,1fr));gap:14px;margin-top:12px}
label{font-size:12.5px;color:#c4b5fd;text-transform:uppercase;letter-spacing:.07em;display:block}
input,select{width:100%;margin-top:7px;padding:12px 14px;border-radius:14px;border:1px solid rgba(196,181,253,.4);background:#1d0f38;color:#f3e8ff;font-size:15px}
input[type=range]{padding:0;accent-color:#e879f9;height:44px}
.sliderow{display:flex;align-items:center;gap:12px}
.sliderow output{font-size:30px;font-weight:800;min-width:52px;text-align:center;color:#f0abfc}
.btnrow{display:flex;flex-wrap:wrap;gap:12px;margin-top:16px}
.btn{border:0;border-radius:999px;padding:13px 26px;font-weight:800;font-size:15px;background:linear-gradient(90deg,#a78bfa,#e879f9);color:#2e1065;cursor:pointer}
.btn.ghost{background:transparent;border:1px solid rgba(196,181,253,.5);color:#ddd6fe}
.msg{color:#b7a6e8;min-height:20px;margin:12px 0 0}
.regions{display:grid;grid-template-columns:repeat(auto-fit,minmax(218px,1fr));gap:14px;margin-top:14px}
.region{background:rgba(255,255,255,.06);border:1px solid rgba(196,181,253,.25);border-radius:22px;padding:18px;cursor:pointer}
.region.sel{border-color:#e879f9;box-shadow:0 0 0 2px rgba(232,121,249,.45)}
.region h3{margin:0;font-size:16px;display:flex;justify-content:space-between;align-items:center;gap:8px;flex-wrap:wrap}
.region .big{font-size:44px;font-weight:800;line-height:1.1}
.region .meta{color:#c4b5fd;font-size:13.5px;line-height:1.65}
.badge{font-size:11px;font-weight:800;letter-spacing:.06em;padding:4px 10px;border-radius:999px;background:rgba(244,63,94,.25);color:#fda4af;border:1px solid rgba(244,63,94,.6)}
.trend-improving{color:#a3e635}.trend-worsening{color:#fb7185}.trend-stable{color:#c4b5fd}
.note{color:#a78fd6;font-size:13.5px;line-height:1.6;margin-top:18px}
</style></head><body><div class="wrap">
<header><div class="pill"><span class="brand">ARA 1132 · 11xx</span></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1><span class="grad" data-i18n="title"></span></h1>
<p class="sub" data-i18n="subtitle"></p>
<div class="limits"><strong>⚠</strong> <span data-i18n="limits"></span></div>

<div class="grid">
<section class="card">
<h2 data-i18n="bodymap"></h2>
<p class="hint" data-i18n="clickhint"></p>
<svg class="bodymap" viewBox="0 0 300 560" role="img" aria-label="Body map">
<defs><linearGradient id="body" x1="0" y1="0" x2="0" y2="1">
<stop offset="0" stop-color="#8b5cf6"/><stop offset=".55" stop-color="#6d28d9"/><stop offset="1" stop-color="#4c1d95"/>
</linearGradient></defs>
<g fill="url(#body)" opacity=".92">
<circle cx="150" cy="54" r="36"/>
<rect x="135" y="82" width="30" height="30" rx="10"/>
<path d="M96 116 Q150 98 204 116 L197 298 Q150 318 103 298 Z"/>
<path d="M104 294 L196 294 L193 350 Q150 364 107 350 Z"/>
</g>
<g fill="none" stroke="url(#body)" stroke-linecap="round">
<path d="M102 128 Q66 214 60 316" stroke-width="30"/>
<path d="M198 128 Q234 214 240 316" stroke-width="30"/>
<path d="M126 348 Q120 448 122 524" stroke-width="36"/>
<path d="M174 348 Q180 448 178 524" stroke-width="36"/>
</g>
<g fill="#5b21b6"><ellipse cx="118" cy="538" rx="24" ry="10"/><ellipse cx="182" cy="538" rx="24" ry="10"/></g>
<g class="pt" data-region="neck"><circle class="glow" cx="150" cy="96" r="16"/><circle class="core" cx="150" cy="96" r="7"/></g>
<g class="pt" data-region="shoulders"><circle class="glow" cx="104" cy="130" r="16"/><circle class="core" cx="104" cy="130" r="7"/></g>
<g class="pt" data-region="shoulders"><circle class="glow" cx="196" cy="130" r="16"/><circle class="core" cx="196" cy="130" r="7"/></g>
<g class="pt" data-region="upper_back"><circle class="glow" cx="150" cy="172" r="16"/><circle class="core" cx="150" cy="172" r="7"/></g>
<g class="pt" data-region="lower_back"><circle class="glow" cx="150" cy="254" r="16"/><circle class="core" cx="150" cy="254" r="7"/></g>
<g class="pt" data-region="hips"><circle class="glow" cx="116" cy="304" r="16"/><circle class="core" cx="116" cy="304" r="7"/></g>
<g class="pt" data-region="hips"><circle class="glow" cx="184" cy="304" r="16"/><circle class="core" cx="184" cy="304" r="7"/></g>
<g class="pt" data-region="wrists"><circle class="glow" cx="60" cy="322" r="16"/><circle class="core" cx="60" cy="322" r="7"/></g>
<g class="pt" data-region="wrists"><circle class="glow" cx="240" cy="322" r="16"/><circle class="core" cx="240" cy="322" r="7"/></g>
<g class="pt" data-region="knees"><circle class="glow" cx="122" cy="434" r="16"/><circle class="core" cx="122" cy="434" r="7"/></g>
<g class="pt" data-region="knees"><circle class="glow" cx="178" cy="434" r="16"/><circle class="core" cx="178" cy="434" r="7"/></g>
</svg>
<div class="legend"><span data-i18n="legendlo"></span><div class="bar"></div><span data-i18n="legendhi"></span></div>
</section>

<div>
<section class="card">
<div class="kpis">
<div class="kpi"><span data-i18n="days"></span><b id="k-days">–</b></div>
<div class="kpi"><span data-i18n="streak"></span><b id="k-streak">–</b></div>
<div class="kpi"><span data-i18n="most"></span><b id="k-most" style="font-size:25px">–</b></div>
<div class="kpi"><span data-i18n="overallmean"></span><b id="k-mean">–</b></div>
</div>
<div class="signal" id="signal"></div>
<p class="hint" style="margin-top:12px"><span data-i18n="entries"></span>: <strong id="k-count">–</strong> · <span data-i18n="period"></span>: <strong id="k-period">–</strong></p>
</section>

<section class="card" style="margin-top:18px">
<h2 data-i18n="addtitle"></h2>
<form id="form"><div class="fields">
<div><label data-i18n="fdate"></label><input type="date" id="f-date" value="2026-12-17"></div>
<div><label data-i18n="fregion"></label><select id="f-region"></select></div>
<div><label data-i18n="fdiscomfort"></label><div class="sliderow"><input type="range" id="f-disc" min="0" max="10" step="0.5" value="5"><output id="f-disc-out">5</output></div></div>
<div><label data-i18n="fduration"></label><input type="number" id="f-dur" min="0" max="1440" value="60"></div>
<div><label data-i18n="factivity"></label><input type="text" id="f-act"></div>
</div>
<div class="btnrow"><button type="submit" class="btn" data-i18n="addbtn"></button>
<button type="button" class="btn ghost" id="reset" data-i18n="resetbtn"></button></div>
</form>
<p class="msg" id="msg"></p>
</section>
</div>
</div>

<section class="card" style="margin-top:18px">
<h2 data-i18n="regionstitle"></h2>
<div class="regions" id="regions"></div>
</section>
<p class="note" data-i18n="privacy"></p>
</div>
<script>
const REGIONS=["neck","shoulders","upper_back","lower_back","hips","knees","wrists"];
const I18N={
en:{title:"Posture Diary",subtitle:"A violet body map of your posture evolution and symptoms: record discomfort per region and watch means, trends and persistence — local and private.",limits:"Honest limits: this is a personal record, not a diagnosis and not medical advice. Persistent or intense pain, tingling or weakness: see a health professional.",bodymap:"Body map",clickhint:"Heat points show the mean discomfort per region. Tap a point to select that region in the form.",legendlo:"0 · none",legendhi:"10 · intense",days:"Days recorded",streak:"Longest streak",most:"Most affected",overallmean:"Overall mean",entries:"Entries",period:"Period",signal_seek_professional:"⚠ Persistence signal: high discomfort (≥7) on 3+ days in a region. Consider seeing a health professional — this diary cannot diagnose anything.",signal_monitor:"High discomfort was recorded. Keep an eye on it, note what helps, and seek care if it persists or worsens.",signal_keep_recording:"No persistence pattern so far. Keep recording — small daily notes reveal the trend.",addtitle:"New entry",fdate:"Date",fregion:"Body region",fdiscomfort:"Discomfort 0–10",fduration:"Duration (min)",factivity:"Activity",factivityph:"e.g. desk work",addbtn:"Add entry",resetbtn:"Reset to demo",regionstitle:"Regions",rmean:"mean",rmax:"max",rtrend:"trend",rentries:"entries",rhighdays:"high days",persistent:"PERSISTENT",improving:"improving ↓",stable:"stable →",worsening:"worsening ↑",minutes:"min total",ok:"Entry added — diary updated.",err:"Check the fields: date, region, discomfort 0–10 and activity are required.",privacy:"Privacy: runs only on 127.0.0.1, offline, no telemetry, no CDN, no cloud. Your entries stay in this browser (localStorage) and on your machine.",neck:"Neck",shoulders:"Shoulders",upper_back:"Upper back",lower_back:"Lower back",hips:"Hips",knees:"Knees",wrists:"Wrists"},
pt:{title:"Diário de Postura",subtitle:"Um mapa corporal violeta da sua evolução e sintomas de postura: registre o desconforto por região e acompanhe médias, tendências e persistência — local e privado.",limits:"Limites honestos: isto é um registro pessoal, não é diagnóstico nem aconselhamento médico. Dor persistente ou intensa, formigamento ou fraqueza: procure um profissional de saúde.",bodymap:"Mapa corporal",clickhint:"Os pontos de calor mostram o desconforto médio por região. Toque num ponto para selecionar a região no formulário.",legendlo:"0 · nenhum",legendhi:"10 · intenso",days:"Dias registrados",streak:"Maior sequência",most:"Mais afetada",overallmean:"Média geral",entries:"Registros",period:"Período",signal_seek_professional:"⚠ Sinal de persistência: desconforto alto (≥7) em 3+ dias numa região. Considere procurar um profissional de saúde — este diário não diagnostica nada.",signal_monitor:"Desconforto alto foi registrado. Observe, anote o que ajuda e procure atendimento se persistir ou piorar.",signal_keep_recording:"Sem padrão de persistência até aqui. Continue registrando — notas diárias pequenas revelam a tendência.",addtitle:"Novo registro",fdate:"Data",fregion:"Região do corpo",fdiscomfort:"Desconforto 0–10",fduration:"Duração (min)",factivity:"Atividade",factivityph:"ex.: trabalho no computador",addbtn:"Adicionar registro",resetbtn:"Voltar à demo",regionstitle:"Regiões",rmean:"média",rmax:"máx",rtrend:"tendência",rentries:"registros",rhighdays:"dias altos",persistent:"PERSISTENTE",improving:"melhorando ↓",stable:"estável →",worsening:"piorando ↑",minutes:"min no total",ok:"Registro adicionado — diário atualizado.",err:"Confira os campos: data, região, desconforto 0–10 e atividade são obrigatórios.",privacy:"Privacidade: roda só em 127.0.0.1, offline, sem telemetria, sem CDN, sem nuvem. Seus registros ficam neste navegador (localStorage) e na sua máquina.",neck:"Pescoço",shoulders:"Ombros",upper_back:"Costas superiores",lower_back:"Lombar",hips:"Quadril",knees:"Joelhos",wrists:"Punhos"},
es:{title:"Diario de Postura",subtitle:"Un mapa corporal violeta de tu evolución y síntomas de postura: registra la molestia por región y sigue medias, tendencias y persistencia — local y privado.",limits:"Límites honestos: esto es un registro personal, no es un diagnóstico ni consejo médico. Dolor persistente o intenso, hormigueo o debilidad: consulta a un profesional de salud.",bodymap:"Mapa corporal",clickhint:"Los puntos de calor muestran la molestia media por región. Toca un punto para seleccionar esa región en el formulario.",legendlo:"0 · ninguna",legendhi:"10 · intensa",days:"Días registrados",streak:"Racha más larga",most:"Más afectada",overallmean:"Media general",entries:"Registros",period:"Período",signal_seek_professional:"⚠ Señal de persistencia: molestia alta (≥7) en 3+ días en una región. Considera consultar a un profesional de salud — este diario no diagnostica nada.",signal_monitor:"Se registró molestia alta. Obsérvala, anota qué ayuda y busca atención si persiste o empeora.",signal_keep_recording:"Sin patrón de persistencia por ahora. Sigue registrando — notas diarias pequeñas revelan la tendencia.",addtitle:"Nuevo registro",fdate:"Fecha",fregion:"Región del cuerpo",fdiscomfort:"Molestia 0–10",fduration:"Duración (min)",factivity:"Actividad",factivityph:"ej.: trabajo en computadora",addbtn:"Añadir registro",resetbtn:"Volver a la demo",regionstitle:"Regiones",rmean:"media",rmax:"máx",rtrend:"tendencia",rentries:"registros",rhighdays:"días altos",persistent:"PERSISTENTE",improving:"mejorando ↓",stable:"estable →",worsening:"empeorando ↑",minutes:"min en total",ok:"Registro añadido — diario actualizado.",err:"Revisa los campos: fecha, región, molestia 0–10 y actividad son obligatorios.",privacy:"Privacidad: funciona solo en 127.0.0.1, sin conexión, sin telemetría, sin CDN, sin nube. Tus registros quedan en este navegador (localStorage) y en tu máquina.",neck:"Cuello",shoulders:"Hombros",upper_back:"Espalda alta",lower_back:"Espalda baja",hips:"Caderas",knees:"Rodillas",wrists:"Muñecas"}};
let lang=localStorage.getItem("ara1132-lang")||"en"; if(!I18N[lang])lang="en";
let data=null, records=[], selected="lower_back";
function heat(v){const stops=[[0,[124,92,214]],[3.5,[167,139,250]],[5,[232,121,249]],[7,[251,113,133]],[10,[244,63,94]]];
 for(let i=1;i<stops.length;i++){if(v<=stops[i][0]){const a=stops[i-1],b=stops[i],f=(v-a[0])/(b[0]-a[0]);
  const c=a[1].map((x,j)=>Math.round(x+(b[1][j]-x)*f)); return "rgb("+c.join(",")+")";}}
 return "rgb(244,63,94)";}
function apply(){const t=I18N[lang];
 document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.title="ARA 1132 — "+t.title;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=t[e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 const sel=document.getElementById("f-region"); const cur=sel.value||selected;
 sel.innerHTML=REGIONS.map(r=>'<option value="'+r+'">'+t[r]+"</option>").join("");
 sel.value=REGIONS.indexOf(cur)>=0?cur:selected;
 document.getElementById("f-act").placeholder=t.factivityph;
 if(data)render();}
function render(){const t=I18N[lang],d=data;
 document.getElementById("k-days").textContent=d.days;
 document.getElementById("k-streak").textContent=d.streak;
 document.getElementById("k-most").textContent=t[d.most_affected];
 document.getElementById("k-mean").textContent=d.overall_mean.toFixed(2);
 document.getElementById("k-count").textContent=d.count;
 document.getElementById("k-period").textContent=d.period_start+" → "+d.period_end;
 const sig=document.getElementById("signal");
 sig.className="signal "+d.signal; sig.textContent=t["signal_"+d.signal];
 const byRegion={}; d.regions.forEach(r=>byRegion[r.region]=r);
 document.querySelectorAll(".pt").forEach(g=>{const r=byRegion[g.dataset.region];
  const glow=g.querySelector(".glow"),core=g.querySelector(".core");
  if(r){const c=heat(r.mean);glow.setAttribute("fill",c);core.setAttribute("fill",c);
   glow.setAttribute("r",14+r.mean*2.6);core.setAttribute("r",6+r.mean*0.9);}
  else{glow.setAttribute("fill","#7c5cd6");core.setAttribute("fill","#7c5cd6");
   glow.setAttribute("r",12);core.setAttribute("r",5);}});
 document.getElementById("regions").innerHTML=d.regions.map(r=>
  '<article class="region'+(r.region===selected?" sel":"")+'" data-region="'+r.region+'">'+
  "<h3>"+t[r.region]+(r.persistent?' <span class="badge">⚠ '+t.persistent+"</span>":"")+"</h3>"+
  '<div class="big" style="color:'+heat(r.mean)+'">'+r.mean.toFixed(2)+"</div>"+
  '<div class="meta">'+t.rmean+" · "+t.rmax+" "+r.max.toFixed(1)+"<br>"+
  t.rtrend+' <span class="trend-'+r.direction+'">'+(r.trend>=0?"+":"")+r.trend.toFixed(2)+" · "+t[r.direction]+"</span><br>"+
  r.count+" "+t.rentries+" · "+r.high_days+" "+t.rhighdays+"<br>"+r.total_duration_min+" "+t.minutes+"</div></article>").join("");
 document.querySelectorAll(".region").forEach(c=>c.onclick=()=>selectRegion(c.dataset.region));}
function selectRegion(r){selected=r;document.getElementById("f-region").value=r;if(data)render();}
document.querySelectorAll(".pt").forEach(g=>g.onclick=()=>selectRegion(g.dataset.region));
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1132-lang",lang);apply();});
const disc=document.getElementById("f-disc");
disc.oninput=()=>document.getElementById("f-disc-out").textContent=disc.value;
async function analyze(){const r=await fetch("/api/analyze",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({records:records})});
 if(!r.ok)throw 0; data=await r.json(); records=data.records; render();}
document.getElementById("form").onsubmit=async e=>{e.preventDefault();const t=I18N[lang];
 const rec={date:document.getElementById("f-date").value,region:document.getElementById("f-region").value,
  discomfort:parseFloat(disc.value),duration_min:parseInt(document.getElementById("f-dur").value||"0",10),
  activity:document.getElementById("f-act").value.trim()};
 if(!rec.date||!rec.activity){document.getElementById("msg").textContent=t.err;return;}
 const backup=records; records=records.concat([rec]);
 try{await analyze();localStorage.setItem("ara1132-records",JSON.stringify(records));
  document.getElementById("msg").textContent=t.ok;}
 catch(x){records=backup;document.getElementById("msg").textContent=t.err;}};
document.getElementById("reset").onclick=async()=>{localStorage.removeItem("ara1132-records");
 const r=await fetch("/api/demo");data=await r.json();records=data.records;
 document.getElementById("msg").textContent="";render();};
(async()=>{apply();
 try{const saved=localStorage.getItem("ara1132-records");
  if(saved){records=JSON.parse(saved);await analyze();}
  else{const r=await fetch("/api/demo");data=await r.json();records=data.records;render();}}
 catch(x){}})();
</script></body></html>`
