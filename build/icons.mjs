// Build a small multiresolution Windows icon in the same colors as ui/icon.svg.
import {writeFileSync} from "node:fs"
const sizes=[16,24,32,48,64]
const head=Buffer.alloc(6+16*sizes.length)
head.writeUInt16LE(1,2);head.writeUInt16LE(sizes.length,4)
let pos=head.length
const blocks=sizes.map((n,i)=>{
 const b=Buffer.alloc(40+4*n*n+4*n*Math.ceil(n/32)),idx=6+i*16
 b.writeUInt32LE(40);b.writeUInt32LE(n,4);b.writeUInt32LE(n*2,8);b.writeUInt16LE(1,12);b.writeUInt16LE(32,14)
 b.writeUInt32LE(n*n*4,20)
 head[idx]=head[idx+1]=n;head.writeUInt16LE(1,idx+4);head.writeUInt16LE(32,idx+6)
 head.writeUInt32LE(b.length,idx+8);head.writeUInt32LE(pos,idx+12);pos+=b.length
 for(let y=0;y<n;y++)for(let x=0;x<n;x++){
  const rgb=[0,0,0];let alpha=0
  for(let q=0;q<16;q++){
   const a=(x+(q%4+.5)/4)*64/n-32,z=(y+(Math.floor(q/4)+.5)/4)*64/n-32
   if(Math.hypot(Math.max(0,Math.abs(a)-14),Math.max(0,Math.abs(z)-14))>18)continue
   const c=[4,11,19,12,5].some((h,j)=>Math.hypot(a-(j-2)*9.4,Math.max(0,Math.abs(z)-h))<2.8)?[145,255,220]:[53,63,19]
   alpha++;for(let t=0;t<3;t++)rgb[t]+=c[t]
  }
  const p=40+4*((n-y-1)*n+x)
  for(let t=0;t<3;t++)b[p+t]=Math.round(rgb[t]/Math.max(1,alpha))
  b[p+3]=Math.round(alpha*255/16)
 }
 return b
})
writeFileSync('bundle/app.ico',Buffer.concat([head,...blocks]))
