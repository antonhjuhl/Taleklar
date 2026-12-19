// Usage: node build/engine.mjs windows|linux path/to/whisper.cpp-b5907 path/to/zig
import {spawn} from "node:child_process"
import {readFileSync, writeFileSync, mkdirSync, existsSync, statSync} from "node:fs"
import {resolve,join} from "node:path"
import {gzipSync} from "node:zlib"
const [os,dir,compiler='zig']=process.argv.slice(2)
if(!['windows','linux'].includes(os))throw Error('Choose windows or linux')
const zig=compiler==='zig'?compiler:resolve(compiler)
const src=resolve(dir), out=resolve(dir,'..','objects-'+os)
const cache=resolve(dir,'..','zigcache')
mkdirSync(out,{recursive:true})
mkdirSync('bundle',{recursive:true})
const cpu="ggml/src/ggml-cpu/"
let files=['ggml.c','ggml.cpp','ggml-alloc.c','ggml-backend.cpp','ggml-backend-meta.cpp','ggml-opt.cpp','ggml-threading.cpp','ggml-quants.c','ggml-backend-dl.cpp','ggml-backend-reg.cpp','gguf.cpp'].map(v=>'ggml/src/'+v)
files.push(...['ggml-cpu.c','ggml-cpu.cpp','repack.cpp','hbm.cpp','quants.c','traits.cpp','amx/amx.cpp','amx/mmq.cpp','tiled/tiled.cpp','tiled/tiled-kernel.cpp','binary-ops.cpp','unary-ops.cpp','vec.cpp','ops.cpp','arch/x86/quants.c','arch/x86/repack.cpp'].map(v=>cpu+v))
files.push('src/whisper.cpp',resolve('engine/listen.cpp'),'src/aneforge/whisper-aneforge.cpp')
const flags=['-target',os==='windows'?'x86_64-windows-gnu':'x86_64-linux-musl','-mcpu=x86_64_v3','-O3','-DNDEBUG','-fno-sanitize=all','-DGGML_USE_CPU','-DGGML_USE_CPU_REPACK','-DWHISPER_VERSION="b5907"','-Wno-unused-command-line-argument','-ffunction-sections','-fdata-sections','-I'+out,...['include','ggml/include','ggml/src',cpu].map(v=>'-I'+join(src,v))]
if(os==='linux')flags.push('-D_GNU_SOURCE')
if(os==='windows')flags.push('-DM_PI=3.14159265358979323846')
flags.push('-ffile-prefix-map='+src+'=whisper.cpp','-ffile-prefix-map='+resolve('engine')+'=engine')
writeFileSync(join(out,'ggml-version.h'),'#pragma once\n#define GGML_VERSION "b5907"\n#define GGML_COMMIT "b5907"\n')
const run=(args)=>new Promise((yes,no)=>{
 const child=spawn(zig,args,{stdio:'inherit',env:{...process.env,ZIG_GLOBAL_CACHE_DIR:cache,ZIG_LOCAL_CACHE_DIR:join(out,'local')}})
 child.on('error',no)
 child.on('close',code=>code===0?yes():no(Error('Exit '+code+' '+args.at(-1))))
})
const objects=files.map((_,i)=>join(out,'release-'+i+'.o'))
const queue=files.entries()
await Promise.all(Array.from({length:5},async()=>{
 for(const [i,file] of queue){
   const f=resolve(src,file), c=file.endsWith('.c')
   if(existsSync(objects[i])&&statSync(objects[i]).mtimeMs>statSync(f).mtimeMs)continue
   console.log(os,file)
   await run([c?'cc':'c++',...flags,c?'-std=c11':'-std=c++17','-c',f,'-o',objects[i]])
 }
}))
const exe=join(out,'listen'+(os==='windows'?'.exe':''))
await run(['c++',...flags,'-s','-o',exe,...objects,...(os==='linux'?['-static','-Wl,--gc-sections']:[])])
writeFileSync('bundle/'+os+'.gz',gzipSync(readFileSync(exe),{level:9}))
console.log('Done',exe)
