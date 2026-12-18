package main

// Trilingual page for ARA 1648 (EN default, PT, ES).
const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1648 — Arduino Experiment Planner</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 8% -10%,#22d3ee33,transparent),radial-gradient(820px 520px at 112% 112%,#818cf82b,transparent),#050a10;color:#f2f7f4}
.wrap{max-width:1180px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#e7f2ec;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#22d3ee,#818cf8);color:#06110a}
h1{font-size:clamp(30px,5vw,54px);margin:18px 0 4px;letter-spacing:-.02em}.sub{color:#b9cdc2;max-width:760px;line-height:1.55}
.grid{display:grid;grid-template-columns:1.28fr 0.92fr;gap:18px;margin-top:22px}@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:30px;padding:22px;backdrop-filter:blur(14px);min-width:0}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(128px,1fr));gap:12px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:15px;overflow-wrap:anywhere}
.kpi b{font-size:27px;display:block;color:#22d3ee}.kpi span{color:#b9cdc2;font-size:11px;text-transform:uppercase;letter-spacing:.08em}
.row{display:flex;flex-wrap:wrap;gap:8px;justify-content:space-between;padding:12px 15px;border-radius:15px;background:rgba(255,255,255,.06);margin-top:9px;cursor:pointer;border:1px solid transparent}
.row.sel{border-color:#22d3ee;background:rgba(255,255,255,.1)}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#04090e;color:#eafff2;padding:14px;font-family:ui-monospace,monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#22d3ee,#818cf8);color:#06110a;cursor:pointer;margin-top:12px}
.note{color:#a9bfb2;font-size:14px;line-height:1.55;margin-top:16px}
input[type=range]{width:100%;accent-color:#22d3ee}label.ctl{display:block;margin:14px 0 4px;color:#cfe3d7;font-weight:700}
svg text{fill:#eafff2;font:600 13px system-ui}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1648</strong><span style="padding:8px 4px;color:#b9cdc2">127.0.0.1:16480</span></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card"><h2 data-i18n="hero"></h2><svg id="board" viewBox="0 0 640 420" style="width:100%;height:auto" role="img"><rect x="30" y="30" width="580" height="360" rx="26" fill="#e8f6fb"/><line x1="55" y1="62" x2="585" y2="62" stroke="#ef4444" stroke-width="6"/><line x1="55" y1="88" x2="585" y2="88" stroke="#2563eb" stroke-width="6"/><g id="holes"></g><g id="pins"></g></svg><p class="note" data-i18n="heroHint"></p></section>
<section class="card"><h2 data-i18n="indicators"></h2><div class="kpis">
<div class="kpi"><span data-i18n="k1"></span><b id="k1">–</b></div>
<div class="kpi"><span data-i18n="k2"></span><b id="k2">–</b></div>
<div class="kpi"><span data-i18n="k3"></span><b id="k3">–</b></div>
<div class="kpi"><span data-i18n="k4"></span><b id="k4">–</b></div></div>
<h2 data-i18n="cards"></h2><div id="cards"></div></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="tryTitle"></h2><p class="note" data-i18n="tryHint"></p>

<textarea id="input" aria-label="JSON"></textarea><br><button class="btn" id="run" data-i18n="analyze"></button><p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p></div>
<script>
const I18N={"en": {"title": "Arduino Experiment Planner", "subtitle": "Breadboard pin map, current budget and battery estimate for sensor experiments — planned safely on paper, offline.", "hero": "Breadboard pin map", "heroHint": "Click a sensor card to light its pin on the breadboard.", "indicators": "Plan indicators", "k1": "Sensors", "k2": "Total mA", "k3": "Battery h", "k4": "Warnings", "cards": "Sensors & wiring", "tryTitle": "Plan your experiment", "tryHint": "Paste JSON like the example ({\"board\":\"Uno\",\"sensors\":[...]}) and plan locally.", "analyze": "Plan experiment", "limits": "Honest limits: a paper plan, not a datasheet — real current, pin capabilities and electrical safety vary by board and sensor. Check official documentation; never wire powered circuits beyond your training.", "ok": "Plan updated.", "err": "Invalid JSON or experiment.", "every": "every", "samples": "samples", "warn": "warning"}, "pt": {"title": "Planejador de Experimentos Arduino", "subtitle": "Mapa de pinos da protoboard, orçamento de corrente e estimativa de bateria — planejado com segurança no papel, offline.", "hero": "Mapa de pinos da protoboard", "heroHint": "Clique num cartão de sensor para acender o pino na protoboard.", "indicators": "Indicadores do plano", "k1": "Sensores", "k2": "Total mA", "k3": "Bateria h", "k4": "Avisos", "cards": "Sensores e fiação", "tryTitle": "Planeje seu experimento", "tryHint": "Cole JSON como o exemplo ({\"board\":\"Uno\",\"sensors\":[...]}) e planeje localmente.", "analyze": "Planejar experimento", "limits": "Limites honestos: plano no papel, não datasheet — corrente real, pinos e segurança elétrica variam por placa e sensor. Confira a documentação oficial; nunca monte circuitos energizados além do seu treinamento.", "ok": "Plano atualizado.", "err": "JSON ou experimento inválidos.", "every": "a cada", "samples": "amostras", "warn": "aviso"}, "es": {"title": "Planificador de Experimentos Arduino", "subtitle": "Mapa de pines de la protoboard, presupuesto de corriente y estimación de batería — planificado con seguridad en papel, sin conexión.", "hero": "Mapa de pines de la protoboard", "heroHint": "Haz clic en una ficha de sensor para encender su pin en la protoboard.", "indicators": "Indicadores del plan", "k1": "Sensores", "k2": "Total mA", "k3": "Batería h", "k4": "Avisos", "cards": "Sensores y cableado", "tryTitle": "Planifica tu experimento", "tryHint": "Pega JSON como el ejemplo ({\"board\":\"Uno\",\"sensors\":[...]}) y planifica localmente.", "analyze": "Planificar experimento", "limits": "Límites honestos: plan en papel, no hoja de datos — corriente real, pines y seguridad eléctrica varían según placa y sensor. Consulta la documentación oficial; nunca montes circuitos energizados más allá de tu formación.", "ok": "Plan actualizado.", "err": "JSON o experimento no válidos.", "every": "cada", "samples": "muestras", "warn": "aviso"}};
let lang=localStorage.getItem("ara1648-lang")||"en"; if(!I18N[lang])lang="en";
let data=null,sel=0;
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1648-lang",lang);apply();});

const PINXY={D2:[110,150],D3:[150,150],D4:[190,150],D5:[230,150],D6:[270,150],D7:[310,150],D8:[350,150],D9:[390,150],D10:[430,150],D11:[470,150],D12:[510,150],D13:[550,150],A0:[110,300],A1:[170,300],A2:[230,300],A3:[290,300],A4:[350,300],A5:[410,300],SDA:[490,300],SCL:[550,300]};
(function(){let s="";for(let r=0;r<6;r++)for(let c=0;c<18;c++)s+='<circle cx="'+(70+c*30)+'" cy="'+(125+r*42)+'" r="6" fill="#cbd5e1"/>';
 document.getElementById("holes").innerHTML=s;})();
function render(){const d=data,t=I18N[lang];
 document.getElementById("k1").textContent=d.sensors.length;
 document.getElementById("k2").textContent=d.total_current_ma.toFixed(1);
 document.getElementById("k3").textContent=d.battery_hours?d.battery_hours.toFixed(1):"–";
 document.getElementById("k4").textContent=d.warnings.length;
 document.getElementById("pins").innerHTML=d.sensors.map((s,i)=>{const xy=PINXY[s.pin]||[320,210];
  return '<g><path d="M'+xy[0]+' '+xy[1]+' L'+xy[0]+' 62" stroke="'+(i===sel?"#0891b2":"#22d3ee88")+'" stroke-width="'+(i===sel?7:3)+'"/><circle cx="'+xy[0]+'" cy="'+xy[1]+'" r="'+(i===sel?17:12)+'" fill="#22d3ee" stroke="#fff" stroke-width="3"/><text x="'+(xy[0]-14)+'" y="'+(xy[1]+38)+'" fill="#0f172a" font-weight="800">'+s.pin+'</text></g>';}).join("");
 document.getElementById("cards").innerHTML=d.sensors.map((s,i)=>'<div class="row'+(i===sel?" sel":"")+'" data-i="'+i+'"><strong>'+s.name+' · '+s.pin+'</strong><span>'+s.kind+' · '+s.current_ma+' mA · '+t.every+' '+s.sample_ms+' ms · '+s.samples+' '+t.samples+'</span></div>').join("")
  + d.warnings.map(w=>'<div class="row"><strong>'+t.warn+'</strong><span>'+w+'</span></div>').join("");
 document.querySelectorAll("[data-i]").forEach(e=>e.onclick=()=>{sel=+e.dataset.i;render();});}
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/plan",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); sel=0; render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
document.getElementById("input").value=JSON.stringify({board:"Uno",duration_min:60,battery_mah:2000,sensors:[{name:"DHT22",pin:"D2",kind:"digital",current_ma:2.5,sample_ms:2000},{name:"soil probe",pin:"A0",kind:"analog",current_ma:15,sample_ms:5000}]},null,2);

fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
apply();
</script></body></html>
`
