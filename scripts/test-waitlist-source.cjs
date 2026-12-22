// Actual React waitlist form against a local stub: does it send the link's source?
const fs=require('node:fs'),http=require('node:http'),Module=require('node:module'),assert=require('node:assert/strict');
const {JSDOM}=require('../mobile/node_modules/jsdom');
const ts=require('../therapist-portal/node_modules/typescript');
const dom=new JSDOM('<div id="root"></div><a href="#waitlist" data-open-waitlist>Join</a>',{url:'http://127.0.0.1:3092/'});
for(const k of ['window','document','sessionStorage','HTMLElement','HTMLInputElement','Event','MouseEvent','FormData'])Object.defineProperty(global,k,{value:dom.window[k],configurable:true,writable:true});
Object.defineProperty(global,'navigator',{value:dom.window.navigator,configurable:true});
global.IS_REACT_ACT_ENVIRONMENT=true;
window.HTMLDialogElement.prototype.showModal=function(){this.open=true};
window.HTMLDialogElement.prototype.close=function(){this.open=false};
for(const ext of ['.tsx','.ts'])Module._extensions[ext]=(m,f)=>m._compile(ts.transpileModule(fs.readFileSync(f,'utf8'),{compilerOptions:{module:ts.ModuleKind.CommonJS,jsx:ts.JsxEmit.ReactJSX,esModuleInterop:true}}).outputText,f);
const React=require('../therapist-portal/node_modules/react');
const {createRoot}=require('../therapist-portal/node_modules/react-dom/client');
const {Simulate}=require('../therapist-portal/node_modules/react-dom/test-utils');
const {act}=React;
const bodies=[];
const server=http.createServer((req,res)=>{let b='';req.on('data',d=>b+=d).on('end',()=>{bodies.push(JSON.parse(b));res.setHeader('Content-Type','application/json');res.end('{"message":"ok"}');});});
async function submitFrom(...urls){
 const Component=require('../therapist-portal/src/components/Waitlist.tsx').default;
 let root;
 for(const url of urls){if(root)await act(async()=>root.unmount());window.history.replaceState(null,'',url);root=createRoot(document.getElementById('root'));await act(async()=>root.render(React.createElement(Component)));}
 document.querySelector('input[name=email]').value='you@example.test';
 const n=bodies.length;
 await act(async()=>Simulate.submit(document.querySelector('form')));
 for(let i=0;i<100&&!document.querySelector('[role=status]');i++)await act(async()=>new Promise(r=>setTimeout(r,25)));
 assert(document.querySelector('[role=status]'),'signup did not succeed');assert.equal(bodies.length,n+1);
 await act(async()=>root.unmount());
 return bodies.at(-1).source;
}
server.listen(0,'127.0.0.1',async()=>{
 try{
  process.env.NEXT_PUBLIC_API_URL=`http://127.0.0.1:${server.address().port}`;
  assert.equal(await submitFrom('/'),'');
  assert.equal(await submitFrom('/?utm_source=reddit-sideproject&utm_medium=community'),'reddit-sideproject');
  sessionStorage.clear();
  assert.equal(await submitFrom('/?utm_source=indiehackers','/'),'indiehackers','lost after moving to another page');
  sessionStorage.clear();
  Object.defineProperty(global,'sessionStorage',{get(){throw new Error('blocked')},configurable:true});
  assert.equal(await submitFrom('/?utm_source=x'),'x','lost when storage is blocked');
  console.log('PASS: untagged, tagged, moved page and blocked storage');
 }catch(e){console.error(e);process.exitCode=1}finally{server.close();dom.window.close();}
});
