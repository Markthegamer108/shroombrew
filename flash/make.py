"""make.py: write flash.json (the shop's Flash titles) and collect their movies and icons next to it. Run again after changing a game."""
import json, pathlib, shutil, calendar
H = pathlib.Path(__file__).resolve().parent; T = H.parent.parent/'flash-test-20261224'
ADDED = calendar.timegm((2026, 12, 26, 12, 0, 0))
KADO = 'First released on KadoKado, Motion Twin\'s arcade site.'
LICENSE = 'Made by Motion Twin and shared by them under the license CC BY-NC-SA 4.0 (creativecommons.org/licenses/by-nc-sa/4.0). Changed for the Wii by Shroombrew: Wii Remote controls, English text and a saved best score. The changed source code is on GitHub: Markthegamer108/wii-shroombrew-channel, folder flash.'
SP = {'b': 'space', '1': 'space', '2': 'space'}
G = [
 ('hammerfest', 'H', 'Hammerfest', '', 'Platformer', 'Igor the snowman climbs down a deep cave with a bag full of bombs.',
  'Igor the snowman wants his nose back, and it is at the bottom of a very deep cave. Drop bombs to freeze the fruit living there, then push the frozen fruit off the ledges. Every level goes one floor deeper, with hidden items and quests to find on the way.',
  '+Control Pad: walk. A or Up: jump. B: drop a bomb or kick it. +: pause. -: map.', {'a': 'up', 'b': 'space', 'plus': 'p', 'minus': 'c', '1': 'd', '2': 'm'}),
 ('iron-chouquette', 'I', 'Iron Chouquette', 'ironchouquette', 'Shooter', 'A space shooter where every new weapon is also a bomb.',
  'Fly through waves of strange enemies and pick up their weapons. In a tight spot you can give up your last weapon for one big blast.',
  '+Control Pad: fly. B: shoot. A: give up a weapon for a blast.', dict(SP, a='ctrl')),
 ('k-slash', 'K', 'K-Slash', 'kslash', 'Action', 'A small ninja, a bamboo forest and only so many blades.',
  'Jump from ledge to ledge through a bamboo forest and throw your blades at whatever lives there. They run out, so make each one count.',
  '+Control Pad: run and jump, Up again in the air jumps twice. B: throw a blade.', dict(SP, a='up')),
 ('oursouinvader', 'O', 'Oursouinvader', 'oursouinvader', 'Shooter', 'A sea urchin against rows and rows of crabs.',
  'The crabs are coming down, row after row, and only one sea urchin stands in their way. Shoot them before they reach the sea floor.',
  '+Control Pad: move. B: shoot.', SP),
 ('paradice', 'P', 'Paradice', 'paradice', 'Puzzle', 'Push blocks of ice together on a frozen beach.',
  'It is freezing on this beach. Push new ice blocks up from below and join blocks of one color before the pile gets too high.',
  'Left and Right: turn the row of ice. Up or B: push it up.', SP),
 ('flushee', 'F', 'Flushee', 'flushee', 'Puzzle', 'Push little monsters into the pile, four of a kind go pop.',
  'Every row can be pushed. Slide your little monster in from the side and bring four of one kind together. Your moves are limited.',
  'Point at a row and press A.', SP),
 ('kaskade-2', 'C', 'Kaskade 2', 'kaskade2', 'Puzzle', 'Clear big groups of blocks with only a few turns.',
  'Pick a group of blocks of one color and it is gone, and the rest slides down. Big groups score much more, and you only get a few turns.',
  'Point at blocks of one color and press A.', SP),
 ('safari', 'S', 'Safari', 'safari', 'Shooter', 'Drive a jeep through the jungle and shoot what comes flying.',
  'Your jeep has a cannon on the back, and the sky is full of flying creatures. Keep driving, aim well and watch your ammunition.',
  'Left and Right: drive. Point and hold A: shoot.', SP),
 ('alphabounce', 'B', 'Alphabounce', 'alphabounce', 'Arcade', 'Break bricks and catch 26 bonuses, one for every letter.',
  'A brick breaker with a bonus for every letter of the alphabet, from Attract to Zeal. Some help you, some really do not.',
  'Point to move the pad. A or B: launch the ball.', SP),
 ('punchin', 'U', "Punchin'", 'punchin', 'Sports', 'Dodge, then hit back.',
  'A boxing match against ever tougher opponents. Watch their gloves, step aside at the right moment and hit back right away for a counter.',
  'Left and Right: dodge. B: punch.', SP),
 ('mini-race', 'M', 'Mini-Race', 'minirace', 'Racing', 'Toy cars on a track painted on the floor.',
  'Somebody painted a race track on the wooden floor. Hold the trigger to speed up, but let go before the bends or your toy car flies off.',
  'B: go faster.', SP),
 ('razor', 'R', 'Razor', 'razor', 'Puzzle', 'Slice long lines of little monsters.',
  'A saw blade waits below a wall of little monsters. Send it up through monsters of one color: the longer the slice, the higher the score. With cartoon blood.',
  'Left and Right: move the blade. Up: slice.', SP),
 ('spirale', 'W', 'Spirale', 'spirale', 'Puzzle', 'Stop the marbles before they reach the middle.',
  'A long row of marbles rolls along a spiral track. Shoot marbles into it, join the same colors and clear the track before the row gets to the end.',
  'Point and press A to shoot.', SP),
 ('digestomax', 'D', 'Digestomax', 'digestomax', 'Puzzle', 'A hungry bird that eats fruit and puts it back elsewhere.',
  'This bird eats any fruit it stands on and can put it back somewhere else. Use that to bring fruits of one kind together.',
  'Left, Right and Down: walk and eat. B: put back what you ate.', SP),
 ('atlanteine', 'A', 'Atlanteine', 'atlanteine', 'Puzzle', 'Roll across sinking islands and find the way out.',
  'Roll from island to island, push stones out of your way and reach the exit before the time is up. Falling into the water ends the trip.',
  '+Control Pad: roll and push stones.', SP),
]
(H/'flash').mkdir(exist_ok=True); (H/'icons').mkdir(exist_ok=True); out = []
for slug, l, name, sid, genre, short, long, keys, buttons in G:
    src = T/'hammerfest/hammerfest.swf' if not sid else T/f'kadokado/swf/{sid}.swf'
    shutil.copy(src, H/'flash'/f'{slug}.swf'); shutil.copy(T/f'kadokado/icons/{sid or slug}.png', H/'icons'/f'{slug}.png'); n = src.stat().st_size
    first = 'First released in 2006 as a browser game.' if not sid else KADO
    lic = LICENSE if sid else LICENSE.replace('Wii Remote controls, English text and a saved best score', 'Wii Remote controls, saved progress, and no online account needed')
    out.append({'slug': slug, 'name': name, 'author': 'Motion Twin', 'category': 'Flash', 'version': '1.0', 'flash': True, 'price': 0, 'genre': genre, 'players': 'For 1 player', 'controllers': ['RvlCtrl'],
      'description': {'short': short, 'long': f'{long}\n\n{keys}\n\n{first} {lic}'}, 'release_date': ADDED, 'added': ADDED,
      'url': {'zip': f'flash/{slug}.swf', 'icon': ''}, 'size': n + 11_400_000, 'file_size': {'zip_compressed': n, 'zip_uncompressed': n},
      'shop': {'title_id': '00010001%08X' % int.from_bytes(b'SFX'+l.encode(), 'big'), 'title_version': 1, 'contents_size': n + 11_400_000},
      'flash_settings': {'quality': 'medium', 'saves': [sid or slug], 'buttons': buttons}})
(H/'flash.json').write_text(json.dumps(out, ensure_ascii=False, indent=1)+'\n'); print(len(out))
