/* Native EC controller, based on the documented OSC/WiiMart flow.
 * No browser wallet, pairing code, ZIP job or simulated completion is used.
 * The screen follows the original B_10 (captured 2014 markup and WiiMart's
 * B_10.jsp): the download starts as soon as the page opens, the Shop itself
 * draws Mario during ec.purchaseTitle(..., true), and the page only switches
 * to "You downloaded / Download successful!" once that scene has finished.
 */
function ShroombrewNativeDownload(d) {
 var shop=null,ec=null,sd=null,started=false,journal=false,waiting=false,phase='';
 // The Shop fades its Mario scene out by itself about 1.5 s after EC reports
 // completion (measured in Dolphin). The original page navigates away at that
 // moment (ReportDownload.jsp), so nothing is drawn under the running scene.
 var SCENE_END_MS=2000;
 function node(id){return document.getElementById(id);}
 function L(s){return (d.D&&d.D[s])||s;}
 function esc(s){return String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;');}
 function text(id,value){var n=node(id);if(n){var a=n.getElementsByTagName('*');if(a.length)n=a[a.length-1];while(n.firstChild)n.removeChild(n.firstChild);n.appendChild(document.createTextNode(String(value)));}}
 function show(id,on){var n=node(id);if(n)n.style.display=on?'':'none';}
 function html(id,value){var n=node(id);if(n)n.innerHTML=value;}
 // wiiStartWaiting/wiiStopWaiting: the Shop's own "please wait" indicator.
 function wait(on){if(!shop||on===waiting)return;try{if(on)shop.beginWaiting();else shop.endWaiting();}catch(e){}waiting=on;}
 // The centred OK of the original (bannershadow/bannerL/spacerL/wordL).
 function centre(label,fn){
  text('OKBtnWord',label);var a=node('OKBtnAnchor');
  if(a){a.href='#';a.onclick=function(){try{if(typeof snd!=='undefined'&&snd)snd.playSE(3);}catch(e){}fn();return false;};}
  show('bannershadow',true);show('spacerL',true);show('bannerL',true);show('wordL',true);
 }
 function under(side,label,fn){
  var n=node('underButton'+side);if(!n)return;n.style.display='';
  if(typeof setButtonText==='function')setButtonText('underword'+side,label);else text('underword'+side,label);
  var a=node('underlink'+side);if(a){a.href='#';a.onclick=function(){fn();return false;};}
 }
 function status(top,inner){var n=node('text03-01');if(!n)return;n.style.display='';n.style.top=top+'px';n.innerHTML=inner;}
 // Open space after the download, in the original's 128 KB Wii blocks.
 function freeBlocks(){
  try{
   if(d.Destination==='sd'||d.Destination==='apps'){var k=Number(sd&&sd.getFreeKBytes());return k>=0?Math.floor(k/128):null;}
   var r=ec.getDeviceInfo(),b=Math.floor(((r.totalBlocks-r.usedBlocks)*r.blockSize)/1024/128);
   return b>=0?b:null;
  }catch(e){return null;}
 }
 function needBlocks(){return Math.ceil((Number(d.FSBlocks)||0)/8);}
 // error.js getOssErrorCode: 2xxxxx codes as the Shop shows them.
 function ossCode(p){
  var s=Number(p.status),c=Number(p.errCode);
  if(s===-4015&&c>0)return Math.min(205000+c,206999);
  if((s===-4019||s===-4001||s===-4043)&&c<0)return Math.min(200000-c,204999);
  return Math.min(200000-s,204999);
 }
 // Shroombrew's own error codes, with Nintendo's number after them (tools/errorcodes.py)
 function sbCode(n){var r=[201,204055,204058,201,209663,209663,201,209666,209666,201,209667,209667,202,204035,204035,203,204001,204012,203,204036,204036,203,204037,204037,203,204045,204045,203,204046,204046,203,204051,204051,203,204070,204070,203,204082,204086,204,204020,204020,205,204071,204071,206,204038,204038,206,204054,204054,206,204908,204908,206,209639,209639,207,204039,204039,207,204079,204079,207,209661,209661,301,209648,209648,302,209651,209651,303,209642,209642,303,209652,209652,303,209655,209655,304,209634,209634,304,209649,209649,304,209650,209650,305,209632,209632,305,209656,209656,306,209631,209669,401,209600,209600,401,209601,209601,401,209552,209557,401,209815,209815,401,204708,204708,401,204804,204804,402,50000,59999,402,204013,204013,402,204910,204910,403,209800,209800,403,204904,204904,403,204912,204912,404,209531,209531,404,204704,204704,404,204710,204710,405,209500,209551,405,209558,209568,405,209570,209590,405,209594,209599,405,209602,209621,405,209623,209630,405,209700,209799,405,204034,204034,405,204043,204043,405,204052,204052,405,204501,204899,406,209622,209622,406,204914,204914,406,204916,204916,406,204917,204917,406,204961,204972,407,209801,209899,407,204019,204019,407,204900,204999,408,209592,209592,409,209591,209591,409,209593,209593,410,209569,209569,410,205942,205942,411,205000,205199,412,100000,119999,501,205901,205901,501,205672,205672,502,205900,205999,502,204041,204041,502,204042,204042,502,204065,204069,502,204072,204072,502,204073,204073,502,204080,204080,502,206671,206674,503,204076,204076,504,204074,204074,504,204075,204075,504,204077,204077,504,204078,204078,505,206670,206670,601,204081,204081,602,205800,205899,602,206602,206602,602,206607,206613,602,206650,206652,602,206667,206667,602,206669,206669,602,206699,206699,602,204017,204017,603,206668,206668,604,205625,205627,605,205644,205644,605,206661,206661,605,206662,206662,605,206664,206664,606,204050,204050,607,205600,205699],i,c=900;if(!/^\d+$/.test(n))return n;for(i=0;i<r.length;i+=3){if(+n>=r[i+1]&&+n<=r[i+2]){c=r[i];break;}}return "SB-"+c+' <span style="font-size:14px">('+n+")</span>";}
 // handleError(): "Transaction failure.", the red error code, and Retry.
 function fail(code,message,p){
  // EC_ERROR_USER_INODES to EC_ERROR_SYS_BLOCKS (ec.js): the memory is full.
  if(!message&&p&&Number(p.status)<=-4055&&Number(p.status)>=-4058)message=L('There is not enough space in the Wii System Memory.');
  wait(false);
  if(journal&&sd){try{sd.setCancelJournal();journal=false;}catch(e){}}
  text('rcvHead',L('Transaction failure.'));show('details',false);
  status(162,'<div align="center"><span class="contentsRedM">'+(code?esc(L('Error Code:'))+' <span id="errorCode">'+sbCode(code)+'</span><br>':'')+esc(message||L('Please wait a moment and try again.'))+'</span></div>');
  if(started)show('text05-01',true);
  centre((shop&&shop.retryBtn)||L('Try Again'),function(){location.reload();});
  under('L',L('Back'),function(){location.href=d.Back;});
  if(p&&phase==='Downloading software'&&(d.Destination==='nand'||d.Destination==='sd'))pcHint(code,p);
 }
 // setSDErrorHtmlMsg(): SD failures are 209630 + |code|. B_05's sdErrorMessage
 // has the reasons, shopsd.js the list of codes.
 function sdFail(result){
  var n=Math.abs(Number(result)),m='An SD Card process failed. The SD Card may have been removed and reinserted.';
  if(n===22||n===25)m='There is not enough space on the SD Card.';
  else if(n===18)m='Insert an SD card before downloading.';
  else if(n===4||n===19||n===20)m="The card in the SD Card slot can't be used.";
  else if(n===21)m='The SD Card is locked. Please unlock it.';
  else if(n===26)m='This software is already on the SD Card.';
  else if(n===36||n===37)m='There is not enough space in the Wii System Memory.';
  fail(209630+n,L(m));
 }
 // Dolphin only installs Nintendo-signed titles from inside the emulator, so
 // the download stops here. Its own Tools > Install WAD installs any WAD:
 // the server gives this console a short code for the same WAD on a PC
 // (pc_install.go). The request also logs the EC status for diagnosis.
 var PC_HOST='shop.shroombrew.org';
 function pcHint(code,p){
  try{
   var x=new XMLHttpRequest();
   x.open('GET','/shroombrew-pc-code/'+d.TitleID+'?s='+Number(p.status)+'&c='+Number(p.errCode),true);
   x.onreadystatechange=function(){
    if(x.readyState!==4)return;
    var c=x.status===200?String(x.responseText):'';
    if(!/^[A-Z2-9]{6}$/.test(c)||!installRefused(p))return;
    show('text05-01',false);
    status(150,'<div align="center"><span class="contentsRedM">'+esc(L('Error Code:'))+' <span id="errorCode">'+sbCode(code)+'</span><br>'+esc(L('This software could not be installed.'))+'</span><br>'+
     '<span class="contentsBlueM">'+esc(L('Playing in Dolphin? On your PC, open'))+'<br><b>'+PC_HOST+'/d/'+c+'</b><br>'+esc(L('and install it with Tools > Install WAD.'))+'</span></div>');
   };
   x.send(null);
  }catch(e){}
 }
 // EC reports the console refusing the title as status -4035 (204035).
 function installRefused(p){return Number(p.status)===-4035;}
 text('currentBalance',d.Balance||0);
 show('text05-01',false);
 if(d.Destination==='sd'){
  text('rcvHead',L('Now downloading to an SD Card. Do not remove the SD Card.'));
  html('labelPointBlock',esc(L('Wii Points after Download:'))+'<br>'+esc(L('SD Card Blocks after Download:')));
 }else text('rcvHead',L('You are downloading'));
 text('pointCost',d.Balance||0);
 try{
  if(typeof wiiShop==='undefined'||typeof ECommerceInterface==='undefined')throw new Error('Open this build in the native Wii Shop Channel.');
  shop=new wiiShop();var connecting=shop.connecting;shop.endWaiting();
  ec=new ECommerceInterface();
  var host=d.ServiceDomain;
  // Every service is served from oss-auth, matching GetECConfig. cas and nus
  // have no public DNS records, so pointing the console at them would fail.
  ec.setWebSvcUrls('https://oss-auth.'+host+'/ecs/services/ECommerceSOAP','https://oss-auth.'+host+'/ias/services/IdentityAuthenticationSOAP','https://oss-auth.'+host+'/cas/services/CatalogingSOAP');
  var contentBase = 'https://ccs.' + host + '/ccs/download';
  if (d.Recipe) contentBase += '/recipe/' + encodeURIComponent(d.Recipe);
  ec.setContentUrls(contentBase, contentBase);
  if(d.Destination==='sd'||d.Destination==='apps'){
   if(typeof wiiSDCard==='undefined')throw new Error(L('Native SD interface unavailable.'));
   sd=new wiiSDCard();
   if(d.Destination==='sd'&&!sd.isInserted())throw new Error(L('Insert an SD card before downloading.'));
  }
  var open=freeBlocks();
  if(open!==null)text('blockCost',Math.max(open-needBlocks(),0));else show('blockcost03',false);
 }catch(e){fail(0,String(e&&e.message||e));return;}
 function operation(p,done){
  var s=Number(p.status);
  if(s>=0){done(p);return;}
  if(s!==-4009){fail(ossCode(p),null,p);return;}
  setTimeout(function(){try{operation(ec.getProgress(),done);}catch(e){fail(0,String(e&&e.message||e));}},1000);
 }
 // finishOp(): start the operation, show the Shop's waiting state, poll.
 function call(name,fn,done){phase=name;wait(true);try{operation(fn(),done);}catch(e){fail(0,L(name)+': '+String(e&&e.message||e));}}
 function begin(){
  if(started)return;started=true;
  call('Checking registration',function(){return ec.checkRegistration();},function(){
   var info=ec.getDeviceInfo();
   if(info.registrationStatus==='U')call('Registering console',function(){return ec.register('NintyWhyPls');},prepare);
   else if(info.registrationStatus==='R'){
    // A console that lost its ec.cfg can still report R from the server while
    // holding no device token. Registering again is idempotent: the server
    // returns the account and token it already has for this console.
    if(info.deviceToken&&info.accountId)call('Syncing registration',function(){return ec.syncRegistration('NintyWhyPls');},prepare);
    else call('Restoring registration',function(){return ec.register('NintyWhyPls');},prepare);
   }
   else fail(0,'Unknown native registration status: '+info.registrationStatus);
  });
 }
 function pollSD(done){
  try{
   // Archived B_10 checkSDLibProgress uses numeric results, despite the
   // community documentation describing this method as a boolean.
   var result=Number(sd.hasProgressFinished());
   if(result===0){done();return;}
   if(result<0){sdFail(result);return;}
   if(!isFinite(result)){fail(0,'Invalid SD operation status.');return;}
   setTimeout(function(){pollSD(done);},1000);
  }catch(e){fail(0,'SD operation: '+String(e&&e.message||e));}
 }
 function prepare(){
  if(d.Destination==='sd'){
   try{
    if(!sd.isInserted()){fail(0,L('The SD card was removed.'));return;}
    ec.setParameter('SPACE_CHECK_POLICY','SPACE_CHECK_ENTIRE_FS');
    var ret=sd.setJournalFlag(d.TitleID);
    if(ret!==0){sdFail(ret);return;}
    journal=true;pollSD(download);
   }catch(e){fail(0,String(e&&e.message||e));}
  }else download();
 }
 function download(){
  // setSCARank (OSC's Wii Shop Channel documentation):
  //   0 = small/big Mario collecting coins
  //   1 = Star/Invincible Mario
  //   2 = Star Mario running through Bullet Bills (Gold Ambassador)
  //   3 = Fire Mario (A button shoots fireballs)
  // One scene is picked for each download, as WiiMart's B_10 does.
  // Mario-series titles (Shroombrew extra) always get one of the special
  // scenes 1-3 instead of the everyday coin run. ?anim=N forces one.
  var scarank=parseInt((location.search.match(/[?&]anim=(\d)/)||[])[1],10);
  if(!(scarank>=0&&scarank<=3))scarank=/mario|luigi|yoshi|wario|peach|bowser|koopa/i.test(d.Name||'')?1+Math.floor(Math.random()*3):Math.floor(Math.random()*4);
  try{shop.setSCARank(scarank);}catch(e){}
  call('Downloading software',function(){return ec.purchaseTitle(d.TitleID,'0',new ECPrice('0.00','POINTS'),new ECAccountPayment(),new ECTitleLimits(),true,'','','0');},function(p){
   if(Number(p.errCode)<0){fail(ossCode({status:Number(p.errCode),errCode:p.errCode}),null,p);return;}
   if(d.Destination==='sd')transfer();else finished();
  });
 }
 function transfer(){
  try{
   ec.setParameter('SPACE_CHECK_POLICY','SPACE_CHECK_USER_ONLY');
   var ret=sd.backupToSDCard(d.TitleID);
   if(ret!==0){sdFail(ret);return;}
   pollSD(function(){var r=sd.setCancelJournal();if(r!==0){sdFail(r);return;}journal=false;pollSD(homeMenu);});
  }catch(e){fail(0,'SD transfer: '+String(e&&e.message||e));}
 }
 // Homebrew answered Yes to the Wii Menu question: the SD Card Menu copy is
 // made, and the channel is put back in Wii System Memory as well (B_10's
 // downloadTitle, which uses the ticket the purchase already installed).
 function homeMenu(){
  if(!d.HomeMenu){finished();return;}
  try{var t=ec.getTitleInfo(d.TitleID);if(typeof t=='object'&&t&&t.isOnDevice){finished();return;}}catch(e){}
  call('Downloading software',function(){return ec.downloadTitle(d.TitleID);},function(p){
   if(Number(p.errCode)<0){fail(ossCode({status:Number(p.errCode),errCode:p.errCode}),null,p);return;}
   finished();
  });
 }
 function finished(){
  if(d.Destination==='apps'){
   // The native installer continues automatically and writes ordinary files
   // into sd:/apps. Launch success alone is not SD installation completion.
   call('Starting SD installer',function(){return ec.launchTitle(d.TitleID,'0');},function(){wait(false);status(226,'<div align="center" class="contentsBlueM">'+esc(L('Starting SD installation...'))+'</div>');});
   return;
  }
  wait(false);
  setTimeout(success,SCENE_END_MS);
 }
 // handleReportDownloadDone(): header, blue message at 226px, actual points
 // and open blocks, and the centred OK.
 var report=null;
 function success(){
  // The shop lists the title under Titles You've Downloaded.
  try{report=new XMLHttpRequest();report.open('POST','/api/downloaded',true);report.setRequestHeader('Content-Type','application/x-www-form-urlencoded');report.send('title='+encodeURIComponent(d.TitleID));}catch(e){}
  text('rcvHead',L('You downloaded'));
  text('pointCost',d.Balance||0);
  var open=freeBlocks();if(open!==null){show('blockcost03',true);text('blockCost',open);}
  status(226,'<div align="center" class="titleBlueL">'+esc(L('Download successful!'))+'</div>');
  centre('OK',function(){location.href=d.Back;});
 }
 begin();
}
