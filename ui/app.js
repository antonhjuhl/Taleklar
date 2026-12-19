'use strict'
const $=id=>document.getElementById(id)
const node=(tag,cls,txt)=>{const n=document.createElement(tag);if(cls)n.className=cls;if(txt)n.textContent=txt;return n}
const icons={
 mic:'M9 5a3 3 0 0 1 6 0v7a3 3 0 0 1-6 0z M5 10v2a7 7 0 0 0 14 0v-2 M12 19v3 M9 22h6',
 past:'M3 11a9 9 0 1 1 2 7 M3 5v6h6 M12 7v5l3 2',
 sliders:'M3 7h3m5 0h10M3 17h10m5 0h3 M11 7a2.5 2.5 0 1 1-5 0 2.5 2.5 0 0 1 5 0 M18 17a2.5 2.5 0 1 1-5 0 2.5 2.5 0 0 1 5 0',
 down:'m6 9 6 6 6-6',arrow:'M3 12h17m-6-6 6 6-6 6',type:'M4 7V4h16v3 M12 4v16m-4 0h8',
 power:'M12 2v10 M6 5a9 9 0 1 0 12 0',trash:'M3 6h18 M6 6l1 15h10l1-15 M9 6V3h6v3m-5 4v7m4-7v7',
 search:'M18 10a8 8 0 1 1-16 0 8 8 0 0 1 16 0 M16 16l6 6',
 refresh:'M20 10a8 8 0 0 0-14-4L3 9m0-5v5h5m-4 5a8 8 0 0 0 14 4l3-3m0 5v-5h-5',
 keyboard:'M2 5h20v14H2z M6 9h.1m3.9 0h.1m3.9 0h.1m3.9 0h.1M6 12h.1m3.9 0h.1m3.9 0h.1m3.9 0h.1M8 15h8',
 chip:'M5 5h14v14H5z M9 9h6v6H9z M9 2v3m6-3v3M9 19v3m6-3v3M2 9h3m-3 6h3m14-6h3m-3 6h3',
 download:'M12 2v13m-5-5 5 5 5-5 M4 16v5h16v-5',stop:'M6 6h12v12H6z',
 copy:'M9 9h12v12H9z M5 16H3V3h13v2',wave:'M3 10v4m4-8v12m5-15v18m5-15v12m4-8v4'
}
function svg(key){
 const s=document.createElementNS('http://www.w3.org/2000/svg','svg')
 for(const [k,v] of Object.entries({viewBox:'0 0 24 24',fill:'none',stroke:'currentColor','stroke-width':'1.8','stroke-linejoin':'round','stroke-linecap':'round','aria-hidden':'true'}))s.setAttribute(k,v)
 const p=document.createElementNS(s.namespaceURI,'path');p.setAttribute('d',icons[key]);s.append(p);return s
}
document.querySelectorAll('i[data-i]').forEach(x=>x.replaceWith(svg(x.dataset.i)))
const token=location.hash.slice(1)||sessionStorage.getItem('taleklar')
if(token)sessionStorage.setItem('taleklar',token)
history.replaceState(null,'',location.pathname)
const modes={raw:['Ordret','Behold talemotorens udskrift.'],clean:['Renskrevet','Fjern fyldlyde og ret tegnsætning.'],compact:['Kompakt','Behold de centrale sætninger.'],short:['Resumé','Tag kun det vigtigste med.']}
const models={base:['Base','60 MB','Mindst plads. Velegnet til hurtige forsøg.'],small:['Small','190 MB','Anbefalet til hverdagsbrug.'],turbo:['Turbo','574 MB','Større model til mere krævende optagelser.'],ai:['Qwen 3 · 1,7B','1,14 GB','Valgfri sprogmodel og llama.cpp.']}
let s,c,items=[],last=null,page='home',active={},limit=20,priorRev=-1,previousConfig='',lastModelView='',messageTimer,exit=false,saving=false
function toast(msg){$('toast').hidden=false;$('toast').textContent=msg;clearTimeout(messageTimer);messageTimer=setTimeout(()=>$('toast').hidden=true,4100)}
async function api(name,body={}){
 const r=await fetch('/api/'+name,{method:'POST',headers:{'X-Taleklar':token||'','Content-Type':'application/json'},body:JSON.stringify(body)})
 if(!r.ok)throw Error(r.status===403?'Åbn Taleklar igen for at få adgang.':(await r.text()).trim())
 return r.json()
}
function button(cls,text,on,icon){
 const b=node('button',cls,text)
 if(icon)b.prepend(svg(icon))
 b.onclick=on
 return b
}
function showPage(name){
 page=name
 for(const n of ['home','settings','history'])$(n).hidden=n!==name
 document.querySelectorAll('nav button').forEach(n=>n.classList.toggle('selected',n.dataset.page===name))
 if(name==='history')showList()
 window.scrollTo(0,0)
}
document.querySelectorAll('[data-page]').forEach(b=>b.onclick=()=>showPage(b.dataset.page))
function addOption(id,val,name){$(id).append(new Option(name||val,val))}
addOption('key','Space','Mellemrum')
for(const key of [...'ABCDEFGHIJKLMNOPQRSTUVWXYZ',...Array.from({length:12},(_,i)=>'F'+(i+1))])addOption('key',key)
for(const [k,[name,desc]] of Object.entries(modes)){
 const b=button('mode','',()=>update({Mode:k,Save:[...new Set([...c.Save,k])]}))
 b.id='mode-'+k
 const t=node('span','',name);t.append(node('small','',desc));b.append(node('span','radio'),t);$('options').append(b)
 const label=node('label','toggle');const box=node('input');box.type='checkbox';box.id='save-'+k
 box.onchange=()=>update({Save:Object.keys(modes).filter(x=>$('save-'+x).checked)})
 label.append(box,name);$('saves').append(label)
}
for(let i=0;i<49;i++){
 const bar=node('b'),x=(i-24)/24
 const h=(.13+.87*Math.pow(Math.cos(x*1.55),2))*(.36+.64*Math.pow(Math.cos(i*1.76+.25),2))*(.7+.3*Math.cos(i*.51))
 bar.style.setProperty('--a',.42+.58*(1-x*x));bar.style.setProperty('--h',Math.max(4,100*h)+'px');bar.style.setProperty('--delay',-i*.11+'s')
 $('wave').append(bar)
}
async function loadDevices(){
 const before=c?.Mic
 $('mic').replaceChildren()
 try{for(const d of await api('devices'))addOption('mic',d.ID,d.Name)}catch(e){toast(e.message)}
 if(!before)return
 if(![...$('mic').options].some(o=>o.value===before))addOption('mic',before,'Mikrofonen er ikke tilsluttet')
 $('mic').value=before
 $('device').textContent=$('mic').selectedOptions[0]?.textContent||'Mikrofon'
}
function fields(){
 c=s.Config;c.Save=c.Save||[]
 for(const [n,[title]] of Object.entries(modes)){
  const b=$('mode-'+n);b.classList.toggle('active',c.Mode===n);b.setAttribute('aria-pressed',String(c.Mode===n))
  $('save-'+n).checked=c.Save.includes(n)||c.Mode===n
  $('save-'+n).disabled=c.Mode===n
 }
 const cut=c.Hotkey.lastIndexOf('+')
 $('mod').value=c.Hotkey.slice(0,cut);$('key').value=c.Hotkey.slice(cut+1)
 $('lang').value=c.Language;$('mic').value=c.Mic;$('days').value=c.Days
 $('device').textContent=$('mic').selectedOptions[0]?.textContent||'Mikrofon'
 for(const [id,key] of Object.entries({hold:'Hold',paste:'AutoPaste',auto:'Autostart',ai:'AI'}))$(id).checked=c[key]
 $('prompt').value=c.Prompt;$('prompt').disabled=!c.AI
 $('source').textContent=$('lang').selectedOptions[0].textContent+'  ·  '+modes[c.Mode][0]
 $('modelTag').textContent='Whisper '+models[c.Model][0]
 $('keys').hidden=$('pasteRow').hidden=s.Platform==='Wayland'
 $('holdRow').hidden=s.Platform!=='Windows'
 $('use').textContent=s.Platform==='Wayland'?'Brug den systemgenvej, der er beskrevet øverst.':(c.Hold?'Hold ':'Tryk på ')+c.Hotkey.replace('Space','Mellemrum')+(c.Hold?' nede i et tekstfelt, og slip for at afslutte.':' i et tekstfelt. Tal, og tryk igen for at stoppe.')
 $('version').textContent='Taleklar '+s.Version+'  ·  '+s.Platform
}
async function update(patch){
 if(saving||!c)return
 if('Days' in patch && items.length && patch.Days>=0 && (c.Days<0||patch.Days<c.Days)&&!confirm('Ældre indtalinger slettes nu. Vil du fortsætte?')){fields();return}
 saving=true
 $('saved').textContent='Gemmer …'
 try{const cfg={...c,...patch};await api('config',{Config:cfg});s.Config=cfg;previousConfig='';fields();$('saved').textContent='Gemt lokalt'}
 catch(e){toast(e.message);fields();$('saved').textContent='Ændring ikke gemt'}
 finally{saving=false;refresh()}
}
for(const [id,key] of Object.entries({mic:'Mic',lang:'Language',days:'Days',prompt:'Prompt',hold:'Hold',paste:'AutoPaste',auto:'Autostart',ai:'AI'})){
 $(id).onchange=e=>update({[key]:e.target.type==='checkbox'?e.target.checked:id==='days'?+e.target.value:e.target.value})
}
$('mod').onchange=$('key').onchange=()=>update({Hotkey:$('mod').value+'+'+$('key').value})
$('refresh').onclick=loadDevices
async function act(op,Key){
 try{await api(op,{Key});if(op==='exit'){exit=true;document.querySelector('main').replaceChildren(node('h1','heading','Taleklar er lukket.'));document.querySelector('header').hidden=true;return}
 await refresh()
 }catch(e){toast(e.message)}
}
$('test').onclick=()=>act('test')
$('cancel').onclick=()=>act('cancel')
$('rec').onclick=()=>s.State!=='idle'?act('record'):s.Ready[c.Model]?act('record'):s.Download?act('cancelGet'):act('get',c.Model)
$('exit').onclick=()=>{if(confirm('Afslut Taleklar og stop genvejen? Du kan også bare lukke fanen.'))act('exit')}
$('clear').onclick=()=>{if(confirm('Slet alle dikteringer fra denne computer?'))act('delete','all')}
function modelList(){
 const sig=JSON.stringify([s.Ready,s.Download,s.Progress,c.Model])
 if(lastModelView===sig)return
 lastModelView=sig
 $('models').replaceChildren();$('aiModel').replaceChildren()
 $('ai').disabled=!s.Ready.ai
 for(const [k,[title,size,desc]] of Object.entries(models)){
  const box=node('div','model'),line=node('div','between'),left=node('div'),tools=node('div','line')
  left.append(node('strong','',title),node('small','',size+' · '+(s.Ready[k]?'På computeren':'Kan hentes')))
  if(c.Model===k)tools.append(node('span','active','Valgt'))
  if(s.Ready[k]){
   if(k!==c.Model&&k!=='ai')tools.append(button('plain','Vælg',()=>update({Model:k})))
   const del=button('icon','',()=>{if(confirm('Fjern '+title+' fra computeren? Dine tekster bevares.'))act('forget',k)},'trash')
   del.ariaLabel=del.title='Fjern '+title;tools.append(del)
  }else if(s.Download===k){tools.append(button('plain','Stop · '+s.Progress+' %',()=>act('cancelGet')))}
  else{
   const get=button('plain','Hent',()=>act('get',k),'download')
   get.disabled=!!s.Download;tools.append(get)
  }
  line.append(left,tools);box.append(line,node('small','',desc))
  if(s.Download===k){const p=node('progress');p.value=s.Progress;p.max=100;box.append(p)}
  $(k==='ai'?'aiModel':'models').append(box)
 }
}
function draw(){
 const ready=s.Ready[c.Model],busy=s.State==='working',recording=s.State==='recording',testing=s.State==='test',loading=!ready&&!!s.Download
 const time=new Date(Math.max(0,Date.now()-s.Since)).toISOString().slice(14,19)
 $('warn').textContent=s.Warning;$('warn').hidden=!s.Warning
 $('test').textContent=testing?'Stop test · '+time:'Test mikrofon'
 $('test').disabled=busy||recording
 $('testInfo').textContent=testing?'Tal nu, og hold øje med måleren.':s.Message.includes('ikrofon')||s.Message.includes('signal')?s.Message:'Testen varer op til 12 sekunder. Lyden gemmes ikke.'
 $('meter').value=s.Level
 $('rec').disabled=busy
 $('rec').classList.toggle('stop',recording||testing)
 $('wave').classList.toggle('pulse',busy||loading)
 if(recording||testing){
   for(const b of $('wave').children)b.style.height=(4+s.Level*(.2+.8*Math.random()))+'px'
 }else if($('wave').firstChild.style.height){for(const b of $('wave').children)b.style.removeProperty('height')}
 $('cancel').hidden=!busy&&!recording
 $('progress').hidden=!loading;$('progress').value=s.Progress
 let title='Klar til at lytte',hint='',label='Start diktering',icon='mic'
 if(recording||testing){title=(testing?'Mikrofontest':'Optager')+' · '+time;hint='Lyden behandles på din computer.';label=testing?'Stop test':'Stop og skriv';icon='stop'}
 else if(busy){title='Skriver din tekst …';hint='Taleklar arbejder lokalt.';label='Behandler';icon='wave'}
 else if(loading){title='Henter '+models[s.Download][0]+' · '+s.Progress+' %';hint='Vent, mens filen hentes og kontrolleres.';label='Stop hentning';icon='stop'}
 else if(!ready){title='Hent din talemodel';hint='Du skal kun hente modellen én gang. Derefter kan du diktere offline.';label='Hent '+models[c.Model][0]+' · '+models[c.Model][1];icon='download'}
 else if(s.Platform==='Wayland'||s.Warning){hint='Diktér her, eller brug en genvej i systemet.'}
 $('headline').textContent=title
 if(hint)$('hint').textContent=hint
 else{
  const keys=c.Hotkey.replace('Space','Mellemrum').split('+').map(k=>node('kbd','',k))
  $('hint').replaceChildren(c.Hold?'Hold ':'Tryk ',keys[0],' + ',keys[1],' + ',keys[2],c.Hold?' nede i et tekstfelt':' i et tekstfelt')
 }
 if($('rec').textContent!==label)$('rec').replaceChildren(svg(icon),label)
 $('message').textContent=s.Message
 modelList()
}
function empty(header,body){
 const box=node('div','empty'),text=node('div');text.append(node('strong','',header),node('p','',body));box.append(svg('wave'),text);return box
}
function result(r){
 const box=node('article','result'),bar=node('div','between'),tabs=node('div','tabs'),meta=node('div','between meta'),content=node('div','text')
 const all=Object.keys(modes).filter(k=>r.Texts[k])
 function select(k){active[r.ID]=k;content.textContent=r.Texts[k];[...tabs.children].forEach((b,i)=>{b.classList.toggle('active',k===all[i]);b.setAttribute('aria-pressed',String(k===all[i]))})}
 for(const k of all)tabs.append(button('',modes[k][0],()=>select(k)))
 select(active[r.ID]||r.Mode)
 const copy=button('plain','Kopiér',async()=>{
  try{await navigator.clipboard.writeText(content.textContent);toast('Teksten er kopieret.')}
  catch{const selection=getSelection();selection.selectAllChildren(content);toast('Tryk Ctrl+C for at kopiere.')}
 },'copy')
 bar.append(tabs,copy)
 const date=new Intl.DateTimeFormat('da-DK',{dateStyle:'medium',timeStyle:'short'}).format(r.When)
 const del=button('icon','',()=>{if(confirm('Slet denne diktering og alle dens versioner?'))act('delete',r.ID)},'trash')
 del.ariaLabel=del.title='Slet diktering'
 meta.append(node('span','',date+' · '+r.Seconds+' sek.'+(r.AI?' · Med AI':'')+(c.Days===0?' · Ikke gemt':'')),del)
 box.append(bar,content,meta)
 return box
}
function showList(){
 const q=$('find').value.trim().toLocaleLowerCase('da-DK')
 const found=items.filter(r=>Object.values(r.Texts).some(t=>t.toLocaleLowerCase('da-DK').includes(q)))
 $('clear').disabled=!items.length
 $('list').replaceChildren(...found.slice(0,limit).map(result))
 if(!found.length)$('list').append(empty(q?'Ingen resultater':'Historikken er tom',q?'Prøv et andet søgeord.':c.Days===0?'Du har slået historikken fra.':'Dine gemte versioner vises her.'))
 $('more').hidden=found.length<=limit
}
$('find').oninput=()=>{limit=20;showList()}
$('more').onclick=()=>{limit+=20;showList()}
let timer,running=false,immediate=false
async function refresh(){
 if(exit)return
 if(running){immediate=true;return}
 running=true;clearTimeout(timer)
 try{
  const state=await api('status')
  if(saving)return
  const init=!s,prev=s?.Message
  s=state
  if(previousConfig!==JSON.stringify(s.Config)){
   previousConfig=JSON.stringify(s.Config);fields()
  }
  if(init)await loadDevices()
  if(s.Revision!==priorRev){
   const data=await api('history');items=data.items||[];last=data.last||items[0];priorRev=s.Revision
   $('recent').replaceChildren(last?result(last):empty('Ingen dikteringer endnu','Her kan du skifte mellem tekstversioner og kopiere den, du vil bruge.'))
   showList()
  }
  if(prev!==s.Message&&s.Message&&page!=='home')toast(s.Message)
  draw()
 }catch(e){$('warn').hidden=false;$('warn').textContent='Ingen forbindelse. Åbn Taleklar igen.'}
 finally{
  running=false
  const delay=immediate?10:document.hidden?4000:['recording','test'].includes(s?.State)?110:s?.Download||s?.State==='working'?450:1800
  immediate=false;timer=setTimeout(refresh,delay)
 }
}
document.onvisibilitychange=()=>{if(!document.hidden)refresh()}
refresh()
