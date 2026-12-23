#ifndef OOPSDO_BRIDGE_DARWIN_H
#define OOPSDO_BRIDGE_DARWIN_H

#ifdef __cplusplus
extern "C" {
#endif

// Go callbacks exported from callbacks_darwin.go
extern void oopsdoDarwinOnBoundsChanged(int x, int y, int w, int h);
extern void oopsdoDarwinOnPowerResume(void);
extern void oopsdoDarwinOnThemeChanged(int isDark);
extern void oopsdoDarwinOnTrayAction(int action);
extern void oopsdoDarwinOnHotkey(int id);

// Window management
int  oopsdo_win_attach(const char* title, int isTopmost, int locked, int darkMode);
void oopsdo_win_set_pin_mode(int isTopmost);
void oopsdo_win_set_locked(int locked);
void oopsdo_win_set_dark_mode(int darkMode);
void oopsdo_win_set_bounds(int x, int y, int w, int h);
int  oopsdo_win_get_bounds(int* x, int* y, int* w, int* h);
int  oopsdo_win_get_work_area(int refX, int refY, int refW, int refH, int* wx, int* wy, int* ww, int* wh);
void oopsdo_win_get_mouse(int* mx, int* my, int* leftDown);
void oopsdo_win_show_focus(int isTopmost);
void oopsdo_win_hide(void);
int  oopsdo_win_is_system_dark(void);
void oopsdo_win_detach(void);

// Menu bar status item (Tray)
int  oopsdo_tray_start(const unsigned char* pngBytes, int pngLen);
void oopsdo_tray_update(int isTopmost, int locked, int isEn);
void oopsdo_tray_stop(void);

// Carbon global hotkeys (no Accessibility permission required)
int  oopsdo_hotkey_install_handler(void);
int  oopsdo_hotkey_register(int id, unsigned int carbonMods, unsigned int carbonKeyCode);
void oopsdo_hotkey_unregister(int id);
void oopsdo_hotkey_cleanup(void);

#ifdef __cplusplus
}
#endif

#endif
