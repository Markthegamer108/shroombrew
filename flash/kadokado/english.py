"""english.py: put the few French words of the chosen games into English and switch their test output off (edits games/, run once)"""
import pathlib, sys
R = [
 ('Oursouinvader/src/Game.mt', '"VAGUE "', '""'),  # the font of this game has no W
 ('safari/class/Game.mt', '" Attaque imminente ", "Préparez-vous pour l\'assaut !"', '" They are coming ", "Get ready for the attack!"'),
 ('safari/class/Game.mt', '" Veuillez patienter... "', '" Mission over "'),
 ('Mini-race/src/Game.hx', 'TOUR DE FURIEUX!', 'FURIOUS LAP!'), ('Mini-race/src/Game.hx', 'TOUR RAPIDE!', 'FAST LAP!'), ('Mini-race/src/Game.hx', 'TOUR PARFAIT!', 'PERFECT LAP!'),
 ('punchin/src/Boxer.hx', 'Contre Attaque', 'Counter'),
 ('Alphabounce/src/Game.hx', '"NIVEAU "', '"LEVEL "'),
 ('Digestomax/src/Game.hx', 'FL_TEST =\t\ttrue', 'FL_TEST =\t\tfalse'),
 ('Razor/src/Game.hx', 'ORGIE DANS LE SANG!', 'BLOODBATH!'), ('Razor/src/Game.hx', 'MONSTRUEUX!', 'MONSTROUS!'), ('Razor/src/Game.hx', 'ARCHI-GORE!', 'SUPER GORE!'),
 ('tubulo/src/Game.hx', '"niveau "', '"Level "'),
]
NAMES = ['ATTRACT', 'BLAST SHIELD', 'CATCH', 'DIMINISH', 'EXTENSION', 'FLAME', 'GLACIER', 'HALO', 'INVERSION', 'JAVELIN', 'KAMIKAZE', 'LASER', 'MULTI-BALL', 'NERVOUS', 'OPEN', 'PROTECTION', 'QUASAR', 'REDUCED SPEED', 'SAFETY BALL', 'TIME', 'UNIFICATION', 'VIBRATION', 'WHISKY', 'XENOPHOBIA', 'YOYO', 'ZEAL']  # one bonus per letter, so each keeps its first letter
for f, a, b in R:
    p = pathlib.Path('games')/f; s = p.read_bytes()
    for enc in ('latin1', 'utf8'):
        if a.encode(enc) in s: p.write_bytes(s.replace(a.encode(enc), b.encode(enc))); break
    else: print('missing', f, a)

p = pathlib.Path('games/Alphabounce/src/Option.hx'); s = p.read_text('latin1'); a = s.index('NAMES = ['); b = s.index(']', a)
p.write_text(s[:a] + 'NAMES = [' + ', '.join('"%s"' % n for n in NAMES) + s[b:], 'latin1')
