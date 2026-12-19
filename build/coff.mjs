// Go's internal linker does not import absolute compiler metadata from cvtres.
import {readFileSync,writeFileSync} from "node:fs"
const path='app_windows_amd64.syso', b=readFileSync(path)
const syms=b.readUInt32LE(8), count=b.readUInt32LE(12)
let skip=0
while(b.readInt16LE(syms+18*skip+12)===-1)skip++
for(let i=0;i<b.readUInt16LE(2);i++){
 const off=20+i*40, r=b.readUInt32LE(off+24), n=b.readUInt16LE(off+32)
 if(b.toString("ascii",off,off+8)===".debug$S"){
  // The debug section of the resource object contains the developer's paths.
  const start=b.readUInt32LE(off+20), length=b.readUInt32LE(off+16)
  b.fill(0,start,start+length)
 }
 for(let j=0;j<n;j++){
  const p=r+10*j+4
  b.writeUInt32LE(b.readUInt32LE(p)-skip,p)
 }
}
b.writeUInt32LE(syms+18*skip,8)
b.writeUInt32LE(count-skip,12)
writeFileSync(path,b)
