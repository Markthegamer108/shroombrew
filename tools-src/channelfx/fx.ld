/* The code goes right after the channel's stack; patch_dol.py moves the
   start of the heap past it. Channel functions by address (main.sel). */
OUTPUT_FORMAT("elf32-powerpc")
ENTRY(fx_after)
SECTIONS {
	. = 0x805069C0;
	.text : { *(.text.start) *(.text*) }
	.rodata : { *(.rodata*) *(.sdata2*) *(.sbss2*) }
	.data : { *(.data*) *(.sdata*) *(.sbss*) *(.bss*) *(COMMON) . = ALIGN(32); }
	__fx_end = .;
	/DISCARD/ : { *(.comment) *(.eh_frame*) *(.gnu.attributes) }
}
GXClearVtxDesc = 0x801db330;  GXInvalidateVtxCache = 0x801db7a0; GXInvalidateTexAll = 0x801de5a0;
GXSetVtxDesc = 0x801daee0;    GXSetVtxAttrFmt = 0x801db370;      GXSetNumChans = 0x801dd9d0;
GXSetChanCtrl = 0x801dda00;   GXSetNumTexGens = 0x801dba00;      GXSetTexCoordGen2 = 0x801db7b0;
GXSetNumIndStages = 0x801deff0; GXSetNumTevStages = 0x801df770;  GXSetTevDirect = 0x801df010;
GXSetTevColorIn = 0x801df170; GXSetTevAlphaIn = 0x801df1b0;      GXSetTevColorOp = 0x801df1f0;
GXSetTevAlphaOp = 0x801df250; GXSetTevOrder = 0x801df610;        GXSetTevKColor = 0x801df380;
GXSetTevKColorSel = 0x801df3e0; GXSetTevKAlphaSel = 0x801df430;  GXSetTevColor = 0x801df2b0;
GXSetTevSwapMode = 0x801df480; GXSetTevSwapModeTable = 0x801df4c0; GXSetBlendMode = 0x801dfc40;
GXSetZMode = 0x801dfcf0;      GXSetAlphaCompare = 0x801df540;    GXSetCullMode = 0x801dc840;
GXSetClipMode = 0x801e06b0;   GXSetColorUpdate = 0x801dfc90;     GXSetAlphaUpdate = 0x801dfcc0;
GXLoadTexObj = 0x801de3a0;    GXInitTexObj = 0x801ddca0;         GXInitTexObjLOD = 0x801ddf00;
GXBegin = 0x801dc550;         GXSetTexCopySrc = 0x801dc920;      GXSetTexCopyDst = 0x801dc990;
GXCopyTex = 0x801dd1c0;       GXPixModeSync = 0x801dbf50;        GXGetViewportv = 0x801e0560;
GXGetProjectionv = 0x801e0220; DCFlushRange = 0x801c4560;        SCGetAspectRatio = 0x801fda80;
getProjectionRect4x3 = 0x800141c0; getProjectionRect16x9 = 0x800141f0;
GetBrowser = 0x80018380;      GetWindow = 0x80022810;            drawTexture = 0x800244d0;
OSGetMEM2ArenaLo = 0x801c3f90; DCInvalidateRange = 0x801c4530; GXSetCopyFilter = 0x801dce70;
OSDisableInterrupts = 0x801c8d30; OSRestoreInterrupts = 0x801c8d70;
/* nw4r::snd::SoundArchive::ConvertLabelStringToSoundId; ipl::snd's call of
   SoundHandle::Pause on the music (pauseOnBGM/pauseOffBGM) */
ConvertLabelStringToSoundId = 0x80199cb0; BgmHandlePause = 0x80025860;
