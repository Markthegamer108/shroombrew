"""texts.py OUT.c: the update screen's lines, drawn with a real font for each language of the Wii.
Every line is a 4-bit picture, all of them packed with zlib. Font: Noto Sans CJK (SIL Open Font License)."""
import sys, zlib
from PIL import Image, ImageDraw, ImageFont
F = '/usr/share/fonts/noto-cjk/NotoSansCJK-Medium.ttc'; FACE = {'ja': 0, 'ko': 1, 'zh-cn': 2, 'zh-tw': 3}
# the order of the Wii's language setting
LANGS = ['ja', 'en', 'de', 'fr', 'es', 'it', 'nl', 'zh-cn', 'zh-tw', 'ko']
NAMES = ['T_TITLE', 'T_WAIT', 'T_INSTALL', 'T_DONE', 'T_CODE', 'T_KEPT', 'T_431', 'T_432', 'T_433', 'T_434', 'T_435', 'T_436']
T = {
 'en': ['Updating the Wii Shop Channel', 'Please do not turn off your Wii.', 'Installing. Please do not turn off your Wii.', 'Done. The shop is starting again.', 'Error Code:', 'Your shop has not been changed. Press A to open it.',
        'Your Wii could not connect to the internet.', 'The update could not be downloaded.', 'The update arrived damaged.', 'The update was not signed by Shroombrew.', 'There is not enough memory for the update.', 'The update could not be installed.'],
 'de': ['Der Wii-Shop-Kanal wird aktualisiert', 'Bitte schalte deine Wii nicht aus.', 'Wird installiert. Bitte schalte deine Wii nicht aus.', 'Fertig. Der Shop startet neu.', 'Fehlercode:', 'Dein Shop wurde nicht verändert. Drücke A, um ihn zu öffnen.',
        'Deine Wii konnte keine Internetverbindung herstellen.', 'Das Update konnte nicht geladen werden.', 'Das Update kam beschädigt an.', 'Das Update wurde nicht von Shroombrew signiert.', 'Für das Update ist nicht genug Speicher frei.', 'Das Update konnte nicht installiert werden.'],
 'fr': ['Mise à jour de la chaîne boutique Wii', "N'éteignez pas votre Wii.", "Installation en cours. N'éteignez pas votre Wii.", 'Terminé. La boutique redémarre.', "Code d'erreur :", "Votre boutique n'a pas été modifiée. Appuyez sur A pour l'ouvrir.",
        "Votre Wii n'a pas pu se connecter à Internet.", "La mise à jour n'a pas pu être téléchargée.", 'La mise à jour reçue est endommagée.', "La mise à jour n'est pas signée par Shroombrew.", "Il n'y a pas assez de mémoire pour la mise à jour.", "La mise à jour n'a pas pu être installée."],
 'es': ['Actualizando el Canal Tienda Wii', 'No apagues la Wii.', 'Instalando. No apagues la Wii.', 'Listo. La tienda se está reiniciando.', 'Código de error:', 'Tu tienda no ha cambiado. Pulsa A para abrirla.',
        'Tu Wii no pudo conectarse a Internet.', 'No se pudo descargar la actualización.', 'La actualización llegó dañada.', 'La actualización no está firmada por Shroombrew.', 'No hay memoria suficiente para la actualización.', 'No se pudo instalar la actualización.'],
 'it': ['Aggiornamento del Canale Wii Shop', 'Non spegnere la Wii.', 'Installazione in corso. Non spegnere la Wii.', 'Fatto. Il negozio si sta riavviando.', 'Codice errore:', 'Il tuo negozio non è stato modificato. Premi A per aprirlo.',
        'La Wii non è riuscita a connettersi a Internet.', "Non è stato possibile scaricare l'aggiornamento.", "L'aggiornamento è arrivato danneggiato.", "L'aggiornamento non è firmato da Shroombrew.", "Non c'è abbastanza memoria per l'aggiornamento.", "Non è stato possibile installare l'aggiornamento."],
 'nl': ['Het Wii Shop-kanaal wordt bijgewerkt', 'Zet je Wii niet uit.', 'Bezig met installeren. Zet je Wii niet uit.', 'Klaar. De winkel start opnieuw.', 'Foutcode:', 'Je winkel is niet veranderd. Druk op A om hem te openen.',
        'Je Wii kon geen verbinding maken met internet.', 'De update kon niet worden gedownload.', 'De update is beschadigd aangekomen.', 'De update is niet door Shroombrew ondertekend.', 'Er is niet genoeg geheugen voor de update.', 'De update kon niet worden geïnstalleerd.'],
 'ja': ['Wiiショッピングチャンネルを更新しています', 'Wiiの電源を切らないでください。', 'インストール中です。Wiiの電源を切らないでください。', '完了しました。ショップを再起動します。', 'エラーコード：', 'ショップは変更されていません。Aボタンを押すと開きます。',
        'Wiiがインターネットに接続できませんでした。', '更新をダウンロードできませんでした。', '更新のデータが壊れていました。', '更新にShroombrewの署名がありません。', '更新に必要なメモリーが足りません。', '更新をインストールできませんでした。'],
 'ko': ['Wii 쇼핑 채널을 업데이트하고 있습니다', 'Wii의 전원을 끄지 마십시오.', '설치 중입니다. Wii의 전원을 끄지 마십시오.', '완료되었습니다. 쇼핑 채널을 다시 시작합니다.', '에러 코드:', '쇼핑 채널은 변경되지 않았습니다. A 버튼을 누르면 열립니다.',
        'Wii가 인터넷에 연결하지 못했습니다.', '업데이트를 다운로드하지 못했습니다.', '업데이트가 손상된 상태로 도착했습니다.', 'Shroombrew가 서명한 업데이트가 아닙니다.', '업데이트에 필요한 메모리가 부족합니다.', '업데이트를 설치하지 못했습니다.'],
 'zh-cn': ['正在更新Wii购物频道', '请不要关闭Wii的电源。', '正在安装。请不要关闭Wii的电源。', '更新完成。商店正在重新启动。', '错误代码：', '商店没有任何改动。按A打开商店。',
        'Wii无法连接到互联网。', '无法下载更新。', '收到的更新已损坏。', '此更新没有Shroombrew的签名。', '内存不足，无法更新。', '无法安装更新。'],
 'zh-tw': ['正在更新Wii購物頻道', '請不要關閉Wii的電源。', '正在安裝。請不要關閉Wii的電源。', '更新完成。商店正在重新啟動。', '錯誤代碼：', '商店沒有任何變更。按A開啟商店。',
        'Wii無法連線到網際網路。', '無法下載更新。', '收到的更新已損毀。', '此更新沒有Shroombrew的簽章。', '記憶體不足，無法更新。', '無法安裝更新。'],
}
DIGITS = 'SB-0123456789 ()'
data = bytearray(); index = []
def add(text, face, size, limit):
    while True:
        f = ImageFont.truetype(F, size, index=face); w = int(f.getlength(text)) + 4
        if w <= limit: break
        size -= 1
    w += w & 1; h = 34; im = Image.new('L', (w, h)); ImageDraw.Draw(im).text((2, h - 9), text, fill=255, font=f, anchor='ls')
    index.append((len(data), w)); p = im.tobytes()
    data.extend((p[i] >> 4) << 4 | p[i + 1] >> 4 for i in range(0, len(p), 2))
for l in LANGS:
    assert len(T[l]) == len(NAMES)
    for n, t in enumerate(T[l]): add(t, FACE.get(l, 2), 28 if n == 0 else 21, 584)
for c in DIGITS: add(c, 2, 21, 99)
z = zlib.compress(bytes(data), 9); print(len(data), '->', len(z))
o = ['/* Made by texts.py. */', '#include "texts.h"', 'const text_pic text_pics[] = {%s};' % ','.join('{%d,%d}' % x for x in index), 'const unsigned int text_size = %d, text_packed_size = %d;' % (len(data), len(z)), 'const unsigned char text_packed[] = {%s};' % ','.join(map(str, z))]
open(sys.argv[1] + '.c', 'w').write('\n'.join(o) + '\n')
open(sys.argv[1] + '.h', 'w').write('/* Made by texts.py. */\n#ifndef TEXTS_H\n#define TEXTS_H\n#define TEXT_H 34\n#define TEXT_CHARS "%s"\n#define TEXT_LANGS %d\nenum { %s, T_COUNT };\ntypedef struct { unsigned int at; unsigned short w; } text_pic;\nextern const text_pic text_pics[];\nextern const unsigned int text_size, text_packed_size;\nextern const unsigned char text_packed[];\n#endif\n' % (DIGITS, len(LANGS), ', '.join(NAMES)))
