'use strict';
const $=s=>document.querySelector(s);
let DATA=null, view='Overview', selectedId=null, datasets=null, assets=null, chatLog=[];
const NAV=['Overview','Digital Twin','Factory Designer','Machine Inventory','Asset Library','Live Monitoring','Predictive Maintenance','ML Center','Simulation Lab','Diagram Studio','Alerts','Maintenance','Datasets','Analytics','Reports','Settings'];
const ICONS={'Overview':'◈','Digital Twin':'⬡','Factory Designer':'✦','Machine Inventory':'▦','Asset Library':'▤','Live Monitoring':'〜','Predictive Maintenance':'⚠','ML Center':'◉','Simulation Lab':'⚗','Diagram Studio':'⌘','Alerts':'🔔','Maintenance':'🔧','Datasets':'⛁','Analytics':'📊','Reports':'📄','Settings':'⚙'};
const TYPES=['Motor','Pump','Compressor','Conveyor','Robotic Arm','CNC Machine','Fan','Turbine','Generator','Gearbox','Boiler','Press','Mixer','Packaging Machine'];
const FAULTS=[['none','✅ Normal / clear fault'],['bearing_wear','Bearing wear'],['overheating','Overheating'],['cooling_failure','Cooling failure'],['vibration','Excessive vibration'],['pressure_loss','Pressure loss'],['cavitation','Pump cavitation'],['overload','Motor overload'],['jam','Conveyor jam'],['degradation','Gradual degradation'],['sensor_failure','Sensor failure'],['sudden_failure','Sudden failure'],['offline','Take offline'],['maintenance','Maintenance mode'],['restart','Restart / repair']];
const esc=s=>String(s??'').replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]));
const fmt=(v,d=0)=>Number(v||0).toFixed(d);
function toast(msg){const t=$('#toast');t.textContent=msg;t.classList.add('show');setTimeout(()=>t.classList.remove('show'),3400);}
async function api(path,body){const r=await fetch(path,{method:body?'POST':'GET',headers:{'Content-Type':'application/json'},body:body?JSON.stringify(body):undefined});if(!r.ok)throw new Error(await r.text());return r.json();}
async function refresh(){try{DATA=await api('/api/state');$('#factoryName').textContent=DATA.state.factoryName+' · simulated sensors · tick '+DATA.state.sim.tick;if(!selectedId&&DATA.state.machines[0])selectedId=DATA.state.machines[0].id;render();}catch(e){console.error(e);}}
function machines(){return DATA.state.machines;}
function sel(){return machines().find(m=>m.id===selectedId)||machines()[0];}
function statusColor(s){return{running:'#22c55e',warning:'#f59e0b',degraded:'#f97316',critical:'#ef4444',offline:'#64748b',maintenance:'#94a3b8'}[s]||'#94a3b8';}
function pill(s){return `<span class="pill ${s}">${s}</span>`;}

$('#nav').innerHTML=NAV.map(n=>`<button data-v="${n}">${ICONS[n]} ${n}</button>`).join('');
document.querySelectorAll('#nav button').forEach(b=>b.onclick=()=>{view=b.dataset.v;render();});
$('#pauseBtn').onclick=async()=>{await api('/api/sim',{action:DATA.state.sim.running?'pause':'resume'});refresh();};
$('#estopBtn').onclick=async()=>{await api('/api/sim',{action:'estop'});toast('Emergency stop: all machines offline');refresh();};
$('#startAllBtn').onclick=async()=>{await api('/api/sim',{action:'startall'});toast('All machines started');refresh();};
$('#globalSearch').oninput=e=>{const q=e.target.value.toLowerCase();const m=machines().find(m=>(m.id+' '+m.type+' '+m.name).toLowerCase().includes(q));if(m){selectedId=m.id;if(view!=='Digital Twin')view='Digital Twin';render();}};

function kpiCards(){const k=DATA.kpis;return `<div class="grid kpis">
 ${[['Total machines',k.total,''],['Running',k.running,''],['Critical',k.critical,''],['Active alerts',k.activeAlerts,''],['Avg health',fmt(k.avgHealth)+'%',''],['Predicted failures',k.predictedFailures,'>45% prob.'],['Energy now',fmt(k.energyKW)+' kW','simulated']].map(([t,v,s])=>`<div class="card"><h3>${t}</h3><div class="kpi">${v} <small>${s}</small></div></div>`).join('')}
</div>`;}
function machineTable(list){return `<div style="overflow:auto"><table><tr><th>ID</th><th>Machine</th><th>Zone</th><th>Status</th><th>Health</th><th>Failure %</th><th>Temp</th><th>Vibration</th><th>RPM</th><th>Load</th><th></th></tr>
${list.map(m=>`<tr><td><b>${m.id}</b></td><td>${esc(m.type)}</td><td>${esc(m.zone)}</td><td>${pill(m.status)}</td><td>${fmt(m.health)}%</td><td>${fmt(m.failureProb*100)}%</td><td>${fmt(m.temp)}°C</td><td>${fmt(m.vibration,1)} mm/s</td><td>${fmt(m.rpm)}</td><td>${fmt(m.load*100)}%</td><td><button class="btn small" onclick="selectMachine('${m.id}')">Inspect</button></td></tr>`).join('')}</table></div>`;}
window.selectMachine=id=>{selectedId=id;view='Digital Twin';render();};
function drawLine(canvas,series,colors,labels){if(!canvas)return;const ctx=canvas.getContext('2d');const W=canvas.width=canvas.clientWidth*2,H=canvas.height=440;ctx.clearRect(0,0,W,H);
 ctx.strokeStyle='#1d2f4d';for(let i=1;i<5;i++){ctx.beginPath();ctx.moveTo(0,H*i/5);ctx.lineTo(W,H*i/5);ctx.stroke();}
 series.forEach((data,si)=>{if(data.length<2)return;const max=Math.max(...data)*1.15||1,min=Math.min(0,...data);ctx.strokeStyle=colors[si];ctx.lineWidth=3;ctx.beginPath();
  data.forEach((v,i)=>{const x=i/(data.length-1)*(W-30)+15,y=H-20-((v-min)/(max-min))*(H-50);i?ctx.lineTo(x,y):ctx.moveTo(x,y);});ctx.stroke();
  ctx.fillStyle=colors[si];ctx.font='24px Segoe UI';ctx.fillText(labels[si]+' '+fmt(data[data.length-1],1),18,30+si*30);});}
function historySeries(key){const m=sel();return m?m.history.map(p=>p[key]):[];}

function render(){
 document.querySelectorAll('#nav button').forEach(b=>b.classList.toggle('active',b.dataset.v===view));
 $('#pageTitle').textContent=view;
 $('#pauseBtn').textContent=DATA.state.sim.running?'⏸ Pause sim':'▶ Resume sim';
 const V=$('#view');
 if(view==='Overview'){V.innerHTML=kpiCards()+`<div class="grid cols2" style="margin-top:14px">
   <div class="card"><h3>Live sensors — ${sel()?esc(sel().name):''} (simulated)</h3><canvas class="chart" id="c1"></canvas></div>
   <div class="card"><h3>Top failure risks</h3>${[...machines()].sort((a,b)=>b.failureProb-a.failureProb).slice(0,5).map(m=>`<p style="margin:9px 0"><b>${m.id}</b> ${esc(m.type)} — ${fmt(m.failureProb*100)}%<span class="bar" style="margin-top:4px"><i style="width:${m.failureProb*100}%;background:${statusColor(m.status)}"></i></span></p>`).join('')}
   <button class="btn primary" onclick="go('Digital Twin')">Open 3D Digital Twin →</button></div></div>
   <div class="card" style="margin-top:14px"><h3>Machines</h3>${machineTable(machines())}</div>`;
  drawLine($('#c1'),[historySeries('temp'),historySeries('vibration'),historySeries('health')],['#f97316','#22d3ee','#22c55e'],['Temp °C','Vib mm/s','Health %']);}
 else if(view==='Digital Twin')renderTwin(V);
 else if(view==='Factory Designer')renderDesigner(V);
 else if(view==='Machine Inventory')renderInventory(V);
 else if(view==='Asset Library')renderAssets(V);
 else if(view==='Live Monitoring'){V.innerHTML=kpiCards()+`<div class="grid cols2" style="margin-top:14px">
   <div class="card"><h3>Temperature / vibration / health — ${esc(sel().name)}</h3><canvas class="chart" id="c1"></canvas></div>
   <div class="card"><h3>Failure probability & power</h3><canvas class="chart" id="c2"></canvas></div></div>
   <div class="card" style="margin-top:14px"><h3>All machines (live, simulated)</h3>${machineTable(machines())}</div>`;
  drawLine($('#c1'),[historySeries('temp'),historySeries('vibration'),historySeries('health')],['#f97316','#22d3ee','#22c55e'],['Temp °C','Vib','Health %']);
  drawLine($('#c2'),[historySeries('failure').map(v=>v*100),historySeries('power')],['#ef4444','#f59e0b'],['Failure %','Power kW']);}
 else if(view==='Predictive Maintenance'||view==='Analytics')renderPredictive(V);
 else if(view==='ML Center')renderML(V);
 else if(view==='Simulation Lab')renderSimLab(V);
 else if(view==='Diagram Studio')renderDiagram(V);
 else if(view==='Alerts')renderAlerts(V);
 else if(view==='Maintenance')renderMaintenance(V);
 else if(view==='Datasets')renderDatasets(V);
 else if(view==='Reports')renderReports(V);
 else if(view==='Settings')renderSettings(V);
}
window.go=v=>{view=v;render();};

/* ---------- 3D Digital Twin (isometric canvas renderer, animated, state-driven) ---------- */
let cam={az:0.7,zoom:34,ox:0,oy:0}, twinRAF=null;
function renderTwin(V){const m=sel();
 V.innerHTML=`<div id="twinWrap"><canvas id="twinCanvas"></canvas>
 <div class="twin-tools">
  <button class="btn small" onclick="camView('iso')">Isometric</button>
  <button class="btn small" onclick="camView('top')">Top</button>
  <button class="btn small" onclick="camView('front')">Front</button>
  <button class="btn small" onclick="document.getElementById('twinWrap').requestFullscreen()">⛶ Full screen</button>
  <select id="twinSelect">${machines().map(x=>`<option ${x.id===selectedId?'selected':''} value="${x.id}">${x.id} · ${esc(x.type)}</option>`).join('')}</select>
 </div>
 <div class="twin-info" id="twinInfo"></div></div>
 <div class="legend"><span><i style="background:#22c55e"></i>Normal</span><span><i style="background:#f59e0b"></i>Warning</span><span><i style="background:#f97316"></i>Degraded</span><span><i style="background:#ef4444"></i>Critical</span><span><i style="background:#64748b"></i>Offline</span><span>Drag to orbit · scroll to zoom · click a machine to inspect</span></div>
 <div class="card"><h3>Inject fault into selected machine</h3><div class="form">
 <select id="faultSel">${FAULTS.map(([v,l])=>`<option value="${v}">${l}</option>`).join('')}</select>
 <button class="btn primary" id="injectBtn">Inject fault</button>
 <label class="muted">Load <input type="range" id="loadRange" min="20" max="125" value="${fmt((m?m.load:.65)*100)}"> <span id="loadVal">${fmt((m?m.load:.65)*100)}%</span></label>
 </div></div>`;
 $('#twinSelect').onchange=e=>{selectedId=e.target.value;render();};
 $('#injectBtn').onclick=async()=>{await api('/api/sim',{action:'fault',machineId:selectedId,fault:$('#faultSel').value});toast('Fault injected: '+$('#faultSel').value+' → '+selectedId);refresh();};
 $('#loadRange').oninput=async e=>{$('#loadVal').textContent=e.target.value+'%';await api('/api/sim',{action:'load',machineId:selectedId,load:e.target.value/100});};
 const cv=$('#twinCanvas');let drag=null;
 cv.onmousedown=e=>drag={x:e.clientX,y:e.clientY,moved:false};
 cv.onmousemove=e=>{if(!drag)return;const dx=e.clientX-drag.x,dy=e.clientY-drag.y;if(Math.abs(dx)+Math.abs(dy)>3)drag.moved=true;cam.az+=dx*0.008;cam.oy+=dy*0.6;drag.x=e.clientX;drag.y=e.clientY;};
 cv.onmouseup=e=>{if(drag&&!drag.moved)pickMachine(e,cv);drag=null;};
 cv.onwheel=e=>{e.preventDefault();cam.zoom=Math.max(16,Math.min(70,cam.zoom*(e.deltaY<0?1.1:0.9)));};
 if(twinRAF)cancelAnimationFrame(twinRAF);
 const loop=t=>{if(view!=='Digital Twin')return;drawTwin(cv,t/1000);updateTwinInfo();twinRAF=requestAnimationFrame(loop);};
 twinRAF=requestAnimationFrame(loop);
}
window.camView=v=>{if(v==='iso'){cam.az=0.7;cam.zoom=34;cam.oy=0;}if(v==='top'){cam.az=0.0001;cam.zoom=30;}if(v==='front'){cam.az=Math.PI/2;cam.zoom=30;}};
let projected=[];
function proj(x,y,z,W,H){const c=Math.cos(cam.az),s=Math.sin(cam.az);const rx=x*c-y*s,ry=x*s+y*c;return[W/2+rx*cam.zoom+cam.ox,H*0.62+(ry*0.5-z)*cam.zoom+cam.oy,ry];}
function poly(ctx,pts,fill,stroke){ctx.beginPath();pts.forEach((p,i)=>i?ctx.lineTo(p[0],p[1]):ctx.moveTo(p[0],p[1]));ctx.closePath();if(fill){ctx.fillStyle=fill;ctx.fill();}if(stroke){ctx.strokeStyle=stroke;ctx.stroke();}}
function box(ctx,x,y,w,d,h,W,H,top,side){const a=proj(x,y,0,W,H),b=proj(x+w,y,0,W,H),c=proj(x+w,y+d,0,W,H),e=proj(x,y+d,0,W,H);
 const a2=proj(x,y,h,W,H),b2=proj(x+w,y,h,W,H),c2=proj(x+w,y+d,h,W,H),e2=proj(x,y+d,h,W,H);
 poly(ctx,[b,c,c2,b2],shade(side,-25));poly(ctx,[c,e,e2,c2],shade(side,-45));poly(ctx,[a2,b2,c2,e2],top,'rgba(255,255,255,.18)');return c2;}
function shade(hex,amt){const n=parseInt(hex.slice(1),16);let r=(n>>16)+amt,g=(n>>8&255)+amt,b=(n&255)+amt;r=Math.max(0,Math.min(255,r));g=Math.max(0,Math.min(255,g));b=Math.max(0,Math.min(255,b));return`rgb(${r},${g},${b})`;}
function pickMachine(e,cv){const r=cv.getBoundingClientRect();const mx=(e.clientX-r.left)*(cv.width/r.width)/2,my=(e.clientY-r.top)*(cv.height/r.height)/2;
 let best=null,bd=1e9;projected.forEach(p=>{const d=(p.x-mx)**2+(p.y-my)**2;if(d<bd){bd=d;best=p;}});
 if(best&&bd<9000){selectedId=best.id;render();}}
function drawTwin(cv,t){const ctx=cv.getContext('2d');const W=cv.width=cv.clientWidth*2,H=cv.height=1120;ctx.scale(2,2);const w=W/2,h=H/2;
 const grad=ctx.createLinearGradient(0,0,0,h);grad.addColorStop(0,'#0b1c38');grad.addColorStop(1,'#06101f');ctx.fillStyle=grad;ctx.fillRect(0,0,w,h);
 // floor + zones + grid
 poly(ctx,[proj(-1,-1,0,w,h),proj(21,-1,0,w,h),proj(21,13,0,w,h),proj(-1,13,0,w,h)],'#0e2038','#1d3a5f');
 ctx.strokeStyle='rgba(56,130,200,.18)';for(let i=0;i<=20;i+=2){const a=proj(i,-1,0,w,h),b=proj(i,13,0,w,h);ctx.beginPath();ctx.moveTo(a[0],a[1]);ctx.lineTo(b[0],b[1]);ctx.stroke();}
 for(let j=0;j<=12;j+=2){const a=proj(-1,j,0,w,h),b=proj(21,j,0,w,h);ctx.beginPath();ctx.moveTo(a[0],a[1]);ctx.lineTo(b[0],b[1]);ctx.stroke();}
 // walls, racks, pipes, lights
 box(ctx,-1,-1,22,0.3,3.2,w,h,'#132c4d','#10263f');box(ctx,-1,-1,0.3,14,3.2,w,h,'#132c4d','#0d2138');
 for(let i=0;i<4;i++){box(ctx,18.6,1+i*3,1.6,2.2,2.4,w,h,'#7c4a1e','#5b3413');}
 ctx.strokeStyle='#38bdf8';ctx.lineWidth=3;ctx.beginPath();let p1=proj(0,11.6,2.6,w,h),p2=proj(20,11.6,2.6,w,h);ctx.moveTo(p1[0],p1[1]);ctx.lineTo(p2[0],p2[1]);ctx.stroke();
 for(let i=0;i<5;i++){const p=proj(2+i*4.5,5,4.4,w,h);ctx.fillStyle='rgba(165,243,252,.9)';ctx.beginPath();ctx.arc(p[0],p[1],4,0,7);ctx.fill();
  const gl=ctx.createRadialGradient(p[0],p[1],2,p[0],p[1],90);gl.addColorStop(0,'rgba(125,211,252,.16)');gl.addColorStop(1,'transparent');ctx.fillStyle=gl;ctx.beginPath();ctx.arc(p[0],p[1],90,0,7);ctx.fill();}
 // machines sorted by depth
 projected=[];
 const sorted=[...machines()].sort((a,b)=>(a.x*Math.sin(cam.az)+a.y*Math.cos(cam.az))-(b.x*Math.sin(cam.az)+b.y*Math.cos(cam.az)));
 sorted.forEach(m=>drawMachine(ctx,m,w,h,t));
}
function drawMachine(ctx,m,w,h,t){const col=statusColor(m.status);const running=!['offline','maintenance'].includes(m.status);
 const vib=m.vibration>4.5&&running?Math.sin(t*40)*Math.min(3,m.vibration*0.35):0;
 const x=m.x+vib*0.02,y=m.y;
 // status ring
 const c=proj(x+0.8,y+0.8,0.02,w,h);ctx.strokeStyle=col;ctx.lineWidth=m.id===selectedId?4:2;ctx.beginPath();ctx.ellipse(c[0],c[1],cam.zoom*1.05,cam.zoom*0.52,0,0,7);ctx.stroke();
 if(m.id===selectedId){ctx.fillStyle='rgba(34,211,238,.12)';ctx.fill();}
 const body='#2b4a73',accent=col;
 if(m.type==='Conveyor'){box(ctx,x,y,2.4,0.9,0.55,w,h,'#334155',body);
  for(let i=0;i<4;i++){const px=x+0.25+((i*0.6+(running?t*0.55:0))%2);box(ctx,px,y+0.18,0.42,0.55,0.95,w,h,'#b45309','#92400e');}}
 else if(m.type==='Robotic Arm'){box(ctx,x+0.3,y+0.3,1,1,0.5,w,h,'#475569',body);
  const base=proj(x+0.8,y+0.8,0.5,w,h),swing=running?Math.sin(t*1.4)*0.7:0;
  const j1=proj(x+0.8+Math.sin(swing)*0.7,y+0.8,1.9,w,h),j2=proj(x+0.8+Math.sin(swing)*1.5,y+0.8+Math.cos(t*1.4)*0.4,1.25,w,h);
  ctx.strokeStyle='#f59e0b';ctx.lineWidth=11;ctx.lineCap='round';ctx.beginPath();ctx.moveTo(base[0],base[1]);ctx.lineTo(j1[0],j1[1]);ctx.lineTo(j2[0],j2[1]);ctx.stroke();
  ctx.fillStyle=accent;ctx.beginPath();ctx.arc(j2[0],j2[1],7,0,7);ctx.fill();}
 else if(m.type==='Fan'||m.type==='Turbine'){box(ctx,x+0.25,y+0.25,1.1,1.1,1.5,w,h,'#3b5b84',body);
  const c2=proj(x+0.8,y+1.36,0.95,w,h);ctx.strokeStyle='#cbd5e1';ctx.lineWidth=5;
  for(let i=0;i<4;i++){const a=(running?t*(2+m.rpm/220):0.4)+i*Math.PI/2;ctx.beginPath();ctx.moveTo(c2[0],c2[1]);ctx.lineTo(c2[0]+Math.cos(a)*cam.zoom*0.55,c2[1]+Math.sin(a)*cam.zoom*0.55);ctx.stroke();}
  ctx.fillStyle=accent;ctx.beginPath();ctx.arc(c2[0],c2[1],6,0,7);ctx.fill();}
 else if(m.type==='Pump'||m.type==='Compressor'||m.type==='Boiler'){box(ctx,x,y+0.2,1.7,1.1,0.8,w,h,'#3b5b84',body);
  const c2=proj(x+0.85,y+0.75,1.25,w,h);ctx.fillStyle='#527ca8';ctx.beginPath();ctx.ellipse(c2[0],c2[1],cam.zoom*0.62,cam.zoom*0.34,0,0,7);ctx.fill();
  ctx.strokeStyle=accent;ctx.lineWidth=3;ctx.beginPath();ctx.ellipse(c2[0],c2[1],cam.zoom*0.62,cam.zoom*0.34,0,0,7);ctx.stroke();
  if(running){ctx.fillStyle='rgba(56,189,248,.85)';for(let i=0;i<3;i++){const fx=x+1.8+((t*1.4+i*0.5)%1.2);const fp=proj(fx,y+0.75,0.7,w,h);ctx.beginPath();ctx.arc(fp[0],fp[1],3.5,0,7);ctx.fill();}}}
 else if(m.type==='Motor'||m.type==='Generator'||m.type==='Gearbox'){box(ctx,x,y+0.25,1.8,1.05,0.95,w,h,'#3f6694',body);
  const c2=proj(x+1.82,y+0.78,0.62,w,h);ctx.strokeStyle='#e2e8f0';ctx.lineWidth=4;const a=running?t*(2+m.rpm/180):0.5;
  ctx.beginPath();ctx.moveTo(c2[0]-Math.cos(a)*14,c2[1]-Math.sin(a)*14);ctx.lineTo(c2[0]+Math.cos(a)*14,c2[1]+Math.sin(a)*14);ctx.stroke();
  for(let i=0;i<4;i++)box(ctx,x+0.18+i*0.38,y+0.18,0.16,1.2,1.08,w,h,'#2b4a73','#1e3a5c');}
 else{box(ctx,x,y,1.7,1.25,1.45,w,h,'#3b5b84',body);
  const s=proj(x+0.85,y+1.27,1.05,w,h);ctx.fillStyle=running?'#0ea5e9':'#334155';ctx.fillRect(s[0]-16,s[1]-11,32,22);
  ctx.fillStyle='#e0f2fe';ctx.font='bold 10px Segoe UI';ctx.textAlign='center';ctx.fillText(fmt(m.temp)+'°C',s[0],s[1]+3);}
 // label + health bar
 const lp=proj(x+0.85,y+0.7,2.15,w,h);projected.push({id:m.id,x:lp[0],y:lp[1]+30});
 ctx.font='bold 12px Segoe UI';ctx.textAlign='center';ctx.fillStyle='rgba(4,12,24,.75)';
 const label=m.id;const tw=ctx.measureText(label).width+14;ctx.fillRect(lp[0]-tw/2,lp[1]-13,tw,18);
 ctx.fillStyle='#fff';ctx.fillText(label,lp[0],lp[1]+1);
 ctx.fillStyle='#16263f';ctx.fillRect(lp[0]-26,lp[1]+8,52,5);ctx.fillStyle=col;ctx.fillRect(lp[0]-26,lp[1]+8,52*m.health/100,5);
 if(m.status==='critical'&&Math.sin(t*6)>0){ctx.fillStyle='#ef4444';ctx.font='bold 15px Segoe UI';ctx.fillText('⚠',lp[0],lp[1]-20);}
}
function updateTwinInfo(){const el=$('#twinInfo');if(!el)return;const m=sel();if(!m)return;
 el.innerHTML=`<h3>${esc(m.name)}</h3><div><span>Status</span>${pill(m.status)}</div>
 ${[['Zone',m.zone],['Health',fmt(m.health)+'%'],['Failure probability',fmt(m.failureProb*100)+'%'],['Anomaly score',fmt(m.anomaly,2)],['RUL estimate',m.rulHours?fmt(m.rulHours)+' h (est.)':'—'],['Temperature',fmt(m.temp,1)+' °C'],['Vibration',fmt(m.vibration,2)+' mm/s'],['Pressure',fmt(m.pressure,1)+' bar'],['RPM',fmt(m.rpm)],['Load',fmt(m.load*100)+'%'],['Current',fmt(m.current,1)+' A'],['Voltage',fmt(m.voltage)+' V'],['Power',fmt(m.powerKW,1)+' kW'],['Fault',m.fault?m.fault.replaceAll('_',' '):'none']].map(([k,v])=>`<div><span>${k}</span><b>${esc(v)}</b></div>`).join('')}
 <p class="muted" style="margin-top:6px">Simulated sensors. Health, failure probability, anomaly and RUL are separate values.</p>`;}

/* ---------- Other views ---------- */
function renderDesigner(V){V.innerHTML=`<div class="card"><h2 class="section">AI Factory Layout Generator</h2>
 <p class="muted">Describe your factory. The generator parses machine counts, assigns zones/IDs/sensors, saves the layout, and rebuilds the 3D twin.</p>
 <div class="form" style="margin-top:12px"><input id="layoutPrompt" style="flex:1;min-width:320px" value="Create a medium automotive factory with 4 conveyor belts, 4 robotic arms, 3 motors, 2 compressors, 2 CNC machines and 1 packaging machine">
 <button class="btn primary" id="genLayout">Generate factory</button></div>
 <h3 style="margin:18px 0 8px">Templates</h3><div class="form">
 ${['automotive','electronics','food','chemical','textile','steel','pharma','water','general'].map(t=>`<button class="btn" onclick="genTemplate('${t}')">${t}</button>`).join('')}
 </div></div>
 <div class="card" style="margin-top:14px"><h3>Current layout — 2D floor plan (click a machine to inspect in 3D)</h3>
 <div style="position:relative;height:340px;background:#0a1830;border:1px solid var(--line);border-radius:10px;overflow:hidden">
 ${machines().map(m=>`<button title="${esc(m.name)}" onclick="selectMachine('${m.id}')" style="position:absolute;left:${4+m.x*4.4}%;top:${6+m.y*7}%;background:${statusColor(m.status)};border:0;border-radius:7px;padding:6px 8px;font-size:11px;font-weight:700;color:#04121f;cursor:pointer">${m.id}</button>`).join('')}
 </div><p class="muted" style="margin-top:8px">${machines().length} machines · zones: ${[...new Set(machines().map(m=>m.zone))].join(', ')}</p></div>`;
 $('#genLayout').onclick=async()=>{const r=await api('/api/layout',{prompt:$('#layoutPrompt').value});toast('Factory generated: '+r.machines+' machines');await refresh();view='Digital Twin';render();};}
window.genTemplate=async t=>{const r=await api('/api/layout',{template:t});toast(t+' factory generated: '+r.machines+' machines');await refresh();view='Digital Twin';render();};

function renderInventory(V){V.innerHTML=`<div class="card"><h2 class="section">Add machine</h2><div class="form">
 <select id="newType">${TYPES.map(t=>`<option>${t}</option>`).join('')}</select>
 <input id="newName" placeholder="Name (optional)"><input id="newZone" placeholder="Zone" value="Production A">
 <button class="btn primary" id="addMachine">+ Add machine</button></div></div>
 <div class="card" style="margin-top:14px"><h3>Inventory (${machines().length})</h3><div style="overflow:auto"><table>
 <tr><th>ID</th><th>Name</th><th>Type</th><th>Zone</th><th>Status</th><th>Health</th><th>Hours</th><th>Actions</th></tr>
 ${machines().map(m=>`<tr><td><b>${m.id}</b></td><td>${esc(m.name)}</td><td>${esc(m.type)}</td><td>${esc(m.zone)}</td><td>${pill(m.status)}</td><td>${fmt(m.health)}%</td><td>${fmt(m.hours)}</td>
 <td><button class="btn small" onclick="selectMachine('${m.id}')">3D</button> <button class="btn small" onclick="dupMachine('${m.id}')">Duplicate</button> <button class="btn small" onclick="delMachine('${m.id}')">Delete</button></td></tr>`).join('')}
 </table></div></div>`;
 $('#addMachine').onclick=async()=>{await api('/api/machines',{action:'add',machine:{type:$('#newType').value,name:$('#newName').value,zone:$('#newZone').value}});toast('Machine added');refresh();};}
window.dupMachine=async id=>{await api('/api/machines',{action:'duplicate',id});refresh();};
window.delMachine=async id=>{if(confirm('Delete '+id+'?')){await api('/api/machines',{action:'delete',id});refresh();}};

async function renderAssets(V){if(!assets)assets=await api('/api/assets');
 V.innerHTML=`<div class="card"><h2 class="section">3D Asset Library</h2>
 <p class="muted">Built-in procedural 3D models (no license risk) with state-driven animation. Add any asset to the factory floor, or import your own GLB/GLTF in a future asset pack — see README for licensed sources (Kenney, Poly Haven, Khronos).</p>
 <div class="form" style="margin-top:10px"><input id="assetSearch" placeholder="Search assets…" style="flex:1"></div></div>
 <div class="grid cols3" style="margin-top:14px" id="assetGrid"></div>`;
 const draw=q=>{$('#assetGrid').innerHTML=assets.filter(a=>(a.Name+a.Category).toLowerCase().includes(q)).map(a=>`<div class="card"><h3>${esc(a.Category)}</h3>
  <p style="font-size:17px;font-weight:700">${esc(a.Name)}</p><p class="muted">${esc(a.Format)}<br>~${a.Polygons} polygons · ${esc(a.Animation)} animation<br>${esc(a.License)}</p>
  <button class="btn small primary" style="margin-top:10px" onclick="addAsset('${esc(a.Name)}')">Add to factory</button></div>`).join('');};
 draw('');$('#assetSearch').oninput=e=>draw(e.target.value.toLowerCase());}
window.addAsset=async name=>{const type=TYPES.find(t=>name.toLowerCase().includes(t.toLowerCase().split(' ')[0]))||'Motor';
 await api('/api/machines',{action:'add',machine:{type,name,zone:'Production A'}});toast(name+' added to factory');refresh();};

function renderPredictive(V){const sorted=[...machines()].sort((a,b)=>b.failureProb-a.failureProb);
 V.innerHTML=`<div class="grid cols2"><div class="card"><h2 class="section">Predictive Maintenance</h2>
 <p class="muted">Failure probability comes from the trained ML model after you train in ML Center (otherwise a transparent heuristic). Health, anomaly and RUL are shown separately — they are not interchangeable.</p>
 ${sorted.map(m=>`<p style="margin:11px 0"><b>${m.id}</b> ${esc(m.type)} ${pill(m.status)}<br><span class="muted">Failure ${fmt(m.failureProb*100)}% · Health ${fmt(m.health)}% · Anomaly ${fmt(m.anomaly,2)} · RUL ${m.rulHours?fmt(m.rulHours)+' h (degradation estimate)':'—'}</span>
 <span class="bar" style="margin-top:4px"><i style="width:${m.failureProb*100}%;background:${statusColor(m.status)}"></i></span></p>`).join('')}</div>
 <div class="card"><h2 class="section">AI Maintenance Assistant</h2>
 <div class="chat" id="chat">${chatLog.map(c=>`<div class="msg ${c.who}">${esc(c.text)}</div>`).join('')||'<p class="muted">Try: “Which machines have the highest failure risk?” · “Why is MTR-001 showing high vibration?” · “What maintenance should I schedule this week?”</p>'}</div>
 <div class="form" style="margin-top:12px"><input id="chatInput" style="flex:1" placeholder="Ask about machine health…"><button class="btn primary" id="chatSend">Ask</button></div>
 <p class="muted" style="margin-top:8px">Works offline with a rule-based engine over live machine state. Optional LLM key can be configured later (see README).</p></div></div>`;
 const send=async()=>{const q=$('#chatInput').value.trim();if(!q)return;chatLog.push({who:'user',text:q});render();
  const r=await api('/api/assistant',{question:q});chatLog.push({who:'ai',text:r.answer});render();};
 $('#chatSend').onclick=send;$('#chatInput').onkeydown=e=>{if(e.key==='Enter')send();};}

function renderML(V){const models=DATA.state.models||[];
 V.innerHTML=`<div class="card"><h2 class="section">ML Center — train real models</h2>
 <p class="muted">Bundled real dataset: <b>AI4I 2020 Predictive Maintenance</b> (UCI, 10,000 rows). Features: air/process temperature, rotational speed, torque, tool wear → machine failure. Failure-mode columns are excluded to prevent label leakage. 80/20 split, class-weighted for the rare failure class (~3.4%).</p>
 <div class="form" style="margin-top:12px">
 <select id="mlDataset"><option value="ai4i">AI4I 2020 (bundled)</option>${(datasets||[]).filter(d=>d.id.startsWith('upload')).map(d=>`<option value="${d.id}">${esc(d.name)}</option>`).join('')}</select>
 <select id="mlModel"><option value="forest">Random Forest</option><option value="logistic">Logistic Regression</option><option value="gbm">Gradient Boosting</option></select>
 <button class="btn primary" id="trainBtn">Train model</button><span class="muted" id="trainStatus"></span></div>
 <p class="muted" style="margin-top:8px">After training on AI4I, live machines are scored by that model (sensor→feature mapping documented in README).</p></div>
 <div class="grid cols3" style="margin-top:14px">
 ${models.length?models.map(m=>`<div class="card"><h3>${esc(m.dataset)}</h3><p style="font-size:18px;font-weight:800">${esc(m.name)}</p>
  <p class="muted">Accuracy <b>${fmt(m.accuracy*100,1)}%</b> · Precision ${fmt(m.precision*100,1)}% · Recall ${fmt(m.recall*100,1)}%<br>
  F1 <b>${fmt(m.f1,3)}</b> · ROC-AUC <b>${fmt(m.rocAuc,3)}</b><br>Train ${m.trainRows} / Test ${m.testRows} rows · ${m.durationMs} ms<br>
  Confusion [[TN ${m.confusion[0][0]}, FP ${m.confusion[0][1]}],[FN ${m.confusion[1][0]}, TP ${m.confusion[1][1]}]]</p>
  <h3 style="margin-top:10px">Feature importance</h3>
  ${Object.entries(m.importance||{}).sort((a,b)=>b[1]-a[1]).map(([k,v])=>`<p class="muted">${esc(k)} — ${fmt(v*100,1)}%<span class="bar"><i style="width:${v*100}%"></i></span></p>`).join('')}
  <p class="muted">Importance = model attribution, not proof of causation.</p></div>`).join(''):'<div class="card"><p class="muted">No model trained yet. Click “Train model”.</p></div>'}
 </div>`;
 $('#trainBtn').onclick=async()=>{$('#trainStatus').textContent='Training…';try{const r=await api('/api/train',{model:$('#mlModel').value,dataset:$('#mlDataset').value});
  toast(r.name+' trained: F1 '+fmt(r.f1,3)+', ROC-AUC '+fmt(r.rocAuc,3));await refresh();}catch(e){$('#trainStatus').textContent=e.message;}};}

function renderSimLab(V){V.innerHTML=`<div class="grid cols2">
 <div class="card"><h2 class="section">Simulation Lab</h2>
 <div class="form"><select id="simMachine">${machines().map(m=>`<option ${m.id===selectedId?'selected':''} value="${m.id}">${m.id} · ${esc(m.type)}</option>`).join('')}</select>
 <select id="simFault">${FAULTS.map(([v,l])=>`<option value="${v}">${l}</option>`).join('')}</select>
 <button class="btn primary" id="simInject">Inject</button></div>
 <div class="form" style="margin-top:14px"><label class="muted">Speed <select id="simSpeed">${[0.5,1,2,5].map(s=>`<option ${DATA.state.sim.speed===s?'selected':''} value="${s}">${s}×</option>`).join('')}</select></label>
 <button class="btn" id="simPause">${DATA.state.sim.running?'⏸ Pause':'▶ Resume'}</button>
 <button class="btn" id="simReset">↺ Reset factory</button></div>
 <p class="muted" style="margin-top:12px">Watch the effect simultaneously in the 3D twin, sensor charts, health, anomaly score, ML failure probability and alerts. All values are clearly simulated.</p>
 <button class="btn primary" onclick="go('Digital Twin')">Watch in 3D →</button></div>
 <div class="card"><h3>Selected machine live trend</h3><canvas class="chart" id="c1"></canvas>${machineTable([sel()])}</div></div>`;
 $('#simMachine').onchange=e=>{selectedId=e.target.value;render();};
 $('#simInject').onclick=async()=>{await api('/api/sim',{action:'fault',machineId:selectedId,fault:$('#simFault').value});toast('Injected '+$('#simFault').value);refresh();};
 $('#simSpeed').onchange=async e=>{await api('/api/sim',{action:'speed',speed:Number(e.target.value)});refresh();};
 $('#simPause').onclick=async()=>{await api('/api/sim',{action:DATA.state.sim.running?'pause':'resume'});refresh();};
 $('#simReset').onclick=async()=>{if(confirm('Reset factory to demo layout?')){await api('/api/sim',{action:'reset'});selectedId=null;refresh();}};
 drawLine($('#c1'),[historySeries('temp'),historySeries('vibration'),historySeries('health')],['#f97316','#22d3ee','#22c55e'],['Temp °C','Vib','Health %']);}

function renderDiagram(V){const ds=DATA.state.diagrams||[];
 V.innerHTML=`<div class="card"><h2 class="section">Diagram Studio</h2>
 <div class="form"><input id="dgPrompt" style="flex:1;min-width:280px" placeholder="Describe the system…" value="Complete architecture diagram for my predictive maintenance platform">
 <select id="dgType"><option value="architecture">System architecture</option><option value="iot">IoT / MQTT architecture</option><option value="ml">ML pipeline</option><option value="er">Database ER diagram</option><option value="sequence">Sequence diagram</option><option value="state">Machine state diagram</option></select>
 <button class="btn primary" id="dgGen">Generate diagram</button></div>
 <p class="muted" style="margin-top:8px">Output is Mermaid code — paste it into mermaid.live, GitHub markdown, or draw.io (Arrange → Insert → Advanced → Mermaid) to render/export PNG/SVG/PDF.</p></div>
 ${ds.map(d=>`<div class="card" style="margin-top:14px"><h3>${esc(d.type)} · ${new Date(d.createdAt).toLocaleString()}</h3>
 <p style="font-weight:700;margin-bottom:8px">${esc(d.title)}</p><pre>${esc(d.mermaid)}</pre>
 <div class="form" style="margin-top:10px"><button class="btn small" onclick="copyText(this)" data-text="${esc(d.mermaid)}">Copy Mermaid</button>
 <a class="btn small" target="_blank" href="https://mermaid.live/edit">Open mermaid.live ↗</a></div></div>`).join('')}`;
 $('#dgGen').onclick=async()=>{await api('/api/diagram',{prompt:$('#dgPrompt').value,type:$('#dgType').value});toast('Diagram generated');refresh();};}
window.copyText=btn=>{navigator.clipboard.writeText(btn.dataset.text);toast('Mermaid code copied');};

function renderAlerts(V){const alerts=DATA.state.alerts||[];
 V.innerHTML=`<div class="card"><h2 class="section">Alert Center (${alerts.filter(a=>a.status==='active').length} active)</h2>
 ${alerts.length?`<div style="overflow:auto"><table><tr><th>Severity</th><th>Machine</th><th>Alert</th><th>Detail</th><th>Status</th><th>Actions</th></tr>
 ${alerts.map(a=>`<tr><td><span class="pill ${a.severity==='Critical'?'critical':a.severity==='High'?'degraded':'warning'}">${a.severity}</span></td><td><b>${a.machineId}</b></td><td>${esc(a.title)}</td><td style="white-space:normal;min-width:260px" class="muted">${esc(a.detail)}</td><td>${a.status}</td>
 <td><button class="btn small" onclick="alertAct('${a.id}','ack')">Acknowledge</button> <button class="btn small" onclick="alertAct('${a.id}','task')">Create work order</button> <button class="btn small" onclick="alertAct('${a.id}','resolve')">Resolve</button></td></tr>`).join('')}</table></div>`
 :'<p class="muted">No alerts yet. Inject a fault in Simulation Lab and watch alerts appear.</p>'}</div>`;}
window.alertAct=async(id,action)=>{await api('/api/alerts',{id,action});toast('Alert updated');refresh();};

function renderMaintenance(V){const tasks=DATA.state.tasks||[];
 V.innerHTML=`<div class="card"><h2 class="section">Create work order</h2><div class="form">
 <select id="woMachine">${machines().map(m=>`<option value="${m.id}">${m.id} · ${esc(m.type)}</option>`).join('')}</select>
 <input id="woTitle" placeholder="Task title" style="flex:1;min-width:220px">
 <select id="woPriority"><option>Low</option><option selected>Medium</option><option>High</option><option>Critical</option></select>
 <button class="btn primary" id="woCreate">Create</button></div>
 <p class="muted" style="margin-top:8px">Completing a work order repairs the machine in the simulation (degradation reduced, fault cleared).</p></div>
 <div class="card" style="margin-top:14px"><h3>Work orders</h3>
 ${tasks.length?`<table><tr><th>ID</th><th>Machine</th><th>Task</th><th>Priority</th><th>Status</th><th></th></tr>
 ${tasks.map(t=>`<tr><td>${t.id}</td><td><b>${t.machineId}</b></td><td>${esc(t.title)}</td><td>${t.priority}</td><td>${t.status}</td>
 <td>${t.status==='open'?`<button class="btn small primary" onclick="completeTask('${t.id}')">Complete ✓</button>`:''}</td></tr>`).join('')}</table>`:'<p class="muted">No work orders.</p>'}</div>`;
 $('#woCreate').onclick=async()=>{await api('/api/tasks',{action:'create',machineId:$('#woMachine').value,title:$('#woTitle').value,priority:$('#woPriority').value});toast('Work order created');refresh();};}
window.completeTask=async id=>{await api('/api/tasks',{action:'complete',id});toast('Work order completed — machine repaired');refresh();};

async function renderDatasets(V){if(!datasets)datasets=await api('/api/datasets');
 V.innerHTML=`<div class="card"><h2 class="section">Dataset Center</h2>
 <div class="form"><input type="file" id="dsFile" accept=".csv"><button class="btn primary" id="dsUpload">Upload CSV dataset</button>
 <span class="muted">CSV with header row. For training it needs numeric features + a label column (Machine failure / label / target / failure).</span></div></div>
 <div class="grid cols3" style="margin-top:14px">
 ${datasets.map(d=>`<div class="card"><h3>${esc(d.source)}</h3><p style="font-weight:800;font-size:16px">${esc(d.name)}</p>
 <p class="muted">License: ${esc(d.license)}<br>${esc(d.available)}${d.rows?`<br>Rows: <b>${d.rows}</b> · Columns: ${d.columns.length} · Duplicates: ${d.duplicates}`:''}
 ${d.labelCounts?`<br>Label distribution: ${Object.entries(d.labelCounts).map(([k,v])=>k+'='+v).join(', ')}`:''}</p>
 ${d.columns?`<p class="muted" style="margin-top:6px">${d.columns.map(esc).join(' · ')}</p>`:''}
 ${d.downloadUrl?`<p style="margin-top:8px"><a target="_blank" href="${d.downloadUrl}">Official source ↗</a></p>`:''}
 ${d.id==='ai4i'||d.id.startsWith('upload')?`<button class="btn small primary" style="margin-top:8px" onclick="go('ML Center')">Train on this →</button>`:''}
 </div>`).join('')}</div>`;
 $('#dsUpload').onclick=async()=>{const f=$('#dsFile').files[0];if(!f){toast('Choose a CSV file first');return;}
  const fd=new FormData();fd.append('file',f);const r=await fetch('/api/datasets/upload',{method:'POST',body:fd});
  if(!r.ok){toast(await r.text());return;}datasets=null;toast('Dataset uploaded');render();};}

function renderReports(V){V.innerHTML=`<div class="grid cols3">
 <div class="card"><h3>Machine health report</h3><p class="muted">All machines: health, failure probability, sensors, recommendation. CSV opens in Excel; print this page to PDF for a PDF report.</p>
 <p style="margin-top:12px"><a class="btn primary" href="/api/report.csv">⬇ Download CSV report</a></p>
 <p style="margin-top:8px"><button class="btn" onclick="window.print()">🖨 Print / Save as PDF</button></p></div>
 <div class="card"><h3>Factory summary</h3><p class="muted">${machines().length} machines · ${DATA.kpis.activeAlerts} active alerts · avg health ${fmt(DATA.kpis.avgHealth)}% · energy ${fmt(DATA.kpis.energyKW)} kW (simulated) · ${(DATA.state.models||[]).length} trained model(s) · ${(DATA.state.tasks||[]).filter(t=>t.status==='open').length} open work orders.</p></div>
 <div class="card"><h3>Honesty note</h3><p class="muted">Sensor values are simulated unless you connect real hardware. The AI4I dataset is real public data (UCI). RUL shown is a degradation estimate, not a validated C-MAPSS RUL model — train/upload C-MAPSS data for real RUL work.</p></div></div>
 <div class="card" style="margin-top:14px"><h3>Report preview</h3>${machineTable(machines())}</div>`;}

function renderSettings(V){V.innerHTML=`<div class="grid cols2">
 <div class="card"><h2 class="section">Settings</h2>
 <p class="muted">Simulation speed</p><div class="form" style="margin:8px 0 14px">${[0.5,1,2,5].map(s=>`<button class="btn ${DATA.state.sim.speed===s?'primary':''}" onclick="setSpeed(${s})">${s}×</button>`).join('')}</div>
 <p class="muted">Data mode: <b>simulated</b>. Real-device mode (MQTT/OPC UA) is a documented connector interface — see README “Connecting real hardware”. Simulated machines are never claimed to be physically connected.</p>
 <p class="muted" style="margin-top:10px">Persistence: machines, alerts, work orders, diagrams and model results auto-save to <b>industrix-data.json</b> next to the .exe. Delete it to reset.</p></div>
 <div class="card"><h2 class="section">About</h2><p class="muted">INDUSTRIX AI — Autonomous Industrial Digital Twin, Predictive Maintenance, 3D Factory Simulation & AI Engineering Platform.<br><br>
 Single self-contained executable. No Python, Node, PostgreSQL or Docker required to run. Optional Docker / source build instructions are in the README.</p></div></div>`;}
window.setSpeed=async s=>{await api('/api/sim',{action:'speed',speed:s});refresh();};

refresh();
setInterval(()=>{if(view!=='Digital Twin')refresh();else api('/api/state').then(d=>{DATA=d;});},2000);
