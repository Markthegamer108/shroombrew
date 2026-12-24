"""Draws the Shroombrew logo (the mushroom with a face) and its icons.

  python make_favicon.py OUTPUT_FOLDER      (needs rsvg-convert and Pillow)

Original artwork. Small sizes use a bolder drawing; 16 px leaves the mouth out.
"""
import io,os,subprocess,sys
from PIL import Image
CAP='''<path d="M170 262 H342 V398 Q342 452 288 452 H224 Q170 452 170 398 Z" fill="#fdfdf8" stroke="#146186" stroke-width="18"/>
<path d="M300 262 H333 V398 Q333 443 288 443 H276 Q300 430 300 398 Z" fill="#cfdde7"/>
<path d="M44 262 C44 140 132 54 256 54 C380 54 468 140 468 262 Q468 282 448 282 H64 Q44 282 44 262 Z" fill="#34beed" stroke="#146186" stroke-width="18" stroke-linejoin="round"/>
<path d="M54 246 H458 V262 Q458 272 448 272 H64 Q54 272 54 262 Z" fill="#178ac0"/>
<g fill="#fff" stroke="#178ac0" stroke-width="5"><circle cx="256" cy="126" r="40"/><circle cx="150" cy="198" r="29"/><circle cx="362" cy="194" r="32"/></g>
'''
FACE='''<g fill="#146186"><rect x="214" y="322" width="18" height="38" rx="9"/><rect x="276" y="322" width="18" height="38" rx="9"/></g>
<path d="M234 380 Q255 393 276 380" fill="none" stroke="#146186" stroke-width="11" stroke-linecap="round"/>
'''
# Small sizes: wider stem, thicker eyes and mouth, two dots fewer details, so the face stays readable
SMALL='''<path d="M126 250 H386 V404 Q386 484 306 484 H206 Q126 484 126 404 Z" fill="#fdfdf8" stroke="#146186" stroke-width="30"/>
<path d="M28 236 C28 112 124 28 256 28 C388 28 484 112 484 236 Q484 268 452 268 H60 Q28 268 28 236 Z" fill="#34beed" stroke="#146186" stroke-width="30" stroke-linejoin="round"/>
<g fill="#fff"><circle cx="256" cy="110" r="46"/><circle cx="132" cy="186" r="34"/><circle cx="380" cy="186" r="34"/></g>
<g fill="#146186"><rect x="186" y="312" width="42" height="70" rx="21"/><rect x="284" y="312" width="42" height="70" rx="21"/></g>
%s'''
MOUTH='<path d="M212 418 Q256 446 300 418" fill="none" stroke="#146186" stroke-width="26" stroke-linecap="round"/>'
def svg(b,bg=''): return f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512">\n{bg}{b}</svg>\n'
def png(s,n): return Image.open(io.BytesIO(subprocess.run(['rsvg-convert','-w',str(n),'-h',str(n)],input=s.encode(),stdout=subprocess.PIPE,check=True).stdout)).convert('RGBA')
O=(sys.argv[1] if len(sys.argv)>1 else 'out')+'/'
os.makedirs(O,exist_ok=True)
big=svg(CAP+FACE); small=svg(SMALL%MOUTH)
av=svg('<g transform="translate(256 262) scale(.80) translate(-256 -262)">\n'+CAP+FACE+'</g>','<rect width="512" height="512" fill="#e4f4fb"/>\n')
open(O+'logo.svg','w').write(big); open(O+'logo-small.svg','w').write(small)
png(big,512).save(O+'favicon-512.png',optimize=True); png(small,192).save(O+'favicon-192.png',optimize=True)
png(small,32).save(O+'favicon-32.png',optimize=True); png(av,180).convert('RGB').save(O+'apple-touch-icon.png',optimize=True)
png(av,1024).convert('RGB').save(O+'server-icon.png',optimize=True)
TINY=svg((SMALL%'').replace('x="186" y="312" width="42" height="70" rx="21"','x="176" y="320" width="48" height="80" rx="12"').replace('x="284" y="312" width="42" height="70" rx="21"','x="288" y="320" width="48" height="80" rx="12"'))
ic=[png(TINY if n==16 else small,n) for n in(16,24,32,48,64)]
ic[-1].save(O+'favicon.ico',sizes=[(i.width,i.width) for i in ic],append_images=ic[:-1])
