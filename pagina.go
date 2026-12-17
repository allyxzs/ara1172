package main

const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1172 — Physical Accessibility Diary</title>
<style>
*{box-sizing:border-box}:root{--accent:#e879f9;--accent2:#a21caf;--bg:#170a1e;--surface:rgba(255,255,255,.06);--text:#f4f6fb;--muted:#b8c0d4;--border:rgba(255,255,255,.14)}
body{margin:0;font-family:system-ui,-apple-system,'Segoe UI',sans-serif;background:radial-gradient(900px 500px at 85% -10%,color-mix(in srgb,var(--accent) 28%,transparent),transparent),var(--bg);color:var(--text)}
.wrap{max-width:1120px;margin:0 auto;padding:22px 18px 44px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;gap:8px;align-items:center;padding:8px 14px;border:1px solid var(--border);border-radius:999px;background:var(--surface);backdrop-filter:blur(10px);font-weight:700}
.langs{display:flex;gap:6px;flex-wrap:wrap}.langs button{padding:8px 16px;border-radius:999px;border:1px solid var(--border);background:var(--surface);color:var(--text);cursor:pointer;font-weight:700}
.langs button[aria-pressed='true']{background:linear-gradient(120deg,var(--accent),var(--accent2));color:#0b0f16;border-color:transparent}
.hero{display:grid;grid-template-columns:minmax(0,1.25fr) minmax(220px,.75fr);gap:26px;align-items:center;margin:30px 0 22px}
h1{font-size:clamp(30px,5vw,52px);line-height:1.05;margin:0 0 12px}.sub{color:var(--muted);font-size:17px;line-height:1.55;max-width:62ch}
.motif{height:190px;border-radius:22px;background:repeating-linear-gradient(45deg,var(--accent) 0 14px,transparent 14px 34px,var(--accent2) 34px 44px,transparent 44px 70px);opacity:.9;transform:skewY(-3deg)}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,340px),1fr));gap:18px}
.card{background:var(--surface);border:1px solid var(--border);border-radius:22px;padding:20px;backdrop-filter:blur(12px);box-shadow:0 18px 40px rgba(0,0,0,.35)}
form{display:grid;gap:13px}label{display:grid;gap:6px;color:var(--muted);font-size:14px;font-weight:600}
input,select{width:100%;padding:11px 13px;border-radius:12px;border:1px solid var(--border);background:rgba(0,0,0,.28);color:var(--text);font-size:15px}
.check{display:flex;align-items:center;gap:10px}.check input{width:20px;height:20px;accent-color:var(--accent)}
.row{display:flex;flex-wrap:wrap;gap:10px;margin-top:16px}
.btn{padding:12px 20px;border-radius:999px;border:0;cursor:pointer;font-weight:800;font-size:15px;background:linear-gradient(120deg,var(--accent),var(--accent2));color:#0b0f16}
.btn.ghost{background:transparent;border:1px solid var(--border);color:var(--text)}
.big{font-size:clamp(52px,9vw,84px);font-weight:900;line-height:1;background:linear-gradient(120deg,var(--accent),#fff);-webkit-background-clip:text;background-clip:text;color:transparent}
.metrics{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,140px),1fr));gap:10px;margin:16px 0}
.metric{border:1px solid var(--border);border-radius:16px;padding:12px;background:rgba(0,0,0,.22)}.metric b{display:block;font-size:22px}.metric span{color:var(--muted);font-size:13px}
ul.lines{margin:8px 0 0;padding-left:20px;line-height:1.65;color:var(--muted)}ul.lines b{color:var(--text)}
.note{margin-top:18px;border-left:4px solid var(--accent);padding:12px 16px;background:var(--surface);border-radius:0 16px 16px 0;color:var(--muted);line-height:1.55}
footer{color:var(--muted);margin-top:22px;font-size:14px}
@media(max-width:720px){.hero{grid-template-columns:1fr}}
</style></head><body><div class="wrap">
<header><span class="pill">ARA 1172 · 127.0.0.1:11720</span>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<section class="hero"><div><h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p></div><div class='motif' aria-hidden='true'></div></section>
<div class="grid">
<section class="card"><form id="f"><label><span data-i18n='f_energy'></span><input type='number' data-field='energy' value='7'></label><label><span data-i18n='f_mobility_minutes'></span><input type='number' data-field='mobility_minutes' value='35'></label><label><span data-i18n='f_barriers'></span><input type='number' data-field='barriers' value='2'></label><label><span data-i18n='f_wins'></span><input type='number' data-field='wins' value='3'></label><label><span data-i18n='f_routine_done'></span><input type='number' data-field='routine_done' value='4'></label><label><span data-i18n='f_routine_total'></span><input type='number' data-field='routine_total' value='5'></label></form>
<div class="row"><button class="btn" id="run" data-i18n="run"></button><button class="btn ghost" id="demoBtn" data-i18n="demo"></button></div></section>
<section class="card"><h2 data-i18n="result"></h2><div class="big" id="big">—</div><p class="sub" id="headline" data-i18n="waiting"></p>
<div class="metrics" id="metrics"></div><ul class="lines" id="lines"></ul></section>
</div>
<div class="note"><b data-i18n="disclaimer"></b>: <span data-i18n="note"></span></div>
<footer data-i18n="privacy"></footer></div>
<script>
const I18N={"en": {"run": "Run analysis", "demo": "Load demo", "result": "Result", "waiting": "Fill in the form or load the demo to see the result here.", "disclaimer": "Honest note", "privacy": "Local and private: everything runs on 127.0.0.1 on your machine. Nothing is sent to the cloud.", "lang": "Language", "score": "Routine adherence", "title": "Physical Accessibility Diary", "subtitle": "Log today and compare with the demo week: routine adherence, energy trend, movement and barriers — evolution at a glance.", "f_energy": "Energy today (0–10)", "f_mobility_minutes": "Movement today (minutes)", "f_barriers": "Barriers met today", "f_wins": "Wins today", "f_routine_done": "Routine items done", "f_routine_total": "Routine items planned", "note": "A personal diary for noticing patterns. It is not medical advice and does not replace a health professional; if pain or fatigue worsens, seek qualified care."}, "pt": {"run": "Executar análise", "demo": "Carregar demo", "result": "Resultado", "waiting": "Preencha o formulário ou carregue a demo para ver o resultado aqui.", "disclaimer": "Ressalva honesta", "privacy": "Local e privado: tudo roda em 127.0.0.1 na sua máquina. Nada é enviado para a nuvem.", "lang": "Idioma", "score": "Adesão à rotina", "title": "Diário de Acessibilidade Física", "subtitle": "Registre hoje e compare com a semana da demo: adesão à rotina, tendência de energia, movimento e barreiras — a evolução num relance.", "f_energy": "Energia de hoje (0–10)", "f_mobility_minutes": "Movimento de hoje (minutos)", "f_barriers": "Barreiras encontradas hoje", "f_wins": "Conquistas de hoje", "f_routine_done": "Itens da rotina feitos", "f_routine_total": "Itens da rotina planejados", "note": "Um diário pessoal para perceber padrões. Não é orientação médica e não substitui profissional de saúde; se dor ou fadiga piorarem, procure atendimento qualificado."}, "es": {"run": "Ejecutar análisis", "demo": "Cargar demo", "result": "Resultado", "waiting": "Completa el formulario o carga la demo para ver el resultado aquí.", "disclaimer": "Nota honesta", "privacy": "Local y privado: todo se ejecuta en 127.0.0.1 en tu máquina. Nada se envía a la nube.", "lang": "Idioma", "score": "Adherencia a la rutina", "title": "Diario de Accesibilidad Física", "subtitle": "Registra hoy y compara con la semana de la demo: adherencia a la rutina, tendencia de energía, movimiento y barreras — la evolución de un vistazo.", "f_energy": "Energía de hoy (0–10)", "f_mobility_minutes": "Movimiento de hoy (minutos)", "f_barriers": "Barreras encontradas hoy", "f_wins": "Logros de hoy", "f_routine_done": "Ítems de la rutina hechos", "f_routine_total": "Ítems de la rutina planeados", "note": "Un diario personal para notar patrones. No es consejo médico y no sustituye a un profesional de la salud; si el dolor o la fatiga empeoran, busca atención cualificada."}};
let lang=localStorage.getItem('ara1172-lang')||'en'; if(!I18N[lang]) lang='en';
function apply(){document.documentElement.lang=(lang==='pt'?'pt-BR':lang);
 document.querySelectorAll('[data-i18n]').forEach(e=>{const v=I18N[lang][e.dataset.i18n]; if(v) e.textContent=v;});
 document.querySelectorAll('[data-lang]').forEach(b=>b.setAttribute('aria-pressed',b.dataset.lang===lang?'true':'false'));
 document.title='ARA 1172 — '+I18N[lang].title;}
document.querySelectorAll('[data-lang]').forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem('ara1172-lang',lang);apply();});
function payload(){const o={};document.querySelectorAll('[data-field]').forEach(e=>{o[e.dataset.field]=e.type==='checkbox'?e.checked:(e.type==='number'?Number(e.value):e.value);});return o;}
function show(r){document.getElementById('big').textContent=(r.score??'—')+'%';
 document.getElementById('headline').textContent=r.headline||'';
 document.getElementById('metrics').innerHTML=(r.metrics||[]).map(m=>'<div class="metric"><b>'+m.value+'</b><span>'+m.label+'</span></div>').join('');
 document.getElementById('lines').innerHTML=(r.lines||[]).map(l=>'<li>'+l+'</li>').join('');}
async function call(url,opt){const r=await fetch(url,opt);show(await r.json());}
document.getElementById('run').onclick=()=>call('/api/diary?lang='+lang,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(payload())});
document.getElementById('demoBtn').onclick=()=>call('/api/demo?lang='+lang);
apply();
</script></body></html>`
