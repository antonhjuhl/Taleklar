// Create a pacman package from either supported build host.
import {readFileSync,writeFileSync} from 'node:fs'
import {createHash} from 'node:crypto'
import {gzipSync,zstdCompressSync} from 'node:zlib'
const [bin,out]=process.argv.slice(2)
const binary=readFileSync(bin),icon=readFileSync('ui/icon.svg')
if(binary.readUInt32LE()!==0x464c457f||binary.readUInt16LE(18)!==62)throw Error('Missing amd64 ELF')
function tar(files){
 const blocks=[]
 for(const [name,src,mode=0o644] of files){
  const data=Buffer.from(src),h=Buffer.alloc(512)
  const oct=(v,len)=>v.toString(8).padStart(len-1,'0')+'\0'
  h.write(name);h.write(oct(mode,8),100);h.write(oct(0,8),108);h.write(oct(0,8),116)
  h.write(oct(data.length,12),124);h.write(oct(timestamp,12),136);h.write(name.endsWith('/')?'        5':'        0',148)
  h.write('ustar\0'+'00',257);h.write('root',265);h.write('root',297)
  h.write(oct(h.reduce((a,b)=>a+b,0),7)+' ',148)
  blocks.push(h,data,Buffer.alloc((512-data.length%512)%512))
 }
 blocks.push(Buffer.alloc(1024));return Buffer.concat(blocks)
}

const timestamp=Number(process.env.SOURCE_DATE_EPOCH)||Math.floor(Date.now()/1000)
const desktop='[Desktop Entry]\nType=Application\nName=Taleklar\nExec=/usr/bin/taleklar\nIcon=taleklar\nTerminal=false\nCategories=AudioVideo;Audio;Utility;\nComment=Dictate, edit and summarize offline\n'
const licenses=['go','desktop','whisper','model','llama','qwen','runtime'].map(k=>k+'\n'+readFileSync('build/'+k+'-LICENSE.txt','utf8')).join('\n\n')
const payload=[
 ['usr/bin/taleklar',binary,0o755],
 ['usr/share/applications/taleklar.desktop',desktop],
 ['usr/share/icons/hicolor/scalable/apps/taleklar.svg',icon],
 ['usr/share/doc/taleklar/README.md',readFileSync('README.md')],
 ['usr/share/licenses/taleklar/LICENSES.txt',licenses]
]
const dirs=new Set()
for(const [path] of payload){
 const parts=path.split('/')
 while(parts.pop() && parts.length) dirs.add(parts.join('/')+'/')
}
const size=payload.reduce((s,[,data])=>s+Buffer.byteLength(data),0)
const deps=['glibc','gcc-libs','gtk3','webkit2gtk-4.1','libpulse','libnotify','wl-clipboard','xclip','xdotool','xbindkeys']
const info=['pkgname = taleklar','pkgbase = taleklar','pkgver = 0.3.1-1',
 'pkgdesc = Offline desktop dictation, editing and summaries for CachyOS (x86-64-v3)',
 'url = https://github.com/antonhjuhl/Taleklar','builddate = '+timestamp,
 'packager = Taleklar project','size = '+size,'arch = x86_64','license = custom',
 ...deps.map(name=>'depend = '+name),''].join('\n')
const entries=[['.PKGINFO',info],...[...dirs].sort().map(d=>[d,'',0o755]),...payload]
const tree=entries.map(([path,src,mode=0o644])=>{
 const props=' uid=0 gid=0 mode='+mode.toString(8)+' time='+timestamp+'.0'
 if(path.endsWith('/'))return './'+path.slice(0,-1)+' type=dir'+props
 return './'+path+' type=file'+props+' size='+Buffer.byteLength(src)+' sha256digest='+createHash('sha256').update(src).digest('hex')
})
entries.splice(1,0,['.MTREE',gzipSync('#mtree\n'+tree.join('\n')+'\n')])
writeFileSync(out,zstdCompressSync(tar(entries)))
