#pragma once
int touch_init(int, int);
int touch_initialize(int);
int touch_virtual_ready(int);
int touch_down_on(int, int, int, int, int);
int touch_move_on(int, int, int, int, int);
int touch_up_on(int, int);
int touch_swipe_on(int, int, int, int, int, int, int, int);
int touch_swipe_bezier_on(int, int, int, int, int, int, int, int);
void touch_release_virtual(int);
