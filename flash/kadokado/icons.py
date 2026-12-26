"""icons.py: shop icons (4:3; the channel banner takes the middle) cut from the makers' own pictures and the running games; PICTURES is the folder with clean game screens"""
import sys
from PIL import Image
P=sys.argv[1]; k=1280/306
# game: (picture, left, top, width) ; the height is 3/4 of it. Screens are measured on a 306 px wide overview
L={'hammerfest':('hammerfest-0',119,63,127),'oursouinvader':('oursouinvader-2',60,2,110),'paradice':('paradice-2',50,8,150),'flushee':('flushee-0',72,14,110),
'kaskade2':('kaskade2-1',85,40,140),'safari':('safari-1',120,95,125),'punchin':('punchin-2',85,14,120),'alphabounce':('alphabounce-1',8,2,85),'atlanteine':('games/Atlanteine/sc.gif',0,0,88),
'minirace':('games/Mini-race/sc.gif',0,0,88),'razor':('games/Razor/sc/sc0.jpg',35,0,141),'spirale':('games/Spirale/sc/sc0.jpg',0,20,300),
'digestomax':('games/Digestomax/sc.jpg',10,0,141),'ironchouquette':('games/IronChouquette/logo.jpg',0,14,100),'kslash':('games/kslash/gfx/teaser.jpg',0,13,100)}
for n,(p,x,y,w) in L.items():
    s=1 if '/' in p else k; im=Image.open(p if '/' in p else f'{P}/{p}.png').convert('RGB')
    im.crop([round(v*s) for v in (x,y,x+w,y+w*.75)]).resize((160,120),Image.LANCZOS).save(f'icons/{n}.png',optimize=True)
