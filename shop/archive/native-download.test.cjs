// Controller unit tests with simulated SDK objects, not console installation tests.
const {test} = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const source = fs.readFileSync(require('node:path').join(__dirname, 'native-download.js'), 'utf8');

function run({xhr=null, destination='nand', sdResults=[], purchase={status:0,errCode:0,totalSize:42}, busy=[], launch={status:0,errCode:0}, search='', recipe='', home=false, onDevice=false, redownload={status:0,errCode:0}, device={registrationStatus:'R',deviceToken:'token',accountId:'account',totalBlocks:2163,usedBlocks:100,blockSize:2097152}}={}) {
 const nodes={}, timers=[], calls=[], requests=[], contentUrls=[];
 function element(id) {
  return nodes[id] || (nodes[id]={id,style:{},children:[],innerHTML:'',get firstChild(){return this.children[0];},
   appendChild(n){this.children.push(n);if(n.id)nodes[n.id]=n;},
   removeChild(n){this.children.splice(this.children.indexOf(n),1);},getElementsByTagName(){return [];}});
 }
 for (const id of ['rcvHead','details','text05-01','pointCost','blockCost','blockcost03','text03-01','currentBalance','labelPointBlock','OKBtnAnchor','OKBtnWord','bannershadow','spacerL','bannerL','wordL','underlinkL','underlinkR','underButtonL','underButtonR'])
  element(id);
 const context={document:{getElementById:element,createElement(){return element('created'+Object.keys(nodes).length);},
  createTextNode(value){return {value};},body:element('body')},
  setButtonText(id,v){element(id).textContent=v;},location:{search},
  XMLHttpRequest:function(){if(!xhr)throw new Error('no network');const x=this;
   x.open=function(m,u){requests.push(u);};
   x.send=function(){x.readyState=4;x.status=xhr.status;x.responseText=xhr.body;x.onreadystatechange();};},setTimeout(fn,ms){timers.push({fn,ms});},
  wiiShop:function(){this.endWaiting=function(){};this.beginWaiting=function(){calls.push('wait');};this.setSCARank=function(r){calls.push('rank:'+r);};},
  ECommerceInterface:function(){Object.assign(this,{
   setWebSvcUrls(){},setContentUrls(ccs,ucs){contentUrls.push(ccs,ucs);},setParameter(){},
   checkRegistration(){return {status:0};},getDeviceInfo(){return device;},
   syncRegistration(){return {status:0};},
   purchaseTitle(title,ticket,price,payment,limits,download){calls.push('purchase');assert.equal(title,'0001000154455354');assert.equal(ticket,'0');assert.equal(download,true);return purchase;},
   getProgress(){return busy.shift();},
   getTitleInfo(title){calls.push('info');assert.equal(title,'0001000154455354');return {isOnDevice:onDevice};},
   downloadTitle(title){calls.push('redownload');assert.equal(title,'0001000154455354');return redownload;},
   launchTitle(title,ticket){calls.push('launch');assert.equal(title,'0001000154455354');assert.equal(ticket,'0');return launch;}
  });},
  wiiSDCard:function(){Object.assign(this,{
   isInserted(){return true;},getFreeKBytes(){return 128*500;},
   setJournalFlag(){calls.push('journal');return 0;},
   hasProgressFinished(){calls.push('sd-poll');return sdResults.shift();},
   backupToSDCard(){calls.push('backup');return 0;},setCancelJournal(){calls.push('cleanup');return 0;}
  });},ECPrice:function(){},ECAccountPayment:function(){},ECTitleLimits:function(){}};
 vm.createContext(context);vm.runInContext(source,context);
 context.ShroombrewNativeDownload({Destination:destination,TitleID:'0001000154455354',ServiceDomain:'wiirw.bot.nu',Back:'/native-ec/',Balance:100,FSBlocks:160,Recipe:recipe,HomeMenu:home});
 // Timers added by the controller itself: let the 2 s scene-end timer fire last.
 const scene=[];
 let count=0;
 while(timers.length){
  const t=timers.shift();
  if(t.ms===2000&&!scene.length){scene.push(t);continue;}
  assert.ok(++count<40,'controller did not settle'); t.fn();
 }
 for(const t of scene)t.fn();
 const txt=n=>(n.children||[]).map(c=>c.value||txt(c)).join('')+(n.textContent||'');
 return {requests,calls,contentUrls,status:nodes['text03-01'].innerHTML,head:txt(nodes.rcvHead),point:txt(nodes.pointCost),block:txt(nodes.blockCost),
  okWord:nodes.OKBtnWord&&txt(nodes.OKBtnWord),shown:id=>nodes[id]&&nodes[id].style.display!=='none',nodes};
}
const strip=s=>s.replace(/<[^>]+>/g,'');

test('NAND starts on load, reports success after the scene ends',()=>{
 const r=run({search:'?anim=2'});
 assert.equal(r.head,'You downloaded');assert.equal(strip(r.status),'Download successful!');
 assert.equal(r.status.includes('titleBlueL'),true);assert.equal(r.point,'100');assert.equal(r.block,'33008');
 assert.equal(r.okWord,'OK');assert.ok(r.shown('wordL')&&r.shown('details'));
 assert.ok(r.calls.includes('rank:2'));assert.ok(r.calls.includes('purchase'));
});
test('a scene rank is always chosen like the original B_10',()=>{
 const ranks=new Set();for(let i=0;i<30;i++){const r=run();const c=r.calls.find(x=>x.startsWith('rank:'));assert.ok(c);ranks.add(c);}
 assert.ok(ranks.size>=2);
});
test('native EC busy waits for the actual completion',()=>{
 const r=run({purchase:{status:-4009,downloadedSize:10,totalSize:42},busy:[{status:0,errCode:0,totalSize:42}]});
 assert.equal(r.head,'You downloaded');assert.equal(strip(r.status),'Download successful!');
});
test('native ticket failure shows the original error screen, not success',()=>{
 const r=run({purchase:{status:-4035,errCode:-4035}});
 assert.equal(r.head,'Transaction failure.');assert.match(strip(r.status),/204035/);assert.doesNotMatch(r.status,/successful/i);
 assert.equal(r.okWord,'Try Again');assert.ok(!r.shown('details'));assert.ok(r.shown('text05-01'));
});
test('SD numeric pending and zero success preserve the operation order',()=>{
 const r=run({destination:'sd',search:'?anim=1',sdResults:[1,0,1,0,1,0]});
 assert.equal(strip(r.status),'Download successful!');assert.equal(r.head,'You downloaded');
 assert.equal(r.calls.filter(x=>x==='sd-poll').length,6);
 assert.ok(r.calls.indexOf('purchase')>r.calls.indexOf('journal'));
 assert.ok(r.calls.indexOf('backup')>r.calls.indexOf('purchase'));
 assert.equal(r.block,'500');
});
test('negative SD status fails before native purchase',()=>{
 const r=run({destination:'sd',sdResults:[-22],search:'?anim=0'});
 assert.equal(r.head,'Transaction failure.');assert.match(strip(r.status),/209652.*There is not enough space on the SD Card/);assert.ok(!r.calls.includes('purchase'));
});
test('invalid SD status fails instead of reporting completion',()=>{
 const r=run({destination:'sd',sdResults:[undefined]});
 assert.equal(r.head,'Transaction failure.');assert.match(strip(r.status),/Invalid SD operation status/);assert.ok(!r.calls.includes('purchase'));
});
test('direct app installation launches the native SD writer automatically',()=>{
 const r=run({destination:'apps',search:'?anim=3'});
 assert.deepEqual(r.calls.filter(x=>x!=='wait'),['rank:3','purchase','launch']);
 assert.match(strip(r.status),/Starting SD installation/);assert.equal(r.head,'You are downloading');
});
test('a native installer launch failure is reported without claiming completion',()=>{
 const r=run({destination:'apps',launch:{status:-1,errCode:-1}});
 assert.equal(r.head,'Transaction failure.');assert.doesNotMatch(r.status,/successful/i);
});
test('Dolphin: a refused install shows the PC code for Tools > Install WAD',()=>{
 const r=run({purchase:{status:-4035,errCode:-2011},xhr:{status:200,body:'ABC234'}});
 assert.deepEqual(r.requests,['/shroombrew-pc-code/0001000154455354?s=-4035&c=-2011']);
 assert.match(strip(r.status),/204035/);assert.match(strip(r.status),/shop\.shroombrew\.org\/d\/ABC234/);
 assert.match(strip(r.status),/Tools &gt; Install WAD/);assert.doesNotMatch(r.status,/wait a moment/);
 assert.ok(!r.shown('text05-01'));assert.equal(r.okWord,'Try Again');
});
test('other download failures keep the original error screen',()=>{
 const r=run({purchase:{status:-4001,errCode:-1},xhr:{status:200,body:'ABC234'}});
 assert.equal(r.requests.length,1);assert.doesNotMatch(r.status,/\/d\//);assert.match(r.status,/wait a moment/);
});
test('no code from the server keeps the original error screen',()=>{
 const r=run({purchase:{status:-4035,errCode:-2011},xhr:{status:403,body:'not downloaded from this console'}});
 assert.doesNotMatch(r.status,/\/d\//);assert.match(strip(r.status),/204035/);assert.ok(r.shown('text05-01'));
});
test('recipe downloads put the recipe token in the CCS content prefix',()=>{
 const r=run({recipe:'revivemii-youtube-eu',search:'?anim=1'});
 assert.deepEqual(r.contentUrls,['https://ccs.wiirw.bot.nu/ccs/download/recipe/revivemii-youtube-eu','https://ccs.wiirw.bot.nu/ccs/download/recipe/revivemii-youtube-eu']);
});
test('non-recipe downloads keep the plain CCS content prefix',()=>{
 const r=run({search:'?anim=1'});
 assert.deepEqual(r.contentUrls,['https://ccs.wiirw.bot.nu/ccs/download','https://ccs.wiirw.bot.nu/ccs/download']);
});

test('SD without the Wii Menu question answered Yes never downloads to Wii System Memory',()=>{
 const r=run({destination:'sd',sdResults:[0,0,0]});
 assert.equal(strip(r.status),'Download successful!');
 assert.ok(!r.calls.includes('redownload'));assert.ok(!r.calls.includes('info'));
});
test('Wii Menu Yes: after the SD copy the channel is downloaded to Wii System Memory again',()=>{
 const r=run({destination:'sd',home:true,sdResults:[0,0,0]});
 assert.equal(strip(r.status),'Download successful!');
 const order=r.calls.filter(c=>['purchase','backup','cleanup','info','redownload'].includes(c));
 assert.deepEqual(order,['purchase','backup','cleanup','info','redownload']);
});
test('Wii Menu Yes: nothing more to download when the SD copy left the channel installed',()=>{
 const r=run({destination:'sd',home:true,onDevice:true,sdResults:[0,0,0]});
 assert.equal(strip(r.status),'Download successful!');
 assert.ok(r.calls.includes('info'));assert.ok(!r.calls.includes('redownload'));
});
test('Wii Menu Yes: a failed Wii System Memory download shows the error screen',()=>{
 const r=run({destination:'sd',home:true,sdResults:[0,0,0],redownload:{status:-4035,errCode:0}});
 assert.equal(r.head,'Transaction failure.');assert.ok(r.status.includes('204035'));
});
