#ifndef PINTODO_BRIDGE_DARWIN_H
#define PINTODO_BRIDGE_DARWIN_H

#ifdef __cplusplus
extern "C" {
#endif

// Go callbacks exported from callbacks_darwin.go
extern void pintodoDarwinOnBoundsChanged(int x, int y, int w, int h);
extern void pintodoDarwinOnPowerResume(void);
extern void pintodoDarwinOnThemeChanged(int isDark);
extern void pintodoDarwinOnTrayAction(int action);
extern void pintodoDarwinOnHotkey(int id);

// Window management
int  pintodo_win_attach(const char* title, int isTopmost, int locked, int darkMode);
void pintodo_win_set_pin_mode(int isTopmost);
void pintodo_win_set_locked(int locked);
void pintodo_win_set_dark_mode(int darkMode);
void pintodo_win_set_bounds(int x, int y, int w, int h);
int  pintodo_win_get_bounds(int* x, int* y, int* w, int* h);
int  pintodo_win_get_work_area(int refX, int refY, int refW, int refH, int* wx, int* wy, int* ww, int* wh);
void pintodo_win_get_mouse(int* mx, int* my, int* leftDown);
void pintodo_win_show_focus(int isTopmost);
void pintodo_win_hide(void);
int  pintodo_win_is_system_dark(void);
void pintodo_win_detach(void);

// Menu bar status item (Tray)
int  pintodo_tray_start(const unsigned char* pngBytes, int pngLen);
void pintodo_tray_update(int isTopmost, int locked, int isEn);
void pintodo_tray_stop(void);

// Carbon global hotkeys (no Accessibility permission required)
int  pintodo_hotkey_install_handler(void);
int  pintodo_hotkey_register(int id, unsigned int carbonMods, unsigned int carbonKeyCode);
void pintodo_hotkey_unregister(int id);
void pintodo_hotkey_cleanup(void);

#ifdef __cplusplus
}
#endif

#endif
