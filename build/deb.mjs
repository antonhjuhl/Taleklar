// Minimal Debian ar archive with two standard POSIX tar.gz members.
import {readFileSync,writeFileSync} from 'node:fs'
import {gzipSync} from 'node:zlib'
const [bin,out,portable]=process.argv.slice(2)
const binary=readFileSync(bin),icon=readFileSync('ui/icon.svg')
if(binary.readUInt32LE()!==0x464c457f||binary.readUInt16LE(18)!==62)throw Error('Missing amd64 ELF')
function tar(files){
 const blocks=[]
 for(const [name,src,mode=0o644] of files){
  const data=Buffer.from(src),h=Buffer.alloc(512)
  const oct=(v,len)=>v.toString(8).padStart(len-1,'0')+'\0'
  h.write(name);h.write(oct(mode,8),100);h.write(oct(0,8),108);h.write(oct(0,8),116)
  h.write(oct(data.length,12),124);h.write(oct(0,12),136);h.write('        0',148)
  h.write('ustar\0'+'00',257);h.write('root',265);h.write('root',297)
  h.write(oct(h.reduce((a,b)=>a+b,0),7)+' ',148)
  blocks.push(h,data,Buffer.alloc((512-data.length%512)%512))
 }
 blocks.push(Buffer.alloc(1024));return gzipSync(Buffer.concat(blocks),{level:9})
}
function member(name,data){
 const b=Buffer.from(data)
 const h=name.padEnd(16)+'0'.padEnd(12)+'0'.padEnd(6)+'0'.padEnd(6)+'100644'.padEnd(8)+String(b.length).padEnd(10)+String.fromCharCode(96,10)
 if(h.length!==60)throw Error(h)
 return Buffer.concat([Buffer.from(h),b,Buffer.alloc(b.length%2,10)])
}
const installed=Math.ceil(binary.length/1024)+40
const control=['Package: taleklar','Version: 0.1.0','Architecture: amd64','Section: sound','Priority: optional','Maintainer: Taleklar <taleklar@localhost.invalid>','Depends: pulseaudio-utils, xdg-utils, libnotify-bin, xbindkeys, xdotool, xclip, wl-clipboard','Installed-Size: '+installed,'Description: Local Danish and multilingual dictation with whisper.cpp',' Microphone selection, local transcription, summaries and history.',' Requires an x86-64-v3 processor and a speech model on first use.',''].join('\n')
const desktop='[Desktop Entry]\nType=Application\nName=Taleklar\nExec=/usr/bin/taleklar\nIcon=taleklar\nTerminal=false\nCategories=AudioVideo;Audio;Utility;\nComment=Lokal diktering og tekstversioner\n'
const docs=readFileSync('README.md')
const licenses=['go','whisper','model','llama','qwen','runtime'].map(k=>k+'\n'+readFileSync('build/'+k+'-LICENSE.txt','utf8')).join('\n\n')
const data=tar([['./usr/bin/taleklar',binary,0o755],['./usr/share/applications/taleklar.desktop',desktop],['./usr/share/icons/hicolor/scalable/apps/taleklar.svg',icon],['./usr/share/doc/taleklar/README.md',docs],['./usr/share/doc/taleklar/copyright',licenses]])
const deb=Buffer.concat([Buffer.from('!<arch>\n'),member('debian-binary','2.0\n'),member('control.tar.gz',tar([['./control',control]])),member('data.tar.gz',data)])
writeFileSync(out,deb)
if(portable)writeFileSync(portable,tar([['taleklar/taleklar',binary,0o755],['taleklar/README.md',docs],['taleklar/LICENSES.txt',licenses]]))
