/* Called in place of "li r0,1" at the end of Setting::draw's wallpaper
   switch: draws the overlays, then does what that instruction did. */
	.section .text.start,"ax"
	.globl fx_after
fx_after:
	stwu 1,-16(1)
	mflr 0
	stw 0,20(1)
	bl fx_overlays
	lwz 0,20(1)
	mtlr 0
	addi 1,1,16
	li 0,1
	blr

	.section .note.GNU-stack,"",@progbits
