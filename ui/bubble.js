const token=location.hash.slice(1)
history.replaceState(null,'',location.pathname)
const post=async(name,Key)=>(await fetch('/api/'+name,{method:'POST',headers:{'X-Taleklar':token,'Content-Type':'application/json'},body:JSON.stringify({Key})})).json()
const buttons=document.querySelectorAll('button')
for(const b of buttons)b.onclick=()=>post('mode',b.dataset.mode).catch(()=>{})
const tick=async()=>{
 try{
 const s=await post('status')
 document.documentElement.dataset.palette=s.Config.Theme==='system'?(matchMedia('(prefers-color-scheme: dark)').matches?'midnight':'forest'):s.Config.Theme
 document.querySelector('#stage').textContent=s.Stage||(s.AskActive?'Listening':'Recording')
 if(s.State==='recording')document.querySelector('#clock').textContent=new Date(Math.max(0,Date.now()-s.Since)).toISOString().slice(14,19)
 const meter=document.querySelector('#level')
 meter.value=s.Level
 meter.classList.toggle('processing',s.State==='working')
 const label=document.querySelector('#askLine')
 label.hidden=!s.AskActive;label.textContent=s.AskWeb?'Ask AI · Web search':'Ask AI · Local conversation'
 for(const b of buttons){b.hidden=s.AskActive;b.disabled=s.State!=='recording';b.classList.toggle('active',b.dataset.mode===s.CurrentMode)}
 }finally{setTimeout(tick,120)}
}
tick()
