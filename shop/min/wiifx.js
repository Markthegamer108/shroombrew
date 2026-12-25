// from 4d46392f0e83cf58bac5c522366d05b17844e6b9
(function(){window.shroomWii=true
if(!window.shroomNativeAPI){try{window.shroomNativeAPI={shop:typeof wiiShop!=="undefined"?wiiShop:null,ec:typeof ECommerceInterface!=="undefined"?ECommerceInterface:null}}catch(e){}}try{if(!document.head){document.head=document.getElementsByTagName("head")[0]}}catch(e){}if(!Array.from){Array.from=function(s){var out=[],i=0,c
s=String(s)
while(i<s.length){c=s.charCodeAt(i)
if(c>=55296&&c<=56319&&i+1<s.length){out.push(s.substr(i,2))
i+=2}else{out.push(s.charAt(i))
i++}}return out}}if(!window.MutationObserver){window.MutationObserver=function(callback){var timer=null
this.observe=function(target){if(timer){return}timer=setInterval(function(){callback([{type:"childList",target:target,addedNodes:[target]}])},1e3)}
this.disconnect=function(){clearInterval(timer)
timer=null}}}var shopObj=null,width=0
try{var S=window.shroomNativeAPI&&shroomNativeAPI.shop
if(S){shopObj=new S
width=shopObj.setWallpaper("?")}}catch(e){width=0}if(typeof width==="number"&&width>=608){window.shroomFXScreen={width:width,height:456,left:(width-608)/2}
window.shroomFXNative=function(s){try{shopObj.setWallpaper(s)}catch(e){}}}function hex2(n){n=Math.max(0,Math.min(255,Math.round(n)))
return(n<16?"0":"")+n.toString(16)}function colour(s){var m=/rgba?\(\s*([\d.]+)\s*,\s*([\d.]+)\s*,\s*([\d.]+)\s*(?:,\s*([\d.]+)\s*)?\)/.exec(s||""),h
if(m){return hex2(+m[1])+hex2(+m[2])+hex2(+m[3])+hex2(m[4]===undefined||m[4]===""?255:+m[4]*255)}if(h=/^#([0-9a-f]{6})$/i.exec(s||"")){return h[1].toLowerCase()+"ff"}if(h=/^#([0-9a-f])([0-9a-f])([0-9a-f])$/i.exec(s||"")){return(h[1]+h[1]+h[2]+h[2]+h[3]+h[3]).toLowerCase()+"ff"}return"000000ff"}function recorder(ctx){var m=[1,0,0,1,0,0],stack=[],path=[],out=[],R=Math.round
function pt(x,y){return[m[0]*x+m[2]*y+m[4],m[1]*x+m[3]*y+m[5]]}function rot(){return Math.atan2(m[1],m[0])}function scl(){return Math.sqrt(m[0]*m[0]+m[1]*m[1])}function sprite(kind,frame,c,w,h,r,col){out.push("S,"+kind+","+frame+","+R(c[0]*16)+","+R(c[1]*16)+","+R(w*16)+","+R(h*16)+","+R(r*1e3)+","+col)}ctx.canvas.style.display="none"
window.shroomFXRecording=ctx.canvas
ctx.save=function(){stack.push(m.slice(0))}
ctx.restore=function(){if(stack.length){m=stack.pop()}}
ctx.translate=function(x,y){m[4]+=m[0]*x+m[2]*y
m[5]+=m[1]*x+m[3]*y}
ctx.rotate=function(a){var c=Math.cos(a),s=Math.sin(a),a0=m[0],a1=m[1],a2=m[2],a3=m[3]
m[0]=a0*c+a2*s
m[1]=a1*c+a3*s
m[2]=a2*c-a0*s
m[3]=a3*c-a1*s}
ctx.scale=function(x,y){m[0]*=x
m[1]*=x
m[2]*=y
m[3]*=y}
ctx.beginPath=function(){path=[]}
ctx.moveTo=function(x,y){path.push(["m",pt(x,y)])}
ctx.lineTo=function(x,y){path.push(["l",pt(x,y)])}
ctx.arc=function(x,y,r){path.push(["e",pt(x,y),r*scl(),r*scl(),rot()])}
ctx.ellipse=function(x,y,rx,ry,a){path.push(["e",pt(x,y),rx*scl(),ry*scl(),rot()+a])}
ctx.fill=function(){var col=colour(ctx.fillStyle)
for(var i=0;i<path.length;i++){if(path[i][0]==="e"){sprite("d",0,path[i][1],2*path[i][2],2*path[i][3],path[i][4],col)}}}
ctx.stroke=function(){var col=colour(ctx.strokeStyle),lw=(ctx.lineWidth||1)*scl(),p=null
for(var i=0;i<path.length;i++){var q=path[i][1]
if(path[i][0]==="l"&&p){var dx=q[0]-p[0],dy=q[1]-p[1]
sprite("q",0,[(p[0]+q[0])/2,(p[1]+q[1])/2],Math.sqrt(dx*dx+dy*dy),lw,Math.atan2(dy,dx),col)}p=q}}
ctx.fillRect=function(x,y,w,h){sprite("q",0,pt(x+w/2,y+h/2),w*scl(),h*scl(),rot(),colour(ctx.fillStyle))}
ctx.drawImage=function(img,x,y,w,h){var f=/coin(\d)\.png/.exec(img&&img.src||"")
if(f){sprite("c",+f[1]-1,pt(x+w/2,y+h/2),w*scl(),h*scl(),rot(),"ffffffff")}}
ctx.fillText=function(text,x,y){var f=/(\d+)px/.exec(ctx.font||""),size=f?+f[1]:0,row=text==="\u266a"?0:text==="\u266b"?1:-1
if(row<0||size<14||size>22){return}sprite("n",size-14+row*9,pt(x+11,y-8),24*scl(),26*scl(),rot(),colour(ctx.fillStyle))}
ctx.clearRect=function(){window.shroomFXNative("P|"+out.join(";"))
out=[]}}var notes=new Image
notes.src="/shroombrew-wiifx/notes.png"
window.shroomFXCanvas=function(ctx){if(window.shroomFXNative){recorder(ctx)
return}var arc=ctx.arc
try{ctx.canvas.style.width=(window.innerWidth||608)+"px"
ctx.canvas.style.height=(window.innerHeight||456)+"px"}catch(e){}ctx.arc=function(x,y,r,a0,a1,ccw){return arc.call(ctx,x,y,r,a0,a1,!!ccw)}
if(!ctx.ellipse){ctx.ellipse=function(x,y,rx,ry,rotation,a0,a1){var n=24,c=Math.cos(rotation),s=Math.sin(rotation),i,a,px,py
for(i=0;i<=n;i++){a=a0+(a1-a0)*i/n
px=x+rx*Math.cos(a)*c-ry*Math.sin(a)*s
py=y+rx*Math.cos(a)*s+ry*Math.sin(a)*c
if(i){ctx.lineTo(px,py)}else{ctx.moveTo(px,py)}}}}if(!ctx.fillText){ctx.fillText=function(text,x,y){var m=/(\d+)px/.exec(ctx.font||""),size=m?+m[1]:0
var row=text==="\u266a"?0:text==="\u266b"?1:-1
if(row<0||size<14||size>22||!notes.complete||!notes.width){return}ctx.drawImage(notes,(size-14)*24,row*26,24,26,x-1,y-21,24,26)}}}})();(function(){if(window.shroomFX){return}var wii=!!window.shroomWii
try{if(!wii&&window.parent!==window&&parent.document.getElementById("mariocanvas")&&parent.shroomFX){window.shroomFX=parent.shroomFX
return}}catch(e){}var isShop=wii||!!document.getElementById("mariocanvas")||/^shop\./.test(location.hostname)
var base=isShop?"":"https://shop.shroombrew.org"
function hook(){if(window.shroomFXHook){window.shroomFXHook.apply(null,arguments)}}var now=new Date,fx=/fxdate=(\d{4})-(\d{2})-(\d{2})/.exec(window.shroomFXDate?"fxdate="+window.shroomFXDate:location.hash)
if(fx){now=new Date(+fx[1],+fx[2]-1,+fx[3],12)}var month=now.getMonth(),day=now.getDate()
var MOVE=".wrap,#frame,#otherframe"
function overlay(bg){return'html::after{content:"";position:fixed;left:0;top:0;right:0;bottom:0;pointer-events:none;z-index:2147482999;background:'+bg+"}"}var VIGNETTE="radial-gradient(ellipse at center,rgba(0,0,0,0) 55%,"
function isDay(m,d){return function(){return month===m&&day===d}}function dayOfYear(){return Math.round((new Date(now.getFullYear(),month,day)-new Date(now.getFullYear(),0,1))/864e5)+1}var EFFECTS=[{name:"snow",key:"s",label:"Snowflakes",note:"Falls throughout December.",when:function(){return month===11},start:function(){startParticles("snow")},stop:stopParticles},{name:"reverse",key:"r",label:"Reversed text",note:"For the reversed Mii Channel theme.",when:isDay(0,14),start:startReverse,stop:stopReverse},{name:"concert",key:"a",label:"Concert-hall lights",note:"Mozart's birthday, for the Orchestral Remix.",when:isDay(0,27),css:"html{filter:sepia(.2) saturate(1.1)}"+overlay(VIGNETTE+"rgba(60,30,0,.35) 100%)")},{name:"gloom",key:"g",label:"Grey and rain",note:"30 January, the day the Wii Shop Channel closed.",when:isDay(0,30),css:"html{filter:grayscale(1) brightness(.88)}",start:function(){startParticles("rain")},stop:stopParticles},{name:"lofi",key:"b",label:"Lo-fi colours",note:"The day after the shop closed, for the Chill Lo-Fi Remix.",when:isDay(0,31),css:"html{filter:sepia(.35) saturate(.8) contrast(.92) brightness(1.03)}"+overlay(VIGNETTE+"rgba(40,20,60,.3) 100%)")},{name:"smallcaps",key:"c",label:"\u1d05\u1d07\u1d18\u0280\u1d07ss\u026a\u0274\u0262 text",note:'For "Wii Shop Channel but it\'s ss".',when:isDay(1,9),css:"html{filter:grayscale(.65)}",frameCss:"body,body *{font-variant:small-caps!important;text-transform:lowercase}"},{name:"metal",key:"e",label:"Heavy metal",note:"Black Sabbath's first album came out on 13 February 1970.",when:isDay(1,13),css:"html{filter:grayscale(.6) contrast(1.25)}"+overlay(VIGNETTE+"rgba(160,0,0,.45) 100%)")},{name:"coins",key:"f",label:"Falling coins",note:'MAR10 Day, for "Luigi Time!!!".',when:isDay(2,10),start:function(){startParticles("coins")},stop:stopParticles},{name:"stall",key:"h",label:"Awkward pauses",note:"Awkward Moments Day, for the uncomfortably long pauses.",when:isDay(2,18),css:"html.sb-stall{filter:grayscale(.5);cursor:wait}",start:startStall,stop:stopStall},{name:"petals",key:"i",label:"Falling petals",note:"The first day of spring, for the Nicky Flowers remix.",when:isDay(2,20),start:function(){startParticles("petals")},stop:stopParticles},{name:"piano",key:"j",label:"Piano keys",note:"World Piano Day (the 88th day of the year), for Charles Cornell's cover.",when:function(){return dayOfYear()===88},css:'html::after{content:"";position:fixed;left:0;right:0;bottom:0;height:22px;pointer-events:none;z-index:2147482999;'+"background:linear-gradient(#fff,#e8e8e8);border-top:2px solid #222}"+'html::before{content:"";position:fixed;left:0;right:0;bottom:8px;height:16px;pointer-events:none;z-index:2147483000;'+"background:repeating-linear-gradient(90deg,transparent 0,transparent 14px,#222 14px,#222 22px,transparent 22px,transparent 32px,#222 32px,#222 40px,transparent 40px,transparent 70px)}"},{name:"wobble",key:"w",label:"Wiizer wobble",note:"April Fools' Day, for the Weezer/Buddy Holly Wiizer mashup.",when:isDay(3,1),css:"@keyframes sbWobble{0%,100%{transform:rotate(-1.2deg) skewX(1deg)}25%{transform:rotate(.8deg) skewY(-.6deg) scale(1.01)}50%{transform:rotate(1.4deg) skewX(-1.2deg)}75%{transform:rotate(-.6deg) skewY(.8deg) scale(.99)}}"+MOVE+"{animation:sbWobble 5s ease-in-out infinite;transform-origin:50% 50%}"},{name:"speed",key:"l",label:"Speed lines",note:"Initial D first aired on 18 April 1998, for the Eurobeat Remix.",when:isDay(3,18),start:function(){startParticles("speed")},stop:stopParticles},{name:"jazz",key:"n",label:"Jazz-club lights",note:"International Jazz Day, for the Smooth Jazz cover.",when:isDay(3,30),css:"html{filter:sepia(.3) saturate(1.15)}"+overlay(VIGNETTE+"rgba(20,10,40,.5) 100%)")},{name:"crayon",key:"k",label:"Crayon style",note:'Children\'s Day, for "made by a 6 year old".',when:isDay(4,5),css:"html{filter:saturate(2.2) hue-rotate(-12deg) contrast(1.05)}",frameCss:'body,body *{font-family:"Comic Sans MS","Comic Neue","Chalkboard SE","Marker Felt",cursive!important}'},{name:"notes",key:"q",label:"Music notes",note:"Minecraft first came out on 17 May 2009, for the Note Block cover.",when:isDay(4,17),start:function(){startParticles("notes")},stop:stopParticles},{name:"swamp",key:"t",label:"Swamp green",note:'Shrek opened on 18 May 2001, for "Wii Theme but its All Star".',when:isDay(4,18),css:"html{filter:sepia(.25) hue-rotate(45deg) saturate(1.25)}"},{name:"pulse",key:"p",label:"Beat pulse",note:'For "Attentiion" (Wii Shop x Charlie Puth).',when:isDay(5,26),css:"@keyframes sbPulse{0%,100%{transform:scale(1)}12%{transform:scale(1.015)}}"+MOVE+"{animation:sbPulse .61s ease-out infinite;transform-origin:50% 50%}"},{name:"parchment",key:"u",label:"Parchment",note:"For the Bardcore Tavern Cover, uploaded on 23 July 2020.",when:isDay(6,23),css:"html{filter:sepia(.55) contrast(.95)}"+overlay(VIGNETTE+"rgba(90,50,10,.4) 100%)")},{name:"twinkle",key:"v",label:"Music-box twinkles",note:"Teddy Bear Day, for the Music Box version.",when:isDay(8,9),css:"html{filter:saturate(.75) brightness(1.04)}",start:function(){startParticles("sparkles")},stop:stopParticles},{name:"shake",key:"y",label:"Screen shake",note:"Undertale came out on 15 September 2015, for the Megalovania Edition.",when:isDay(8,15),css:overlay(VIGNETTE+"rgba(0,0,0,.55) 100%)")+"@keyframes sbShake{0%,100%{transform:translate(0,0)}20%{transform:translate(-6px,2px)}40%{transform:translate(5px,-3px)}60%{transform:translate(-4px,-2px)}80%{transform:translate(3px,3px)}}"+"html.sb-shake "+MOVE.split(",").join(",html.sb-shake ")+"{animation:sbShake .35s linear 2}",start:startShake,stop:stopShake},{name:"disco",key:"z",label:"Disco colours",note:"Do you remember the 21st night of September?",when:isDay(8,21),css:"@keyframes sbDisco{0%,100%{filter:hue-rotate(0deg) saturate(1.2)}50%{filter:hue-rotate(35deg) saturate(1.5)}}html{animation:sbDisco 4s ease-in-out infinite}",start:function(){startParticles("sparkles")},stop:stopParticles},{name:"glitch",key:"x",label:"Glitches",note:"Halloween, for the discordant Mii Channel music.",when:isDay(9,31),css:MOVE+"{transform:translate(var(--sbgx,0),var(--sbgy,0)) skewX(var(--sbgs,0deg));filter:hue-rotate(var(--sbgh,0deg)) invert(var(--sbgi,0))}",start:startGlitch,stop:stopGlitch},{name:"confetti",key:"o",label:"Confetti",note:"The Wii and the Wii Shop Channel launched on 19 November 2006. Every remix plays today.",when:isDay(10,19),start:function(){startParticles("confetti")},stop:stopParticles}]
function todays(){var out=[]
for(var i=0;i<EFFECTS.length;i++){if(EFFECTS[i].when()){out.push(EFFECTS[i])}}return out}var KEYS={music:"m",dark:"d"},OFF_BY_DEFAULT={dark:true}
for(var e=0;e<EFFECTS.length;e++){KEYS[EFFECTS[e].name]=EFFECTS[e].key}function readCookie(){var m=/(?:^|;\s*)sbfx=([a-z0-9]*)/.exec(document.cookie)
return m?m[1]:""}function get(name){var v=readCookie(),k=KEYS[name],i=v.indexOf(k)
return i<0?!OFF_BY_DEFAULT[name]:v.charAt(i+1)!=="0"}function set(name,on){var out="",n
for(n in KEYS){out+=KEYS[n]+((n===name?on:get(n))?"1":"0")}var domain=/(^|\.)shroombrew\.org$/.test(location.hostname)?";domain=.shroombrew.org":""
document.cookie="sbfx="+out+";path=/;max-age=31536000;SameSite=Lax"+domain
apply()}var REMIX_DAYS={"0-27":"remix15","0-31":"remix01","1-13":"remix16","2-10":"remix13","2-18":"remix06","2-20":"remix02","3-18":"remix05","3-30":"remix10","4-17":"remix08","4-18":"remix09","6-23":"remix14","8-9":"remix11","8-15":"remix07","8-21":"remix04"}
function jan30(){var key="sbfxJan30",v=null
try{v=sessionStorage.getItem(key)}catch(e){}if(!v){v=Math.random()<.5?"theme1depressing":"remix12"
try{sessionStorage.setItem(key,v)}catch(e){}}return v}function track(){if(month===3&&day===1){return["theme1wiizer"]}if(month===11){return["theme1christmas"]}if(month===5&&day===26){return["theme1attention"]}if(month===0&&day===14){return["theme1reversed"]}if(month===0&&day===30){return[jan30()]}if(month===1&&day===9){return["theme1ss"]}if(month===4&&day===5){return["theme1sixyearold"]}if(month===9&&day===31){return["theme1discordant"]}if(dayOfYear()===88){return["remix03"]}if(REMIX_DAYS[month+"-"+day]){return[REMIX_DAYS[month+"-"+day]]}if(month===10&&day===19){var album=[]
for(var i=1;i<=16;i++){album.push("remix"+(i<10?"0":"")+i)}return album}return["theme1","theme2"]}function today(){if(!fx){now=new Date
month=now.getMonth()
day=now.getDate()}}window.shroomFXTracks=function(){today()
return track()}
window.shroomFXTrackChoices=function(){today()
return month===0&&day===30?["theme1depressing","remix12"]:track()}
var active={}
function frameCss(top){var css=""
for(var i=0;i<EFFECTS.length;i++){var fxi=EFFECTS[i]
if(!active[fxi.name]){continue}if(fxi.frameCss){css+=fxi.frameCss}if(top&&fxi.css){css+=fxi.css}}return css}function styleDoc(doc){var css=frameCss(doc===document),st=doc.getElementById("sbfx-day")
if(!css){if(st){st.parentNode.removeChild(st)}return}if(!st){st=doc.createElement("style")
st.id="sbfx-day";(doc.head||doc.documentElement).appendChild(st)}if(st.textContent!==css){st.textContent=css}}function hookDoc(doc){if(!doc||!doc.documentElement){return}styleDoc(doc)
if(reverseOn){reverseDoc(doc)}var frames=doc.getElementsByTagName("iframe")
for(var i=0;i<frames.length;i++){hookFrame(frames[i])}}function hookFrame(f){if(!f.__sbHooked){f.__sbHooked=true
f.addEventListener("load",function(){try{hookDoc(f.contentDocument)}catch(e){}},false)}try{hookDoc(f.contentDocument)}catch(e){}}var pCanvas=null,pTimer=null,parts=[],coinImgs=null
var CONFETTI=["#34beed","#f5c400","#e8445a","#4cc46e","#a65fd8"]
var KINDS={snow:{per:12e3,max:90,v:[8e-4,.0018],r:[1,3]},rain:{per:9e3,max:120,v:[.012,.022],r:[1,3]},coins:{per:3e4,max:30,v:[.002,.004],r:[0,0]},petals:{per:2e4,max:45,v:[.0012,.0026],r:[4,7]},notes:{per:22e3,max:40,v:[.0015,.003],r:[14,22]},confetti:{per:9e3,max:110,v:[.002,.005],r:[3,6]},sparkles:{per:15e3,max:60,v:[0,0],r:[1,2.5]},speed:{per:14e3,max:50,v:[.02,.045],r:[40,140]}}
function draw(ctx,mode,f,w,h,dark,tick){var x=f.x*w,y=f.y*h
if(mode==="rain"){ctx.strokeStyle=dark?"rgba(200,215,225,0.5)":"rgba(40,50,60,0.45)"
ctx.beginPath()
ctx.moveTo(x,y)
ctx.lineTo(x-2,y+8+f.r*3)
ctx.stroke()}else if(mode==="coins"){var img=coinImgs[(Math.floor(tick/4)+f.c)%4]
if(img.complete&&img.width){ctx.drawImage(img,x+Math.sin(f.d)*6,y,12,21)}}else if(mode==="petals"){ctx.save()
ctx.translate(x+Math.sin(f.d)*18,y)
ctx.rotate(f.d)
ctx.fillStyle="rgba(246,170,200,0.85)"
ctx.beginPath()
ctx.ellipse(0,0,f.r,f.r/2,0,0,6.283)
ctx.fill()
ctx.restore()}else if(mode==="notes"){ctx.fillStyle=dark?"rgba(95,208,245,0.8)":"rgba(52,190,237,0.8)"
ctx.font=Math.round(f.r)+"px Arial,sans-serif"
ctx.fillText(f.c%2?"\u266b":"\u266a",x+Math.sin(f.d)*10,y)}else if(mode==="confetti"){ctx.save()
ctx.translate(x+Math.sin(f.d)*12,y)
ctx.rotate(f.d*2)
ctx.fillStyle=CONFETTI[f.c%CONFETTI.length]
ctx.fillRect(-f.r,-f.r/2,f.r*2,f.r)
ctx.restore()}else if(mode==="sparkles"){ctx.fillStyle="rgba(255,240,170,"+(.25+.65*Math.abs(Math.sin(f.d))).toFixed(2)+")"
ctx.beginPath()
ctx.arc(x,y,f.r,0,6.283)
ctx.fill()}else if(mode==="speed"){ctx.strokeStyle=dark?"rgba(255,255,255,0.35)":"rgba(52,190,237,0.35)"
ctx.beginPath()
ctx.moveTo(x,y)
ctx.lineTo(x+f.r,y)
ctx.stroke()}else{ctx.fillStyle=dark?"rgba(255,255,255,0.9)":"rgba(125,200,235,0.9)"
ctx.beginPath()
ctx.arc(x+Math.sin(f.d)*.01*w,y,f.r,0,6.283)
ctx.fill()}}function startParticles(mode){if(pCanvas&&pCanvas.parentNode){return}if(pCanvas){stopParticles()}if(!document.body){return}var kind=KINDS[mode]
if(mode==="coins"&&!coinImgs){coinImgs=[]
for(var c=1;c<=4;c++){var im=new Image
im.src=base+"/archive-shop/assets/anim/coin"+c+".png"
coinImgs.push(im)}}pCanvas=document.createElement("canvas")
pCanvas.setAttribute("aria-hidden","true")
pCanvas.style.cssText="position:fixed;left:0;top:0;width:100%;height:100%;pointer-events:none;z-index:"+(wii?1:2147483e3)
document.body.appendChild(pCanvas)
var ctx=pCanvas.getContext("2d"),w=0,h=0,tick=0,last=(new Date).getTime()
hook("canvas",ctx)
function size(){var s=window.shroomFXScreen
w=pCanvas.width=s?s.width:window.innerWidth
h=pCanvas.height=s?s.height:window.innerHeight}size()
pCanvas.__sbResize=size
window.addEventListener("resize",size,false)
var count=Math.max(12,Math.min(kind.max,Math.round(w*h/kind.per)))
function seeded(seed){var s=seed%2147483647
if(s<=0){s+=2147483646}return function(){s=s*16807%2147483647
return(s-1)/2147483646}}function tripRandom(i,k){var x=Math.sin(i*127.1+k%1e5*311.7+Math.floor(k/1e5)*74.7)*43758.5453
return x-Math.floor(x)}var modeSeed=0
for(var mc=0;mc<mode.length;mc++){modeSeed=(modeSeed*31+mode.charCodeAt(mc))%1e5}parts=[]
for(var i=0;i<count;i++){var rnd=seeded(1+modeSeed*1009+i*104729)
rnd()
var y0=rnd(),x0=rnd(),rr=rnd(),vv=rnd(),d0=rnd()*6.28
parts.push({x:x0,y:y0,y0:y0,x0:x0,r:kind.r[0]+rr*(kind.r[1]-kind.r[0]),v:kind.v[0]+vv*(kind.v[1]-kind.v[0]),d:d0,d0:d0,c:i})}var EPOCH=Date.UTC(2026,0,1),TWO_PI=6.283185307179586
pTimer=setInterval(function(){if(document.hidden){return}var steps=((new Date).getTime()-EPOCH)/33
tick=steps
ctx.clearRect(0,0,w,h)
ctx.lineWidth=mode==="speed"?2:1
var dark=/(^|\s)sb-dark(\s|$)/.test(document.documentElement.className)
var spin=(mode==="sparkles"?.05:.02)*steps%TWO_PI
for(var j=0;j<parts.length;j++){var f=parts[j],p,k
f.d=f.d0+spin
if(mode==="speed"){p=f.x0*1.35+f.v*steps
k=Math.floor(p/1.35)
f.x=1.05-(p-k*1.35)
f.y=tripRandom(j,k)}else{p=f.y0+.04+f.v*steps
k=Math.floor(p/1.06)
f.y=p-k*1.06-.04
f.x=tripRandom(j,k)}draw(ctx,mode,f,w,h,dark,tick)}},33)}function stopParticles(){if(pTimer){clearInterval(pTimer)}pTimer=null
if(pCanvas&&pCanvas.__sbResize){window.removeEventListener("resize",pCanvas.__sbResize,false)}if(pCanvas&&pCanvas.parentNode){pCanvas.parentNode.removeChild(pCanvas)}pCanvas=null
parts=[]}function every(cls,holdMs,gapMs){var timer=null,root=document.documentElement
function off(){root.className=root.className.replace(new RegExp("(^|\\s)"+cls+"(\\s|$)","g")," ").replace(/^\s+|\s+$/g,"")
hook("class",cls,false)}return{start:function(){if(timer){return}(function next(){timer=setTimeout(function(){if(!document.hidden){root.className+=" "+cls
hook("class",cls,true)
setTimeout(off,holdMs)}next()},gapMs*(.6+Math.random()*.8))})()},stop:function(){clearTimeout(timer)
timer=null
off()}}}var stall=every("sb-stall",1800,9e3),shake=every("sb-shake",700,7e3)
function startStall(){stall.start()}function stopStall(){stall.stop()}function startShake(){shake.start()}function stopShake(){shake.stop()}var gTimer=null,gStart=0
function glitchVars(on){var s=document.documentElement.style,r=function(n){return(Math.random()*2-1)*n}
var k=Math.min(1,((new Date).getTime()-gStart)/18e4)
var v={x:on?r(4+10*k).toFixed(1):"0",y:on?r(2+6*k).toFixed(1):"0",s:on?r(1+4*k).toFixed(1):"0",h:on?r(40+140*k).toFixed(0):"0",i:on&&Math.random()<.15*k?"1":"0"}
hook("vars",v)
try{s.setProperty("--sbgx",v.x+"px")
s.setProperty("--sbgy",v.y+"px")
s.setProperty("--sbgs",v.s+"deg")
s.setProperty("--sbgh",v.h+"deg")
s.setProperty("--sbgi",v.i)}catch(e){}}function startGlitch(){if(gTimer){return}gStart=(new Date).getTime();(function next(){var k=Math.min(1,((new Date).getTime()-gStart)/18e4)
gTimer=setTimeout(function(){if(!document.hidden){glitchVars(true)
setTimeout(function(){glitchVars(false)},90+Math.random()*120)}next()},(7e3-5500*k)*(.5+Math.random()))})()}function stopGlitch(){clearTimeout(gTimer)
gTimer=null
glitchVars(false)}var reversed=[],observers=[],reverseOn=false
var SKIP={SCRIPT:1,STYLE:1,TEXTAREA:1,NOSCRIPT:1,OPTION:1}
function flip(s){return Array.from?Array.from(s).reverse().join(""):s.split("").reverse().join("")}function fixNode(t){var p=t.parentNode,v=t.nodeValue
for(var a=p;a;a=a.parentNode){if(a.id==="sbfx-panel"){return}}if(!p||SKIP[p.nodeName]||/(^|\s)dot(\s|$)/.test(p.className||"")||!v||!/\S/.test(v)||t.__sbRev===v){return}var r=flip(v)
t.__sbOrig=v
t.__sbRev=r
t.nodeValue=r
reversed.push(t)}function walk(node){if(!node){return}if(node.nodeType===3){fixNode(node)
return}if(node.nodeType!==1||SKIP[node.nodeName]||node.id==="sbfx-panel"){return}if(node.nodeName==="IFRAME"){hookFrame(node)
return}for(var c=node.firstChild;c;c=c.nextSibling){walk(c)}}function reverseDoc(doc){if(!reverseOn||!doc||!doc.body||doc.__sbObserved){return}doc.__sbObserved=true
walk(doc.body)
var Obs=doc.defaultView&&doc.defaultView.MutationObserver
if(!Obs){return}var o=new Obs(function(list){if(!reverseOn){return}for(var i=0;i<list.length;i++){var m=list[i]
if(m.type==="characterData"){fixNode(m.target)}else{for(var j=0;j<m.addedNodes.length;j++){walk(m.addedNodes[j])}}}})
o.observe(doc.body,{childList:true,subtree:true,characterData:true})
observers.push({o:o,doc:doc})}function startReverse(){if(reverseOn){return}reverseOn=true
reverseDoc(document)}function stopReverse(){if(!reverseOn){return}reverseOn=false
for(var i=0;i<observers.length;i++){observers[i].o.disconnect()
observers[i].doc.__sbObserved=false}observers=[]
for(var j=0;j<reversed.length;j++){var t=reversed[j]
if(t.nodeValue===t.__sbRev){t.nodeValue=t.__sbOrig}t.__sbRev=null}reversed=[]}var audio=null,audioIndex=0,wantsMusic=false,SAVE="sbfxMusic"
function savePosition(){if(!audio){return}try{sessionStorage.setItem(SAVE,JSON.stringify({list:track().join(","),i:audioIndex,t:audio.currentTime,playing:!audio.paused,at:(new Date).getTime()}))}catch(e){}}function savedPosition(){try{var s=JSON.parse(sessionStorage.getItem(SAVE)||"null")
if(s&&s.list===track().join(",")&&(new Date).getTime()-s.at<30*60*1e3){return s}}catch(e){}return null}function player(src){var v=document.createElement("video")
v.setAttribute("playsinline","")
v.playsInline=true
v.preload="auto"
v.src=src
return v}function startMusic(){wantsMusic=true
if(!audio){var list=track(),saved=savedPosition()
if(saved&&saved.i<list.length){audioIndex=saved.i}audio=player(base+"/snd/"+list[audioIndex]+".mp3")
audio.volume=.35
audio.loop=list.length===1||list[audioIndex]==="theme2"
if(saved){var resumeAt=saved.t+(saved.playing?((new Date).getTime()-saved.at)/1e3:0)
audio.addEventListener("loadedmetadata",function seek(){audio.removeEventListener("loadedmetadata",seek)
var d=audio.duration
try{audio.currentTime=d&&resumeAt>=d?audio.loop?resumeAt%d:Math.max(0,d-.1):resumeAt}catch(e){}})}setInterval(savePosition,1e3)
window.addEventListener("pagehide",savePosition)
audio.addEventListener("ended",function(){if(list.length<2){return}audioIndex=audioIndex+1<list.length?audioIndex+1:list[0]==="theme1"?1:0
audio.src=base+"/snd/"+list[audioIndex]+".mp3"
audio.loop=list[audioIndex]==="theme2"
var p=audio.play()
if(p&&p["catch"]){p["catch"](function(){})}})}var p=audio.play()
if(p&&p["catch"]){p["catch"](function(){if(!audio||!wantsMusic){return}audio.muted=true
var q=audio.play()
if(q&&q["catch"]){q["catch"](function(){})}})}}function stopMusic(){wantsMusic=false
if(audio){audio.pause()}}var UNLOCK=["pointerdown","mousedown","touchend","keydown","click"]
function unlock(){if(!wantsMusic||!audio){return}if(navigator.userActivation&&!navigator.userActivation.isActive){return}audio.muted=false
if(audio.paused){startMusic()}if(!audio.paused){for(var i=0;i<UNLOCK.length;i++){document.removeEventListener(UNLOCK[i],unlock,true)}}}var ICON={snow:{colors:["#fff"],edge:"#6cc4ee",shape:"flake"},coins:{colors:["#ffd23f"],edge:"#a86f00"},petals:{colors:["#ffb7d5","#ff8fbf"],edge:"#d9668f"},confetti:{colors:["#34beed","#f5c400","#e8445a","#4cc46e","#a65fd8"]},notes:{colors:["#2e9e53"],shape:"note"},twinkle:{colors:["#fff6a8"],edge:"#c99a00",shape:"star"},piano:{colors:["#222","#fff"],edge:"#222"},glitch:{colors:["#ff6a00","#8e44ad","#32d74b"]},gloom:{filter:"grayscale(1)",colors:["#8fb3cc"],shape:"rain"},lofi:{filter:"sepia(.55) saturate(.7)",colors:[]},smallcaps:{filter:"saturate(.4)",colors:[]},metal:{colors:["#c0392b"],edge:"#300"},swamp:{filter:"hue-rotate(70deg)",colors:["#6aa84f"]},disco:{colors:["#ff3cac","#784ba0","#2b86c5","#ffd23f"]},concert:{colors:["#ffe9a8"],edge:"#b8860b",shape:"star"},jazz:{colors:["#c39bd3","#f5b041"]},parchment:{filter:"sepia(.8)",colors:[]},crayon:{colors:["#ff595e","#ffca3a","#8ac926","#1982c4"]},speed:{colors:["#fff"],edge:"#34beed",shape:"rain"},pulse:{colors:["#e8445a"]},shake:{colors:["#e74c3c"]},stall:{colors:["#bbb"]},wobble:{colors:["#f39c12","#34beed"]},reverse:{filter:"invert(1) hue-rotate(180deg)",colors:[]}}
var SPOTS=[[10,10,4],[54,10,4],[11,51,4.4],[53,51,4.4]]
var iconLinks=null,iconBase=null
function iconDecor(){var list=todays()
for(var i=0;i<list.length;i++){if(ICON[list[i].name]&&get(list[i].name)){return ICON[list[i].name]}}return null}function spot(g,look,x,y,r,k){var color=look.colors[k%look.colors.length]
g.fillStyle=g.strokeStyle=color
g.lineWidth=1.6
if(look.shape==="flake"||look.shape==="star"){g.beginPath()
for(var a=0;a<(look.shape==="flake"?6:4);a++){var t=a*Math.PI/(look.shape==="flake"?3:2)
g.moveTo(x,y)
g.lineTo(x+Math.cos(t)*r*1.5,y+Math.sin(t)*r*1.5)}if(look.edge){g.save()
g.strokeStyle=look.edge
g.lineWidth=3.4
g.stroke()
g.restore()}g.stroke()}else if(look.shape==="rain"){g.beginPath()
g.moveTo(x,y-r*1.6)
g.lineTo(x-r*.8,y+r*1.6)
g.lineWidth=2.2
g.stroke()}else if(look.shape==="note"){g.font="bold "+Math.round(r*4)+"px Arial"
g.fillText("\u266a",x-r,y+r)}else{g.beginPath()
g.arc(x,y,r,0,Math.PI*2)
g.fill()
if(look.edge){g.strokeStyle=look.edge
g.lineWidth=1.2
g.stroke()}}}function decorateIcon(){if(!document.querySelectorAll){return}if(!iconLinks){iconLinks=document.querySelectorAll('link[rel~="icon"]')
for(var i=0;i<iconLinks.length;i++){iconLinks[i].setAttribute("data-sb-href",iconLinks[i].getAttribute("href"))
if(!iconBase||iconLinks[i].getAttribute("type")==="image/png"){iconBase=iconLinks[i].href}}if(!iconBase){iconBase="/favicon.ico"}}var look=iconDecor()
function setAll(url){for(var j=0;j<iconLinks.length;j++){iconLinks[j].setAttribute("href",url||iconLinks[j].getAttribute("data-sb-href"))}if(!iconLinks.length&&url){var l=document.createElement("link")
l.rel="icon"
l.href=url;(document.head||document.documentElement).appendChild(l)
iconLinks=[l]}}if(!look){setAll(null)
return}var img=new Image
img.onload=function(){try{var c=document.createElement("canvas")
c.width=c.height=64
var g=c.getContext("2d")
if(look.filter&&"filter"in g){g.filter=look.filter}g.drawImage(img,0,0,64,64)
g.filter="none"
for(var k=0;k<SPOTS.length&&look.colors.length;k++){spot(g,look,SPOTS[k][0],SPOTS[k][1],SPOTS[k][2],k)}setAll(c.toDataURL("image/png"))}catch(e){}}
img.src=iconBase}var DARK_CSS="html.sb-dark{--ink:#e3ecf0;--mute:#93a6af;--pale:#1b3a49;--edge:#25495a;--cyan-d:#5fd0f5;background:#0f1a20;color-scheme:dark}"+"html.sb-dark body{background:linear-gradient(90deg,#173444 0,#0f1a20 70px,#0f1a20 calc(100% - 70px),#173444 100%)}"+"html.sb-dark .box,html.sb-dark nav a,html.sb-dark input,html.sb-dark select,html.sb-dark textarea,html.sb-dark button,html.sb-dark .btn{background:#15242c}"+"html.sb-dark nav span.cur,html.sb-dark button.main,html.sb-dark .btn.main{background:var(--cyan);color:#fff;border-color:#0f1a20}"+"html.sb-dark .card{box-shadow:0 0 0 3px #0f1a20,0 0 0 5px var(--cyan)}"+"html.sb-dark .ok{color:#4cc46e}html.sb-dark .bad{color:#ef6b5b}"+"html.sb-dark #sbfx-panel,html.sb-dark #sbfx-btn{background:#15242c!important;color:#e3ecf0!important}"+"html.sb-dark #sbfx-btn{color:#5fd0f5!important}"
function setDark(on){var root=document.documentElement
if(on&&!document.getElementById("sbfx-dark")){var st=document.createElement("style")
st.id="sbfx-dark"
st.appendChild(document.createTextNode(DARK_CSS));(document.head||root).appendChild(st)}root.className=root.className.replace(/(^|\s)sb-dark(\s|$)/g," ").replace(/^\s+|\s+$/g,"")+(on?" sb-dark":"")}var panel=null,gear=null,outsideHooked=false
function row(label,name,note){var l=document.createElement("label")
l.style.cssText="display:block;margin:4px 0;padding:6px 0;min-height:32px;cursor:pointer;-webkit-tap-highlight-color:transparent"
var c=document.createElement("input")
c.type="checkbox"
c.checked=get(name)
c.style.cssText="width:20px;height:20px;margin:0 8px 0 0;vertical-align:middle"
c.onchange=function(){set(name,c.checked)}
l.appendChild(c)
l.appendChild(document.createTextNode(label))
if(note){var s=document.createElement("span")
s.style.cssText="display:block;margin-left:28px;color:#777;font-size:12px"
s.appendChild(document.createTextNode(note))
l.appendChild(s)}return l}function localRow(label,key,note){var l=row(label,"music",note),box=l.getElementsByTagName("input")[0],on=true
try{on=localStorage.getItem(key)!=="0"}catch(e){}box.checked=on
box.onchange=function(){try{localStorage.setItem(key,box.checked?"1":"0")}catch(e){}}
return l}function buildPanel(){if(isShop||panel||!document.body){return}var btn=document.createElement("button")
btn.type="button"
btn.title="Settings"
btn.id="sbfx-btn"
btn.appendChild(document.createTextNode("\u2699"))
btn.style.cssText="position:fixed;right:12px;bottom:12px;right:calc(12px + env(safe-area-inset-right,0px));bottom:calc(12px + env(safe-area-inset-bottom,0px));z-index:2147483001;width:48px;height:48px;padding:0;border-radius:24px;border:2px solid #34beed;background:#fff;color:#34beed;font:24px/1 Arial;cursor:pointer;box-shadow:0 2px 6px rgba(0,0,0,.2);touch-action:manipulation;-webkit-tap-highlight-color:transparent"
panel=document.createElement("div")
panel.id="sbfx-panel"
panel.style.cssText="display:none;position:fixed;right:12px;bottom:68px;right:calc(12px + env(safe-area-inset-right,0px));bottom:calc(68px + env(safe-area-inset-bottom,0px));z-index:2147483001;width:260px;max-width:calc(100vw - 24px);max-height:calc(100vh - 100px);overflow-y:auto;-webkit-overflow-scrolling:touch;box-sizing:border-box;padding:10px 14px;background:#fff;border:2px solid #34beed;border-radius:12px;font:15px Arial,sans-serif;color:#333;box-shadow:0 2px 10px rgba(0,0,0,.2)"
if(!outsideHooked){outsideHooked=true
document.addEventListener("click",function(e){if(panel&&panel.style.display!=="none"&&e.target!==gear&&!panel.contains(e.target)){panel.style.display="none"}},true)}var h=document.createElement("div")
h.style.cssText="font-weight:bold;color:#34beed;margin-bottom:4px"
h.appendChild(document.createTextNode("Settings"))
panel.appendChild(h)
panel.appendChild(row("Dark mode","dark","Dark background for this website."))
panel.appendChild(row("Music","music","Plays the Wii Shop music, with special tracks on some days."))
panel.appendChild(localRow("Button sounds","sbSounds","The Wii Shop's click sound on buttons and links."))
var list=todays()
for(var i=0;i<list.length;i++){panel.appendChild(row(list[i].label,list[i].name,list[i].note))}if(list.length){var n=document.createElement("div")
n.style.cssText="color:#777;font-size:11px;margin-top:6px"
n.appendChild(document.createTextNode("Today's effect also shows in the web shop."))
panel.appendChild(n)}btn.onclick=function(){panel.style.display=panel.style.display==="none"?"block":"none"}
document.body.appendChild(panel)
document.body.appendChild(btn)
gear=btn}function rebuildPanel(){if(!panel){return}var open=panel.style.display!=="none"
panel.parentNode.removeChild(panel)
gear.parentNode.removeChild(gear)
panel=gear=null
buildPanel()
if(open&&panel){panel.style.display="block"}}function scheduleMidnight(){if(fx){return}var t=new Date,next=new Date(t.getFullYear(),t.getMonth(),t.getDate()+1,0,0,5)
setTimeout(function(){var before=names()
today()
if(names()!==before){rebuildPanel()}apply()
scheduleMidnight()},next-t)}function names(){var l=todays(),s=[]
for(var i=0;i<l.length;i++){s.push(l[i].name)}return s.join(",")}function apply(){for(var i=0;i<EFFECTS.length;i++){var fxi=EFFECTS[i],on=fxi.when()&&get(fxi.name)
if(on&&!active[fxi.name]){active[fxi.name]=true
if(fxi.start){fxi.start()}}else if(!on&&active[fxi.name]){active[fxi.name]=false
if(fxi.stop){fxi.stop()}}}hookDoc(document)
decorateIcon()
if(!isShop){setDark(get("dark"))
if(get("music")){startMusic()}else{stopMusic()}}hook("apply",active)}window.shroomFX={get:get,set:set,effects:EFFECTS,today:function(){var l=todays(),out=[]
for(var i=0;i<l.length;i++){out.push({name:l[i].name,label:l[i].label,note:l[i].note})}return out},playing:function(){return!!audio&&!audio.paused}}
for(var u=0;u<UNLOCK.length;u++){document.addEventListener(UNLOCK[u],unlock,true)}function init(){buildPanel()
apply()
scheduleMidnight()}if(document.body){init()}else{document.addEventListener("DOMContentLoaded",init,false)}})();(function(){var FX=window.shroomFX
if(!FX||!FX.effects||!window.shroomWii){return}var PI=Math.PI,DEG=PI/180
function el(tag,css){var e=document.createElement(tag)
e.style.cssText=css
return e}function remove(e){if(e&&e.parentNode){e.parentNode.removeChild(e)}}function vw(){return window.innerWidth||document.documentElement.clientWidth||608}function vh(){return window.innerHeight||document.documentElement.clientHeight||456}(function(){var st=document.createElement("style")
st.type="text/css"
st.appendChild(document.createTextNode("html:after,html:before{content:none!important;display:none!important}"+".dot{font-variant:normal!important;text-transform:none!important}"));(document.getElementsByTagName("head")[0]||document.documentElement).appendChild(st)})()
function clamp(v){return v<0?0:v>1?1:v}function mul(m,c){return[clamp(m[0]*c[0]+m[1]*c[1]+m[2]*c[2]),clamp(m[3]*c[0]+m[4]*c[1]+m[5]*c[2]),clamp(m[6]*c[0]+m[7]*c[1]+m[8]*c[2])]}function filterOne(fn,a,c){var b,s,k
if(fn==="grayscale"){b=1-Math.min(1,a)
return mul([.2126+.7874*b,.7152-.7152*b,.0722-.0722*b,.2126-.2126*b,.7152+.2848*b,.0722-.0722*b,.2126-.2126*b,.7152-.7152*b,.0722+.9278*b],c)}if(fn==="sepia"){b=1-Math.min(1,a)
return mul([.393+.607*b,.769-.769*b,.189-.189*b,.349-.349*b,.686+.314*b,.168-.168*b,.272-.272*b,.534-.534*b,.131+.869*b],c)}if(fn==="saturate"){return mul([.213+.787*a,.715-.715*a,.072-.072*a,.213-.213*a,.715+.285*a,.072-.072*a,.213-.213*a,.715-.715*a,.072+.928*a],c)}if(fn==="hue-rotate"){k=Math.cos(a*DEG)
s=Math.sin(a*DEG)
return mul([.213+k*.787-s*.213,.715-k*.715-s*.715,.072-k*.072+s*.928,.213-k*.213+s*.143,.715+k*.285+s*.14,.072-k*.072-s*.283,.213-k*.213-s*.787,.715-k*.715+s*.715,.072+k*.928+s*.072],c)}if(fn==="brightness"){return[clamp(c[0]*a),clamp(c[1]*a),clamp(c[2]*a)]}if(fn==="contrast"){return[clamp((c[0]-.5)*a+.5),clamp((c[1]-.5)*a+.5),clamp((c[2]-.5)*a+.5)]}if(fn==="invert"){return[clamp(c[0]*(1-2*a)+a),clamp(c[1]*(1-2*a)+a),clamp(c[2]*(1-2*a)+a)]}return c}function parseFilter(text){var out=[],re=/([a-z-]+)\(\s*(-?[\d.]+)(%|deg)?\s*\)/g,m
while(m=re.exec(text||"")){out.push([m[1],m[3]==="%"?+m[2]/100:+m[2]])}return out}function filtered(chain,rgb){var c=[rgb[0]/255,rgb[1]/255,rgb[2]/255]
for(var i=0;i<chain.length;i++){c=filterOne(chain[i][0],chain[i][1],c)}return c}function css(c){return"rgb("+Math.round(c[0]*255)+","+Math.round(c[1]*255)+","+Math.round(c[2]*255)+")"}var WHITE=[255,255,255]
function isWhite(c){return Math.round(c[0]*255)===255&&Math.round(c[1]*255)===255&&Math.round(c[2]*255)===255}function block(text,selector){var i=(text||"").indexOf(selector+"{")
if(i<0){return""}var start=i+selector.length+1,depth=1,j=start
for(;j<text.length&&depth;j++){if(text.charAt(j)==="{"){depth++}else if(text.charAt(j)==="}"){depth--}}return text.substring(start,j-1)}function prop(decls,name){var m=new RegExp("(?:^|;)"+name+":([^;]*)").exec(decls||"")
return m?m[1]:""}function pageFilter(text){var m=/(?:^|\})html\{([^}]*)\}/.exec(text||"")
return m?parseFilter(prop(m[1],"filter")):[]}function bezier(x1,y1,x2,y2){return function(x){var t=x
for(var i=0;i<8;i++){var u=1-t,ex=3*x1*u*u*t+3*x2*u*t*t+t*t*t-x
var dx=3*x1*u*u+6*(x2-x1)*u*t+3*(1-x2)*t*t
if(Math.abs(ex)<1e-4||!dx){break}t-=ex/dx}var v=1-t
return 3*y1*v*v*t+3*y2*v*t*t+t*t*t}}function timing(name){var m=/cubic-bezier\(([^)]*)\)/.exec(name),p
if(m){p=m[1].split(",")
return bezier(+p[0],+p[1],+p[2],+p[3])}if(name==="linear"){return function(x){return x}}if(name==="ease-in"){return bezier(.42,0,1,1)}if(name==="ease-out"){return bezier(0,0,.58,1)}if(name==="ease-in-out"){return bezier(.42,0,.58,1)}return bezier(.25,.1,.25,1)}function parseTransform(text){var out={},re=/([a-zA-Z]+)\(([^)]*)\)/g,m,v,i
while(m=re.exec(text||"")){v=m[2].split(",")
for(i=0;i<v.length;i++){v[i]=parseFloat(v[i])||0}out[m[1]]=v}return out}function keyframes(text,name){var body=block(text,"@keyframes "+name),out=[],re=/([\d.%,\s]+)\{([^}]*)\}/g,m,offs,i
while(m=re.exec(body)){offs=m[1].split(",")
for(i=0;i<offs.length;i++){out.push([parseFloat(offs[i])/100,parseTransform(prop(m[2],"transform"))])}}out.sort(function(a,b){return a[0]-b[0]})
return out}var ID={rotate:[0],skewX:[0],skewY:[0],scale:[1,1],translate:[0,0]}
function offsetOf(tf){var r=(tf.rotate||ID.rotate)[0]*DEG,sx=(tf.skewX||ID.skewX)[0]*DEG,sy=(tf.skewY||ID.skewY)[0]*DEG
var sc=(tf.scale||ID.scale)[0],tr=tf.translate||ID.translate
return[tr[0]+vh()/4*(Math.sin(r)-Math.tan(sx)),(tr.length>1?tr[1]:0)+vw()/4*(Math.sin(r)+Math.tan(sy))-(sc-1)*vh()/2]}function sample(frames,ease,p){for(var i=1;i<frames.length;i++){if(p<=frames[i][0]){var a=frames[i-1],b=frames[i],q=ease((p-a[0])/(b[0]-a[0]||1))
var oa=offsetOf(a[1]),ob=offsetOf(b[1])
return[oa[0]+(ob[0]-oa[0])*q,oa[1]+(ob[1]-oa[1])*q]}}return offsetOf(frames[frames.length-1][1])}var offsets={},bodyReady=false
function nudge(who,x,y){var b=document.body,de=document.documentElement
if(!bodyReady){var cs=document.defaultView&&document.defaultView.getComputedStyle?document.defaultView.getComputedStyle(b,""):null
if(cs){b.style.padding=cs.marginTop+" "+cs.marginRight+" "+cs.marginBottom+" "+cs.marginLeft}b.style.margin="0"
b.style.position="relative"
if(de.scrollHeight<=de.clientHeight+1){de.style.overflow="hidden"}else{de.style.overflowX="hidden"}bodyReady=true}x=Math.round(x)
y=Math.round(y)
if(x||y){offsets[who]=[x,y]}else{delete offsets[who]}var tx=0,ty=0
for(var n in offsets){if(offsets.hasOwnProperty(n)){tx+=offsets[n][0]
ty+=offsets[n][1]}}if(b.style.left!==tx+"px"){b.style.left=tx+"px"}if(b.style.top!==ty+"px"){b.style.top=ty+"px"}}function animation(text,decls,who){var m=/^\s*(\w+)\s+([\d.]+)(m?s)\s+(cubic-bezier\([^)]*\)|[a-z-]+)\s+(infinite|\d+)/.exec(prop(decls,"animation"))
if(!m){return null}var frames=keyframes(text,m[1]),ms=+m[2]*(m[3]==="s"?1e3:1),ease=timing(m[4]),count=m[5]==="infinite"?0:+m[5]
var timer=null,t0=0,moves=false,i,k
var every=ms<1e3?35:100
for(i=0;i<frames.length;i++){for(k in frames[i][1]){if(frames[i][1].hasOwnProperty(k)){moves=true}}}if(!moves){return null}function stop(){clearInterval(timer)
timer=null
nudge(who,0,0)}return{start:function(){if(timer){return}t0=(new Date).getTime()
timer=setInterval(function(){var t=(new Date).getTime()-t0
if(count&&t>=count*ms){stop()
return}var o=sample(frames,ease,t%ms/ms)
nudge(who,o[0],o[1])},every)},stop:stop}}var bgOwner={}
function setBg(who,colour){if(colour){bgOwner[who]=colour}else{delete bgOwner[who]}var c=""
for(var n in bgOwner){if(bgOwner.hasOwnProperty(n)){c=bgOwner[n]}}document.body.style.backgroundColor=c}function vignette(chain,startPct,rgba){var cv=null
return{start:function(){if(cv){return}var w=vw(),h=vh(),scr=window.shroomFXScreen||{width:w,left:0},g,i,t,a,col
cv=el("canvas","position:fixed;left:0;top:0;width:"+w+"px;height:"+h+"px;z-index:-2")
cv.width=w
cv.height=h
document.body.appendChild(cv)
g=cv.getContext("2d")
var cx=scr.width/2-scr.left,cy=h/2,rx=scr.width/2*Math.SQRT2,ry=h/2*Math.SQRT2
g.save()
g.translate(cx,cy)
g.scale(1,ry/rx)
var grad=g.createRadialGradient(0,0,0,0,0,rx)
for(i=0;i<=20;i++){t=startPct/100+(1-startPct/100)*i/20
a=rgba[3]*i/20
col=filtered(chain,[rgba[0]*a+255*(1-a),rgba[1]*a+255*(1-a),rgba[2]*a+255*(1-a)])
if(i===0){grad.addColorStop(0,css(col))}grad.addColorStop(t,css(col))}g.fillStyle=grad
g.fillRect(-cx,-cy*rx/ry,w,h*rx/ry)
g.restore()},stop:function(){remove(cv)
cv=null}}}function stops(list){var out=[],parts=list.split(/,(?![^(]*\))/),i,m
for(i=0;i<parts.length;i++){m=/^\s*(.+?)\s+(-?[\d.]+)(?:px)?\s*$/.exec(parts[i])
out.push(m?[m[1],+m[2]]:[parts[i].replace(/^\s+|\s+$/g,""),null])}return out}function bar(decls){var box=null
return{start:function(){if(box){return}var h=parseFloat(prop(decls,"height"))||0,bottom=parseFloat(prop(decls,"bottom"))||0,border=prop(decls,"border-top"),bg=prop(decls,"background")
var w=vw(),g,m,s,x,i,bw=border?parseFloat(border)||0:0
box=el("canvas","position:fixed;left:0;top:"+(vh()-bottom-h-bw)+"px;width:"+w+"px;height:"+h+"px;z-index:-1"+(border?";border-top:"+border:""))
box.width=w
box.height=h
document.body.appendChild(box)
g=box.getContext("2d")
if(m=/^repeating-linear-gradient\(90deg,(.*)\)$/.exec(bg)){s=stops(m[1])
var period=s[s.length-1][1]
for(x=0;period>0&&x<w;x+=period){for(i=1;i<s.length;i++){if(s[i-1][0]!=="transparent"&&s[i-1][0]===s[i][0]&&s[i][1]>s[i-1][1]){g.fillStyle=s[i][0]
g.fillRect(x+s[i-1][1],0,s[i][1]-s[i-1][1],h)}}}}else if(m=/^linear-gradient\((.*)\)$/.exec(bg)){s=stops(m[1])
var lg=g.createLinearGradient(0,0,0,h)
for(i=0;i<s.length;i++){lg.addColorStop(s.length>1?i/(s.length-1):0,s[i][0])}g.fillStyle=lg
g.fillRect(0,0,w,h)}},stop:function(){remove(box)
box=null}}}var waiting=false
function nativeShop(){try{return window.shroomNativeAPI&&shroomNativeAPI.shop?new shroomNativeAPI.shop:null}catch(e){return null}}window.addEventListener("unload",function(){wait(false)},false)
function wait(on){if(on){try{if(typeof isConnectingPage==="function"&&isConnectingPage()){return}}catch(e){}var s=nativeShop()
try{if(s&&"beginWaiting"in s){s.beginWaiting()
waiting=true}}catch(e){}}else if(waiting){waiting=false
try{nativeShop().endWaiting()}catch(e){}}}function classLook(name,decls){var white=filtered(parseFilter(prop(decls,"filter")),WHITE),waits=prop(decls,"cursor")==="wait"
return{start:function(){if(!isWhite(white)){setBg(name,css(white))}if(waits){wait(true)}},stop:function(){setBg(name,"")
if(waits){wait(false)}}}}var looks={}
function lookFor(def){var text=def.css||"",parts=[],cls={},m,re,decls
var chain=pageFilter(text),white=filtered(chain,WHITE)
re=/html::(after|before)\{([^}]*)\}/g
while(m=re.exec(text)){decls=m[2]
var v=/radial-gradient\(ellipse at center,rgba\(0,0,0,0\) ([\d.]+)%,rgba\((\d+),(\d+),(\d+),([\d.]+)\) 100%\)/.exec(prop(decls,"background"))
if(v){parts.push(vignette(chain,+v[1],[+v[2],+v[3],+v[4],+v[5]]))}else if(prop(decls,"height")){parts.push(bar(decls))}}re=/(?:^|\})([^{}@]+)\{([^{}]*animation:[^{}]*)\}/g
while(m=re.exec(text)){var sel=m[1],c=/^html\.([\w-]+) /.exec(sel),anim=animation(text,m[2],def.name+":"+sel)
if(!anim){continue}if(c){cls[c[1]]=anim}else{parts.push(anim)}}re=/html\.([\w-]+)\{([^}]*)\}/g
while(m=re.exec(text)){cls[m[1]]=classLook(m[1],m[2])}var glitchFilter=""
if(m=/filter:([^;}]*var\(--sbg[^;}]*)/.exec(text)){glitchFilter=m[1]}return{white:white,parts:parts,cls:cls,glitchFilter:glitchFilter,start:function(){if(!isWhite(white)){setBg(def.name,css(white))}for(var i=0;i<parts.length;i++){parts[i].start()}},stop:function(){setBg(def.name,"")
for(var i=0;i<parts.length;i++){parts[i].stop()}for(var k in cls){if(cls.hasOwnProperty(k)){cls[k].stop()}}}}}function M3(fn,a){var b,k,s
if(fn==="grayscale"){b=1-Math.min(1,a)
return[.2126+.7874*b,.7152-.7152*b,.0722-.0722*b,.2126-.2126*b,.7152+.2848*b,.0722-.0722*b,.2126-.2126*b,.7152-.7152*b,.0722+.9278*b]}if(fn==="sepia"){b=1-Math.min(1,a)
return[.393+.607*b,.769-.769*b,.189-.189*b,.349-.349*b,.686+.314*b,.168-.168*b,.272-.272*b,.534-.534*b,.131+.869*b]}if(fn==="saturate"){return[.213+.787*a,.715-.715*a,.072-.072*a,.213-.213*a,.715+.285*a,.072-.072*a,.213-.213*a,.715-.715*a,.072+.928*a]}if(fn==="hue-rotate"){k=Math.cos(a*DEG)
s=Math.sin(a*DEG)
return[.213+k*.787-s*.213,.715-k*.715-s*.715,.072-k*.072+s*.928,.213-k*.213+s*.143,.715+k*.285+s*.14,.072-k*.072-s*.283,.213-k*.213-s*.787,.715-k*.715+s*.715,.072+k*.928+s*.072]}return null}var ID3=[1,0,0,0,1,0,0,0,1]
function q12(v){return Math.round(v*4096)}function passes(chain,scope){var out=[],started=false,i,fn,a,m,k,off
for(i=0;i<chain.length;i++){fn=chain[i][0]
a=chain[i][1]
m=M3(fn,a)
if(m){out.push("M,"+scope+","+map(m,q12).join(",")+",0,0,0")
started=true
continue}if(fn==="brightness"){k=a
off=0}else if(fn==="contrast"){k=a
off=.5-.5*a}else if(fn==="invert"){a=Math.min(1,a)
k=1-2*a
off=a}else if(fn==="opacity"){continue}else{continue}if(!started){out.push("M,"+scope+","+map(ID3,q12).join(",")+",0,0,0")
started=true}out.push("D,"+scope+","+q12(k)+","+q12(off))}return out}function map(a,f){var o=[],i
for(i=0;i<a.length;i++){o.push(f(a[i]))}return o}function tmul(m,n){return[m[0]*n[0]+m[2]*n[1],m[1]*n[0]+m[3]*n[1],m[0]*n[2]+m[2]*n[3],m[1]*n[2]+m[3]*n[3],m[0]*n[4]+m[2]*n[5]+m[4],m[1]*n[4]+m[3]*n[5]+m[5]]}function fnMatrix(name,v){var t
if(name==="rotate"){t=v[0]*DEG
return[Math.cos(t),Math.sin(t),-Math.sin(t),Math.cos(t),0,0]}if(name==="skewX"){return[1,0,Math.tan(v[0]*DEG),1,0,0]}if(name==="skewY"){return[1,Math.tan(v[0]*DEG),0,1,0,0]}if(name==="skew"){return[1,Math.tan((v[1]||0)*DEG),Math.tan(v[0]*DEG),1,0,0]}if(name==="scale"){return[v[0],0,0,v.length>1?v[1]:v[0],0,0]}if(name==="scaleX"){return[v[0],0,0,1,0,0]}if(name==="scaleY"){return[1,0,0,v[0],0,0]}if(name==="translate"){return[1,0,0,1,v[0],v.length>1?v[1]:0]}if(name==="translateX"){return[1,0,0,1,v[0],0]}if(name==="translateY"){return[1,0,0,1,0,v[0]]}return[1,0,0,1,0,0]}function fnList(text){var out=[],re=/([a-zA-Z-]+)\(([^)]*)\)/g,m,v,i
while(m=re.exec(text||"")){v=m[2].split(",")
for(i=0;i<v.length;i++){v[i]=(parseFloat(v[i])||0)/(/%\s*$/.test(v[i])?100:1)}out.push([m[1],v])}return out}function listMatrix(list){var m=[1,0,0,1,0,0],i
for(i=0;i<list.length;i++){m=tmul(m,fnMatrix(list[i][0],list[i][1]))}return m}function decompose(m){var r0=[m[0],m[1]],r1=[m[2],m[3]],sx,sy,skew,det=m[0]*m[3]-m[1]*m[2]
sx=Math.sqrt(r0[0]*r0[0]+r0[1]*r0[1])
r0=[r0[0]/sx,r0[1]/sx]
skew=r0[0]*r1[0]+r0[1]*r1[1]
r1=[r1[0]-skew*r0[0],r1[1]-skew*r0[1]]
sy=Math.sqrt(r1[0]*r1[0]+r1[1]*r1[1])
r1=[r1[0]/sy,r1[1]/sy]
skew/=sy
if(det<0){sx=-sx
r0=[-r0[0],-r0[1]]}return{tx:m[4],ty:m[5],sx:sx,sy:sy,skew:skew,angle:Math.atan2(r0[1],r0[0])}}function blend(a,b,q){var da=b.angle-a.angle
while(da>PI){da-=2*PI}while(da<-PI){da+=2*PI}var t=a.angle+da*q,c=Math.cos(t),s=Math.sin(t)
var m=[c,s,-s,c,a.tx+(b.tx-a.tx)*q,a.ty+(b.ty-a.ty)*q]
m=tmul(m,[1,0,a.skew+(b.skew-a.skew)*q,1,0,0])
return tmul(m,[a.sx+(b.sx-a.sx)*q,0,0,a.sy+(b.sy-a.sy)*q,0,0])}var IDENT={rotate:[0],skewX:[0],skewY:[0],skew:[0,0],scale:[1,1],scaleX:[1],scaleY:[1],translate:[0,0],translateX:[0],translateY:[0]}
function sameFns(a,b){if(a.length!==b.length){return false}for(var i=0;i<a.length;i++){if(a[i][0]!==b[i][0]){return false}}return true}function lerpList(a,b,q){var out=[],i,j,v
for(i=0;i<a.length;i++){v=[]
for(j=0;j<Math.max(a[i][1].length,b[i][1].length);j++){var x=j<a[i][1].length?a[i][1][j]:(IDENT[a[i][0]]||[0])[j]||0,y=j<b[i][1].length?b[i][1][j]:(IDENT[b[i][0]]||[0])[j]||0
v.push(x+(y-x)*q)}out.push([a[i][0],v])}return out}function frameDecls(text,name){var body=block(text,"@keyframes "+name),out=[],re=/([\d.%,\s]+)\{([^}]*)\}/g,m,offs,i
while(m=re.exec(body)){offs=m[1].split(",")
for(i=0;i<offs.length;i++){out.push([parseFloat(offs[i])/100,m[2]])}}out.sort(function(x,y){return x[0]-y[0]})
return out}function sampleList(frames,prop0,ease,p){for(var i=1;i<frames.length;i++){if(p<=frames[i][0]){var a=fnList(prop(frames[i-1][1],prop0)),b=fnList(prop(frames[i][1],prop0)),q=ease((p-frames[i-1][0])/(frames[i][0]-frames[i-1][0]||1))
if(sameFns(a,b)){return{list:lerpList(a,b,q)}}if(prop0==="transform"){return{matrix:blend(decompose(listMatrix(a)),decompose(listMatrix(b)),q)}}return{list:q<.5?a:b}}}return{list:fnList(prop(frames[frames.length-1][1],prop0))}}function filterChain(list){var o=[],i
for(i=0;i<list.length;i++){o.push([list[i][0],list[i][1][0]])}return o}function hexCol(s){var m=/rgba?\(\s*([\d.]+)\s*,\s*([\d.]+)\s*,\s*([\d.]+)\s*(?:,\s*([\d.]+))?/.exec(s),h,v
function h2(n){n=Math.max(0,Math.min(255,Math.round(n)))
return(n<16?"0":"")+n.toString(16)}if(m){return h2(+m[1])+h2(+m[2])+h2(+m[3])+h2(m[4]?+m[4]*255:255)}if(h=/#([0-9a-f]{3,6})/i.exec(s)){v=h[1].length===3?h[1].charAt(0)+h[1].charAt(0)+h[1].charAt(1)+h[1].charAt(1)+h[1].charAt(2)+h[1].charAt(2):h[1]
return v.toLowerCase()+"ff"}return"00000000"}function nativeMode(){var send=window.shroomFXNative,scr=window.shroomFXScreen,W=scr.width,H=456
var active={},classOn={},classAt={},vars=null,last="",lastSent=0,timer=null,waitCls=null
function animsOf(text){var out=[],re=/(?:^|\})([^{}@]+)\{([^{}]*animation:[^{}]*)\}/g,m,a,c
while(m=re.exec(text)){a=/^\s*(\w+)\s+([\d.]+)(m?s)\s+(cubic-bezier\([^)]*\)|[a-z-]+)\s+(infinite|\d+)/.exec(prop(m[2],"animation"))
if(!a){continue}c=/^html\.([\w-]+) /.exec(m[1])
out.push({frames:frameDecls(text,a[1]),ms:+a[2]*(a[3]==="s"?1e3:1),ease:timing(a[4]),count:a[5]==="infinite"?0:+a[5],prop:/filter:/.test(block(text,"@keyframes "+a[1]))?"filter":"transform",cls:c?c[1]:null})}return out}var t0=(new Date).getTime()
function look(){var now=(new Date).getTime(),all=[],page=[],tf=null,recs=[],i,k,def,text,m,re,an,p,s
for(i=0;i<FX.effects.length;i++){def=FX.effects[i]
if(!active[def.name]){continue}text=def.css||""
var cf=null
re=/html\.([\w-]+)\{([^}]*)\}/g
while(m=re.exec(text)){if(classOn[m[1]]&&prop(m[2],"filter")){cf=parseFilter(prop(m[2],"filter"))}}all=all.concat(cf||pageFilter(text))
an=animsOf(text)
for(k=0;k<an.length;k++){var A=an[k],start=A.cls?classAt[A.cls]:t0
if(A.cls&&!classOn[A.cls]){continue}var el=now-start
if(A.count&&el>=A.count*A.ms){continue}s=sampleList(A.frames,A.prop,A.ease,el%A.ms/A.ms)
if(A.prop==="filter"){all=all.concat(filterChain(s.list))}else{tf=s.matrix||listMatrix(s.list)}}if(vars&&/var\(--sbg/.test(text)){var fill=function(str){return str.replace(/var\(--sbg(\w),\s*([^)]*)\)/g,function(x,key,d){var u=/[a-z%]+$/.exec(d)
return vars[key]+(u?u[0]:"")})}
if(m=/transform:([^;}]*var\(--sbg[^;}]*)/.exec(text)){tf=listMatrix(fnList(fill(m[1])))}if(m=/filter:([^;}]*var\(--sbg[^;}]*)/.exec(text)){page=page.concat(parseFilter(fill(m[1])))}}re=/html::(after|before)\{([^}]*)\}/g
while(m=re.exec(text)){var decls=m[2],bg=prop(decls,"background"),v=/radial-gradient\(ellipse at center,rgba\(0,0,0,0\) ([\d.]+)%,(rgba?\([^)]*\)) 100%\)/.exec(bg)
if(v){recs.push("V,"+hexCol(v[2])+","+Math.round(+v[1]/100*4096))
continue}var h=parseFloat(prop(decls,"height"))||0,bottom=parseFloat(prop(decls,"bottom"))||0,border=prop(decls,"border-top"),bw=border?parseFloat(border)||0:0
if(!h){continue}var y1=H-bottom,y0=y1-h,P16=function(n){return Math.round(n*16)}
if(bw){recs.push("B,0,"+P16(y0-bw)+","+P16(W)+","+P16(y0)+","+hexCol(border)+","+hexCol(border))}if(p=/^repeating-linear-gradient\(90deg,(.*)\)$/.exec(bg)){var st=stops(p[1]),period=st[st.length-1][1],x,j
for(x=0;period>0&&x<W;x+=period){for(j=1;j<st.length;j++){if(st[j-1][0]!=="transparent"&&st[j-1][0]===st[j][0]&&st[j][1]>st[j-1][1]){recs.push("B,"+P16(x+st[j-1][1])+","+P16(y0)+","+P16(Math.min(W,x+st[j][1]))+","+P16(y1)+","+hexCol(st[j][0])+","+hexCol(st[j][0]))}}}}else if(p=/^linear-gradient\((.*)\)$/.exec(bg)){st=stops(p[1])
recs.push("B,0,"+P16(y0)+","+P16(W)+","+P16(y1)+","+hexCol(st[0][0])+","+hexCol(st[st.length-1][0]))}else if(bg){recs.push("B,0,"+P16(y0)+","+P16(W)+","+P16(y1)+","+hexCol(bg)+","+hexCol(bg))}}}var out=passes(all,"g").concat(passes(page,"p"))
if(tf){out.push("T,"+q12(tf[0])+","+q12(tf[1])+","+q12(tf[2])+","+q12(tf[3])+","+Math.round(tf[4]*16)+","+Math.round(tf[5]*16))}return"L|"+out.concat(recs).join(";")}function tick(){var s=look(),now=(new Date).getTime(),c=window.shroomFXRecording
if(s!==last||now-lastSent>1e3){send(s)
last=s
lastSent=now}if(c&&!c.parentNode){send("P|")
window.shroomFXRecording=null}}function run(){if(!timer){timer=setInterval(tick,40)}tick()}return{apply:function(a){var n
active={}
for(n in a){if(a.hasOwnProperty(n)&&a[n]){active[n]=true}}run()},cls:function(c,onOff){var i,m,def
classOn[c]=onOff
if(onOff){classAt[c]=(new Date).getTime()}if(!onOff){if(waitCls===c){waitCls=null
wait(false)}}else{for(i=0;i<FX.effects.length;i++){def=FX.effects[i]
if(!active[def.name]){continue}m=new RegExp("html\\."+c+"\\{([^}]*)\\}").exec(def.css||"")
if(m&&prop(m[1],"cursor")==="wait"){waitCls=c
wait(true)}}}tick()},vars:function(v){vars=v
tick()}}}var NATIVE=window.shroomFXNative&&window.shroomFXScreen?nativeMode():null
var on={}
window.shroomFXHook=function(kind,a,b){var name,l,k
if(kind==="canvas"){if(window.shroomFXCanvas){window.shroomFXCanvas(a)}return}if(!document.body){return}if(NATIVE){if(kind==="apply"){NATIVE.apply(a)}else if(kind==="class"){NATIVE.cls(a,b)}else if(kind==="vars"){NATIVE.vars(a)}return}if(kind==="apply"){for(var i=0;i<FX.effects.length;i++){name=FX.effects[i].name
if(!looks[name]){looks[name]=lookFor(FX.effects[i])}if(a[name]&&!on[name]){on[name]=true
looks[name].start()}else if(!a[name]&&on[name]){on[name]=false
looks[name].stop()}}}else if(kind==="class"){for(name in on){if(on.hasOwnProperty(name)&&on[name]&&(l=looks[name]).cls[a]){if(b){l.cls[a].start()}else{l.cls[a].stop()}}}}else if(kind==="vars"){nudge("sbg",+a.x,+a.y)
for(name in on){if(on.hasOwnProperty(name)&&on[name]&&(l=looks[name]).glitchFilter){k=l.glitchFilter.replace(/var\(--sbg(\w),\s*([^)]*)\)/g,function(all,key,def){var u=/[a-z%]+$/.exec(def)
return a[key]+(u?u[0]:"")})
var c=filtered(parseFilter(k),WHITE)
setBg("sbg",isWhite(c)?"":css(c))}}}}})();(function(){if(window.shroomFXMusic){return}window.shroomFXMusic=true
var S=window.shroomNativeAPI&&shroomNativeAPI.shop,shop=null
try{if(S){shop=new S
if(shop.setWallpaper("?V")!==3){shop=null}}}catch(e){shop=null}if(!shop||!window.shroomFXTracks){return}function q(s){try{return shop.setWallpaper(s)}catch(e){return-1}}var tracks=shroomFXTracks()
if(!tracks||!tracks.length||tracks.join(",")==="theme1,theme2"){return}if(document.cookie.indexOf("shroombrew_slow=1")!==-1){return}var choices=tracks.length>1?["album1119"]:shroomFXTrackChoices()
if(choices.length>1&&Math.random()<.5){choices=[choices[1],choices[0]]}var track=null,i
for(i=0;i<choices.length&&!track;i++){if(q("M|"+choices[i])===1){track=choices[i]}}if(!track){return}var rate=q("?F"),busy=false,since=0,failures=0,wait=0,request=null,stopped=false,loaded=false,slow=0
var LOW=8*rate
var CALM=4e3
var born=(new Date).getTime(),quietUntil=born+15e3
function now(){return(new Date).getTime()}function drop(){var x=request
request=null
busy=false
if(x){try{x.onreadystatechange=x.onerror=x.onabort=null}catch(e){}try{x.abort()}catch(e){}}}function tooSlow(){stopped=true
drop()
try{document.cookie="shroombrew_slow=1; path=/; max-age=3600; expires="+new Date(now()+36e5).toUTCString()}catch(e){}}function fail(){drop()
failures++
wait=now()+Math.min(15e3,500*Math.pow(2,Math.min(failures-1,5)))}function validBody(t,next,n){var prefix="A|"+next+"|"
if(typeof t!=="string"||t.length!==prefix.length+Math.ceil(n*2/3)*4){return false}return t.substring(0,prefix.length)===prefix&&/^[A-Za-z0-9+\/=]{8}$/.test(t.substring(t.length-8))}function arrived(x,next,n){if(request!==x||x.readyState!==4){return}var ok=false,t=""
request=null
busy=false
try{ok=x.status===200
if(ok){t=x.responseText}}catch(e){ok=false}try{x.onreadystatechange=x.onerror=x.onabort=null}catch(e){}if(ok&&validBody(t,next,n)){failures=wait=0
slow=now()-since>4e3?slow+1:0
q(t)
if(slow>1){tooSlow()}else if(q("?N")-q("?P")<LOW){pump()}}else{fail()}}function pump(){var time=now(),play,next,room,origin,n,x
if(stopped){return}if(busy){if(!loaded&&time-since>3500){tooSlow()}else if(time-since>12e3||time<since){slow++
if(slow>1){tooSlow()}else{fail()}}return}if(time<wait&&wait-time<2e4){return}next=q("?N")
play=q("?P")
room=play+q("?R")-next
if(next<0||room<rate){return}if(time<quietUntil&&next-play>LOW){return}origin=q("?O")
if(origin<0){origin=q("O|"+next)}if(origin<0||origin>4294967295||Math.floor(origin)!==origin){fail()
return}n=Math.min(room,rate)
busy=true
since=time
try{x=new XMLHttpRequest
request=x
x.open("GET","/shroombrew-bgm?t="+track+"&r="+rate+"&s="+(next-origin)+"&n="+n+"&a="+next,true)
x.onreadystatechange=function(){arrived(x,next,n)}
x.onerror=x.onabort=function(){if(request===x){fail()}}
x.send(null)}catch(e){fail()}}pump()
setInterval(pump,700)
setInterval(pump,5e3)
if(window.addEventListener){window.addEventListener("load",function(){loaded=true
quietUntil=now()+CALM},false)
window.addEventListener("unload",function(){stopped=true
drop()},false)}})()
