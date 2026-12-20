// Run the actual shortcut panel against local stand-ins for its DOM and API.
import { readFileSync } from 'node:fs'
import { runInNewContext } from 'node:vm'
import assert from 'node:assert/strict'
const code=readFileSync(new URL('../ui/app.js',import.meta.url),'utf8')
const panel=code.slice(code.indexOf('const keyNames='),code.indexOf('for(const [k,[name,desc]]'))
const html=readFileSync(new URL('../ui/index.html',import.meta.url),'utf8')
const fields={},events={},calls=[]
const $=id=>{
 assert.ok(html.includes('id="'+id+'"'),id)
 return fields[id]??={classList:{add(){},remove(){}},focus(){},blur(){this.onblur?.()},click(){return this.onclick()}}
}
const c={Hotkey:'Ctrl+Alt+K'}
runInNewContext(panel,{$,c,api:async(n,{Key})=>{assert.equal(n,'keyCapture');calls.push(Key)},update:async p=>{Object.assign(c,p)},window:{addEventListener:(n,fn)=>{events[n]=fn}},setTimeout:()=>0,clearTimeout(){}})
const fire=(name,e)=>events[name]({preventDefault(){},stopPropagation(){},...e})
for(const [first,expected] of [
 [{key:'a',code:'KeyA'},'A'],[{key:' ',code:'Space'},'Space'],[{key:'å',code:'BracketLeft'},'Å'],
 [{key:'9',code:'Digit9'},'9'],[{key:'9',code:'Numpad9'},'Numpad9'],[{key:'F8',code:'F8'},'F8'],
 [{key:')',keyCode:57,ctrlKey:true,shiftKey:true},'Ctrl+Shift+9'],[{key:'Control',code:'ControlRight',location:2,ctrlKey:true},'RightCtrl'],
 [{key:'Shift',code:'ShiftLeft',shiftKey:true},'LeftShift'],[{button:3},'Mouse4'],[{button:1},'MiddleMouse'],[{button:4,altKey:true},'Alt+Mouse5']
]){
 const before=c.Hotkey
 $('captureKey').click()
 if(first.button)fire('mousedown',first)
 else {fire('keydown',first);fire('keyup',first)}
 assert.equal(c.Hotkey,before)
 assert.equal($('newKey').textContent,expected)
 await $('confirmKey').click()
 assert.equal(c.Hotkey,expected)
 assert.deepEqual(calls.splice(0),['start','end'])
}
$('captureKey').click()
fire('keydown',{key:'Control',code:'ControlLeft',ctrlKey:true})
fire('keydown',{key:'k',code:'KeyK',ctrlKey:true})
fire('keyup',{key:'Control',code:'ControlLeft'})
assert.equal($('newKey').textContent,'Ctrl+K')
$('cancelKey').click()
assert.equal(c.Hotkey,'Alt+Mouse5')
$('manual').value=' right ctrl '
$('saveKey').click()
await $('confirmKey').click()
assert.equal(c.Hotkey,'RightCtrl')
$('resetKey').click()
assert.equal(c.Hotkey,'Ctrl+Alt+K')
console.log('Single keys, mouse buttons, combinations, review, cancel and reset passed.')

$('bindingTarget').onchange({target:{value:'AskKey'}})
$('captureKey').click()
fire('keydown',{key:'F9',code:'F9'})
await $('confirmKey').click()
assert.equal(c.AskKey,'F9')
assert.equal(c.Hotkey,'Ctrl+Alt+K')
$('resetKey').click()
assert.equal(c.AskKey,'Ctrl+Alt+J')
console.log('Independent Ask AI shortcut passed.')
