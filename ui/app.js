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
const modes={raw:['Original','Keep the speech model’s wording.'],clean:['Clean','Remove filler sounds and tidy punctuation.'],compact:['Compact','Shorten the message and keep the details.'],short:['Summary','Keep key points, tasks and deadlines.']}
const models={base:['Base','60 MB','The smallest download. Best for quick tests.'],small:['Small','190 MB','Recommended for everyday dictation.'],turbo:['Turbo','574 MB','A larger model for demanding recordings.'],ai:['Qwen 3 · 1.7B','1.11 GB + runtime','Lightweight editing and concise rewrites.'],deep:['Qwen 3 · 4B Instruct','2.50 GB + runtime','More detailed summaries. Uses more memory.']}
const writers=['ai','deep','editor','pro'],engines=['cuda','cudawrite','vulkan']
Object.assign(models,{
 editor:['Qwen 3.5 · 4B','2.74 GB','Contextual edits and structured notes.'],
 pro:['Qwen 3.5 · 9B','5.68 GB','For complex dictation. With low NVIDIA memory, uses 4B if installed.'],
 cuda:['NVIDIA speech','736 MB','Whisper with CUDA for compatible NVIDIA GPUs.'],
 cudawrite:['NVIDIA writing','408 MB','Accelerate local writing. Install NVIDIA speech first.'],
 vulkan:['Vulkan writing','31 MB','Optional alternative for a compatible graphics card.']
})
const themeMedia=matchMedia('(prefers-color-scheme: dark)')
function theme(choice){
 document.documentElement.dataset.palette=choice==='system'?(themeMedia.matches?'midnight':'forest'):choice
 if(typeof window.taleklarTheme==='function')window.taleklarTheme(document.documentElement.dataset.palette)
 document.querySelectorAll('#themes button').forEach(b=>b.setAttribute('aria-pressed',String(choice===b.dataset.theme)))
}
document.querySelectorAll('#themes button').forEach(b=>b.onclick=()=>update({Theme:b.dataset.theme}))
themeMedia.addEventListener('change',()=>theme(c?.Theme||'system'))
theme('system')
$('license').onclick=async()=>{$('terms').textContent=await (await fetch('/licenses')).text();$('legal').showModal()}
$('done').onclick=()=>$('legal').close()
let s,c,items=[],last=null,page='home',active={},limit=20,priorRev=-1,previousConfig='',lastModelView='',messageTimer,exit=false,saving=false
function toast(msg){$('toast').hidden=false;$('toast').textContent=msg;clearTimeout(messageTimer);messageTimer=setTimeout(()=>$('toast').hidden=true,4100)}
async function api(name,body={}){
 const r=await fetch('/api/'+name,{method:'POST',headers:{'X-Taleklar':token||'','Content-Type':'application/json'},body:JSON.stringify(body)})
 if(!r.ok)throw Error(r.status===403?'Reopen Taleklar to reconnect.':(await r.text()).trim())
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
function manualShortcut(){
 const map={control:'Ctrl',ctrl:'Ctrl',alt:'Alt',shift:'Shift',win:'Win',super:'Win',meta:'Win',space:'Space',return:'Enter',esc:'Escape',del:'Delete',up:'ArrowUp',left:'ArrowLeft',right:'ArrowRight',down:'ArrowDown',pageup:'PageUp',pagedown:'PageDown',scrolllock:'ScrollLock',capslock:'CapsLock'}
 let input=$('manual').value.trim().split(/\s*\+\s*/).map(s=>s.toLowerCase())
 let combo=input.map(k=>map[k]||(k.startsWith('numpad')?'Numpad'+k.slice(6):k.slice(0,1).toUpperCase()+k.slice(1))).join('+')
 if(combo)update({Hotkey:combo})
}
$('saveKey').onclick=manualShortcut
$('manual').onkeydown=e=>{if(e.key==='Enter'){e.preventDefault();manualShortcut()}}
let keyCapture=false
const keyIntro=$('keyHelp').textContent
function endKeyCapture(){
 keyCapture=false;$('captureKey').classList.remove('recording')
 $('combination').textContent=c?.Hotkey||'Record shortcut'
 $('keyHelp').classList.remove('error');$('keyHelp').textContent=keyIntro
}
$('captureKey').onclick=()=>{
 if(keyCapture){endKeyCapture();return}
 keyCapture=true;$('combination').textContent='Press your shortcut…'
 $('captureKey').classList.add('recording')
 $('keyHelp').textContent='Hold modifiers, then press a key. Press Esc to cancel.'
}
$('captureKey').onblur=endKeyCapture
$('resetKey').onclick=()=>update({Hotkey:'Ctrl+Alt+K'})
window.addEventListener('keydown',e=>{
 if(!keyCapture)return
 e.preventDefault();e.stopPropagation()
 if(e.repeat)return
 if(e.key==='Escape'){endKeyCapture();return}
 if(['Alt','Shift','Meta','Control','AltGraph'].includes(e.key)||[16,17,18,91,92,225].includes(e.keyCode))return
 const mods=[e.ctrlKey?'Ctrl':'',e.altKey?'Alt':'',e.shiftKey?'Shift':'',e.metaKey?'Win':''].filter(Boolean)
 const legacy=(e.keyCode>=48&&e.keyCode<=57)||(e.keyCode>=65&&e.keyCode<=90)?String.fromCharCode(e.keyCode):''
 let physical=(e.code&&e.code!=='Unidentified'?e.code:'')||legacy||({32:'Space',9:'Tab',13:'Enter',45:'Insert',46:'Delete',8:'Backspace'})[e.keyCode]||(e.keyCode>=112&&e.keyCode<=135?'F'+(e.keyCode-111):'')||(/^[a-z0-9]$/i.test(e.key)?e.key.toUpperCase():e.key)
 let key=physical.replace(/^Key([A-Z])$/,'$1').replace(/^Digit([0-9])$/,'$1')
 if((!mods.length&&!/^(F([1-9]|1\d|2[0-4])|CapsLock|Pause|ScrollLock)$/.test(key))||!key){
 $('keyHelp').textContent='Use a modifier such as Ctrl with this key, or press a function key.';$('keyHelp').classList.add('error');return}
 const combo=mods.concat(key).join('+')
 endKeyCapture();update({Hotkey:combo})
},true)
for(const [k,[name,desc]] of Object.entries(modes)){
 const b=button('mode','',()=>s.State==='recording'?act('mode',k):update({Mode:k}))
 b.id='mode-'+k
 const t=node('span','',name);t.append(node('small','',desc));b.append(node('span','radio'),t);$('options').append(b)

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
 if(![...$('mic').options].some(o=>o.value===before))addOption('mic',before,'Microphone disconnected')
 $('mic').value=before
 $('device').textContent=$('mic').selectedOptions[0]?.textContent||'Microphone'
}
function fields(){
 c=s.Config;theme(c.Theme)
 for(const [n,[title]] of Object.entries(modes)){
  const b=$('mode-'+n);b.classList.toggle('active',c.Mode===n);b.setAttribute('aria-pressed',String(c.Mode===n))
 }
 if(!keyCapture)$('combination').textContent=c.Hotkey
 $('manual').value=c.Hotkey
 $('vocabulary').value=c.Vocabulary||''
 $('gpuHelp').textContent=s.Platform==='Windows'?'Optional. NVIDIA engines use your GPU when memory is available. If it is busy, Taleklar can use the CPU.':'Optional. Speed up editing with a compatible Vulkan driver.'
 $('lang').value=c.Language;$('mic').value=c.Mic;$('days').value=c.Days
 $('device').textContent=$('mic').selectedOptions[0]?.textContent||'Microphone'
 for(const [id,key] of Object.entries({hold:'Hold',paste:'AutoPaste',auto:'Autostart'}))$(id).checked=c[key]
 $('prompt').value=c.Prompt;$('prompt').disabled=c.Editing==='local'&&c.Summary==='local'
 $('source').textContent=$('lang').selectedOptions[0].textContent+'  ·  '+modes[c.Mode][0]
 $('modelTag').textContent='Whisper '+models[c.Model][0]
 $('keys').hidden=$('pasteRow').hidden=s.Platform==='Wayland'
 $('holdRow').hidden=s.Platform!=='Windows'
 $('use').textContent=s.Platform==='Wayland'?'Assign the desktop shortcut shown at the top.':(c.Hold?'Hold ':'Press ')+c.Hotkey+(c.Hold?' in any text field, then release to finish.':' in a text field. Speak, then press again to finish.')
 $('version').textContent='Taleklar '+s.Version+'  ·  '+s.Platform
}
async function update(patch){
 if(saving||!c)return
 if('Days' in patch && items.length && patch.Days>=0 && (c.Days<0||patch.Days<c.Days)&&!confirm('This will delete older dictations now. Continue?')){fields();return}
 saving=true
 $('saved').textContent='Saving…'
 try{const cfg={...c,...patch};await api('config',{Config:cfg});s.Config=cfg;previousConfig='';fields();$('saved').textContent='Saved on this device'}
 catch(e){toast(e.message);fields();$('saved').textContent='Change not saved'}
 finally{saving=false;refresh()}
}
for(const [id,key] of Object.entries({mic:'Mic',lang:'Language',days:'Days',prompt:'Prompt',vocabulary:'Vocabulary',editing:'Editing',summary:'Summary',hold:'Hold',paste:'AutoPaste',auto:'Autostart'})){
 $(id).onchange=e=>update({[key]:e.target.type==='checkbox'?e.target.checked:id==='days'?+e.target.value:e.target.value})
}

$('refresh').onclick=loadDevices
async function act(op,Key){
 try{await api(op,{Key});if(op==='exit'){exit=true;document.querySelector('main').replaceChildren(node('h1','heading','Taleklar has closed.'));document.querySelector('header').hidden=true;return}
 await refresh()
 }catch(e){toast(e.message)}
}
$('test').onclick=()=>act('test')
$('cancel').onclick=()=>act('cancel')
$('rec').onclick=()=>s.State!=='idle'?act('record'):s.Ready[c.Model]?act('record'):s.Download?act('cancelGet'):act('get',c.Model)
$('exit').onclick=()=>{if(confirm('Quit Taleklar and disable the shortcut? Close the window instead to keep dictating.'))act('exit')}
$('clear').onclick=()=>{if(confirm('Delete all dictations on this computer?'))act('delete','all')}
function modelList(){
 const sig=JSON.stringify([s.Ready,s.Download,s.Progress,c.Model,c.Editing,c.Summary])
 if(lastModelView===sig)return
 lastModelView=sig
 $('engines').replaceChildren();$('models').replaceChildren();$('aiModel').replaceChildren()
 for(const [id,val] of [['editing',c.Editing],['summary',c.Summary]]){
  const box=$(id);box.replaceChildren(new Option('Local rules · instant','local'))
  for(const key of writers){
   const opt=new Option(models[key][0]+(s.Ready[key]?'':' · download below'),key)
   opt.disabled=!s.Ready[key];box.append(opt)
  }
  box.value=val
 }
 for(const [k,[title,size,desc]] of Object.entries(models)){
  if(engines.includes(k)&&!(k in s.Ready))continue
  const box=node('div','model'),line=node('div','between'),left=node('div'),tools=node('div','line')
  left.append(node('strong','',title),node('small','',size+' · '+(s.Ready[k]?'Installed':'Available')))
  if(c.Model===k)tools.append(node('span','active','Selected'))
  if(s.Ready[k]){
   if(k!==c.Model&&!writers.includes(k)&&!engines.includes(k))tools.append(button('plain','Use',()=>update({Model:k})))
   const del=button('icon','',()=>{if(confirm('Remove '+title+' from this computer? Your history will be kept.'))act('forget',k)},'trash')
   del.ariaLabel=del.title='Remove '+title;tools.append(del)
  }else if(s.Download===k){tools.append(button('plain','Stop · '+s.Progress+' %',()=>act('cancelGet')))}
  else{
   const get=button('plain','Download',()=>act('get',k),'download')
   get.disabled=!!s.Download||k==='cudawrite'&&!s.Ready.cuda;tools.append(get)
  }
  line.append(left,tools);box.append(line,node('small','',desc))
  if(s.Download===k){const p=node('progress');p.value=s.Progress;p.max=100;box.append(p)}
  $(engines.includes(k)?'engines':writers.includes(k)?'aiModel':'models').append(box)
 }
}
function draw(){
 const ready=s.Ready[c.Model],busy=s.State==='working',recording=s.State==='recording',testing=s.State==='test',loading=!ready&&!!s.Download
 const time=new Date(Math.max(0,Date.now()-s.Since)).toISOString().slice(14,19)
 $('warn').textContent=s.Warning;$('warn').hidden=!s.Warning
 const localMode=s.CurrentMode||c.Mode
 for(const n of Object.keys(modes)){
 const btn=$('mode-'+n);btn.classList.toggle('active',n===localMode);btn.setAttribute('aria-pressed',String(n===localMode));btn.disabled=busy||testing
 }
 $('source').textContent=$('lang').selectedOptions[0].textContent+'  ·  '+modes[localMode][0]
 $('latency').hidden=!s.Elapsed||s.State!=='idle'
 $('latency').textContent=(s.Elapsed/1000).toFixed(1)+' s after stop'+(s.Engine?'  ·  '+s.Engine:'')
 $('test').textContent=testing?'Stop test · '+time:'Test microphone'
 $('test').disabled=busy||recording
 $('testInfo').textContent=testing?'Speak and watch the meter.':s.Message.includes('icrophone')||s.Message.includes('signal')?s.Message:'Up to 12 seconds. Audio is never saved.'
 $('meter').value=s.Level
 $('rec').disabled=busy
 $('rec').classList.toggle('stop',recording||testing)
 $('wave').classList.toggle('pulse',busy||loading)
 if(recording||testing){
   for(const b of $('wave').children)b.style.height=(4+s.Level*(.2+.8*Math.random()))+'px'
 }else if($('wave').firstChild.style.height){for(const b of $('wave').children)b.style.removeProperty('height')}
 $('cancel').hidden=!busy&&!recording
 $('progress').hidden=!loading;$('progress').value=s.Progress
 let title='Ready to listen',hint='',label='Start dictation',icon='mic'
 if(recording||testing){title=(testing?'Microphone test':'Recording')+' · '+time;hint='Audio is processed on your device.';label=testing?'Stop test':'Stop and transcribe';icon='stop'}
 else if(busy){title=(s.Stage||'Processing')+'…';hint=s.Stage==='Writing'?'Preparing '+modes[localMode][0]+' on your device.':'Recognizing speech on your device.';label='Working';icon='wave'}
 else if(loading){title='Downloading '+models[s.Download][0]+' · '+s.Progress+' %';hint='Verifying the download before use.';label='Cancel download';icon='stop'}
 else if(!ready){title='Get your speech model';hint='Download a model once. Dictate offline from then on.';label='Download '+models[c.Model][0]+' · '+models[c.Model][1];icon='download'}
 else if(s.Platform==='Wayland'||s.Warning){hint='Dictate here or use your desktop shortcut.'}
 $('headline').textContent=title
 if(hint)$('hint').textContent=hint
 else{
  const keys=c.Hotkey.split('+').map(k=>node('kbd','',k))
  $('hint').replaceChildren(c.Hold?'Hold ':'Press ',...keys.flatMap((k,i)=>i?[' + ',k]:[k]),' in a text field')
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
 const all=Object.keys(modes)
 const caption=node('small','origin')
 function select(k){active[r.ID]=k;content.textContent=r.Texts[k]||'No source text was saved for this version.';caption.replaceChildren()
 if(r.Rebuilt?.includes(k)){
  caption.textContent=k==='raw'?'Original transcript not retained. Showing the best saved text.':'Rebuilt from saved text.'
  if(k==='short'&&r.PreviousShort){const d=node('details');d.append(node('summary','','View earlier summary'),node('p','',r.PreviousShort));caption.append(d)}
 }else if(r.Engines?.[k])caption.textContent=models[r.Engines[k]][0]
 else if(k!=='raw')caption.textContent=r.AI&&!r.Engines?'Saved version':'Local rules'
 if(k!=='raw'&&!r.Rebuilt?.includes('raw')){
 const role=k==='short'?c.Summary:c.Editing,wait=s.Refining===r.ID&&s.RefineMode===k
 if(role!=='local'){
 const edit=button('link',wait?'Writing…':r.Engines?.[k]?'Rewrite':'Edit with '+models[role][0],()=>act('rewrite',r.ID+'/'+k))
 edit.disabled=wait||s.State!=='idle'
 caption.append(edit)
 if(!wait&&!r.Engines?.[k]&&r.Edition>=3&&r.Texts.raw.trim().split(/\s+/).length>=5&&k!==r.Mode&&s.State==='idle'&&s.Refining===''&&box.isConnected&&!r.attempted?.[k]){
 r.attempted??={};r.attempted[k]=true;act('rewrite',r.ID+'/'+k)
 }
 }
 }
 Array.from(tabs.children).forEach((b,i)=>{b.classList.toggle('active',k===all[i]);b.setAttribute('aria-pressed',String(k===all[i]))})}
 for(const k of all)tabs.append(button('',modes[k][0],()=>select(k)))
 select(active[r.ID]||(all.includes(r.Mode)?r.Mode:'raw'))
 const copy=button('plain','Copy',async()=>{
  try{await navigator.clipboard.writeText(content.textContent);toast('Copied to clipboard.')}
  catch{const selection=getSelection();selection.selectAllChildren(content);toast('Press Ctrl+C to copy.')}
 },'copy')
 bar.append(tabs,copy)
 const date=new Intl.DateTimeFormat('en-GB',{dateStyle:'medium',timeStyle:'short'}).format(r.When)
 const del=button('icon','',()=>{if(confirm('Delete this dictation and all four versions?'))act('delete',r.ID)},'trash')
 del.ariaLabel=del.title='Delete dictation'
 meta.append(node('span','',date+' · '+r.Seconds+' sec'+(c.Days===0?' · Not saved':'')),del)
 box.append(bar,content,caption,meta)
 return box
}
function showList(){
 const q=$('find').value.trim().toLocaleLowerCase('en-GB')
 const found=items.filter(r=>Object.values(r.Texts).some(t=>t.toLocaleLowerCase('en-GB').includes(q)))
 $('clear').disabled=!items.length
 $('list').replaceChildren(...found.slice(0,limit).map(result))
 if(!found.length)$('list').append(empty(q?'No results':'No saved dictations',q?'Try another search.':c.Days===0?'History is disabled.':'Saved versions will appear here.'))
 $('more').hidden=found.length<=limit
}
$('find').oninput=()=>{limit=20;showList()}
$('more').onclick=()=>{limit+=20;showList()}
let renderedInfo="",timer,running=false,immediate=false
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
  const marker=JSON.stringify([s.Revision,s.Refining,s.RefineMode,c.Editing,c.Summary,s.State==='idle'])
  if(marker!==renderedInfo){renderedInfo=marker
   const data=await api('history');items=data.items||[];last=data.last||items[0];priorRev=s.Revision
   $('recent').replaceChildren(last?result(last):empty('No dictations yet','Record something to compare all four versions and copy the one you need.'))
   showList()
  }
  if(prev!==s.Message&&s.Message&&page!=='home')toast(s.Message)
  draw()
 }catch(e){$('warn').hidden=false;$('warn').textContent='Disconnected. Reopen Taleklar.'}
 finally{
  running=false
  const delay=immediate?10:document.hidden?4000:['recording','test'].includes(s?.State)?110:s?.Download||s?.Refining||s?.State==='working'?450:1800
  immediate=false;timer=setTimeout(refresh,delay)
 }
}
document.onvisibilitychange=()=>{if(!document.hidden)refresh()}
refresh()
