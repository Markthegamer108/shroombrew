/* Made by texts.py. */
#ifndef TEXTS_H
#define TEXTS_H
#define TEXT_H 34
#define TEXT_CHARS "SB-0123456789 ()"
#define TEXT_LANGS 10
enum { T_TITLE, T_WAIT, T_INSTALL, T_DONE, T_CODE, T_KEPT, T_431, T_432, T_433, T_434, T_435, T_436, T_COUNT };
typedef struct { unsigned int at; unsigned short w; } text_pic;
extern const text_pic text_pics[];
extern const unsigned int text_size, text_packed_size;
extern const unsigned char text_packed[];
#endif
