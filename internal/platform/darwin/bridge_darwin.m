//go:build darwin

#import <Cocoa/Cocoa.h>
#import <Carbon/Carbon.h>
#import <CoreGraphics/CoreGraphics.h>
#include <math.h>
#include "bridge_darwin.h"

static void runOnMainSync(void (^block)(void)) {
    if ([NSThread isMainThread]) {
        block();
    } else {
        dispatch_sync(dispatch_get_main_queue(), block);
    }
}

static CGFloat primaryScreenHeight(void) {
    NSArray<NSScreen *> *screens = [NSScreen screens];
    if (screens.count > 0) {
        return screens[0].frame.size.height;
    }
    NSScreen *mainScreen = [NSScreen mainScreen];
    return mainScreen ? mainScreen.frame.size.height : 900.0;
}

static NSRect topLeftToCocoaRect(int x, int y, int w, int h) {
    CGFloat ph = primaryScreenHeight();
    return NSMakeRect((CGFloat)x, ph - (CGFloat)y - (CGFloat)h, (CGFloat)w, (CGFloat)h);
}

static void cocoaRectToTopLeft(NSRect r, int *x, int *y, int *w, int *h) {
    CGFloat ph = primaryScreenHeight();
    if (x) *x = (int)llround(r.origin.x);
    if (y) *y = (int)llround(ph - (r.origin.y + r.size.height));
    if (w) *w = (int)llround(r.size.width);
    if (h) *h = (int)llround(r.size.height);
}

// ============================================================================
// Window Delegate / Observers
// ============================================================================

@interface PinTodoWindowObserver : NSObject
@property (nonatomic, weak) NSWindow *targetWindow;
@property (nonatomic, assign) BOOL isTopmost;
@end

@implementation PinTodoWindowObserver

- (void)onWindowMovedOrResized:(NSNotification *)note {
    NSWindow *win = self.targetWindow;
    if (!win) return;
    int x = 0, y = 0, w = 0, h = 0;
    cocoaRectToTopLeft(win.frame, &x, &y, &w, &h);
    pintodoDarwinOnBoundsChanged(x, y, w, h);
}

- (void)onPowerWake:(NSNotification *)note {
    pintodoDarwinOnPowerResume();
}

- (void)onThemeChanged:(NSNotification *)note {
    int dark = pintodo_win_is_system_dark();
    pintodoDarwinOnThemeChanged(dark);
}

@end

static NSWindow *gMainWindow = nil;
static PinTodoWindowObserver *gWinObserver = nil;

static NSWindow *locateAppWindow(NSString *title) {
    for (NSWindow *w in [NSApp windows]) {
        if (title.length > 0 && [w.title isEqualToString:title]) {
            return w;
        }
    }
    for (NSWindow *w in [NSApp windows]) {
        if ([w isKindOfClass:[NSPanel class]]) continue;
        if (w.contentView != nil) {
            return w;
        }
    }
    return [NSApp mainWindow];
}

static void applyWindowPinMode(NSWindow *win, BOOL isTopmost) {
    if (!win) return;
    if (isTopmost) {
        [win setLevel:NSFloatingWindowLevel];
        [win setCollectionBehavior:(NSWindowCollectionBehaviorCanJoinAllSpaces |
                                    NSWindowCollectionBehaviorFullScreenAuxiliary)];
    } else {
        // Desktop-pinned: sit directly on the desktop surface above wallpaper, immune to Show Desktop.
        NSWindowLevel desktopLevel = (NSWindowLevel)(CGWindowLevelForKey(kCGDesktopWindowLevelKey) + 1);
        [win setLevel:desktopLevel];
        [win setCollectionBehavior:(NSWindowCollectionBehaviorCanJoinAllSpaces |
                                    NSWindowCollectionBehaviorStationary |
                                    NSWindowCollectionBehaviorIgnoresCycle)];
    }
}

static void applyWindowLock(NSWindow *win, BOOL locked) {
    if (!win) return;
    [win setMovable:!locked];
    NSWindowStyleMask mask = win.styleMask;
    if (locked) {
        mask &= ~NSWindowStyleMaskResizable;
    } else {
        mask |= NSWindowStyleMaskResizable;
    }
    [win setStyleMask:mask];
}

static void applyWindowDarkMode(NSWindow *win, BOOL dark) {
    if (!win) return;
    NSAppearanceName name = dark ? NSAppearanceNameDarkAqua : NSAppearanceNameAqua;
    [win setAppearance:[NSAppearance appearanceNamed:name]];
}

int pintodo_win_attach(const char* title, int isTopmost, int locked, int darkMode) {
    NSString *titleStr = title ? [NSString stringWithUTF8String:title] : @"PinTodo";
    __block int ok = 0;
    runOnMainSync(^{
        // Hide from Dock & Cmd+Tab so PinTodo acts as a resident desktop widget + menu bar utility.
        [NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory];

        NSWindow *win = locateAppWindow(titleStr);
        if (!win) {
            ok = 0;
            return;
        }
        gMainWindow = win;
        [win setOpaque:NO];
        [win setBackgroundColor:[NSColor clearColor]];
        [win setHasShadow:YES];
        [win setHidesOnDeactivate:NO];
        [win setMinSize:NSMakeSize(20, 20)];

        applyWindowPinMode(win, isTopmost != 0);
        applyWindowLock(win, locked != 0);
        applyWindowDarkMode(win, darkMode != 0);

        if (!gWinObserver) {
            gWinObserver = [[PinTodoWindowObserver alloc] init];
        }
        gWinObserver.targetWindow = win;
        gWinObserver.isTopmost = (isTopmost != 0);

        NSNotificationCenter *nc = [NSNotificationCenter defaultCenter];
        [nc removeObserver:gWinObserver];
        [[[NSWorkspace sharedWorkspace] notificationCenter] removeObserver:gWinObserver];
        [[NSDistributedNotificationCenter defaultCenter] removeObserver:gWinObserver];

        [nc addObserver:gWinObserver
               selector:@selector(onWindowMovedOrResized:)
                   name:NSWindowDidMoveNotification
                 object:win];
        [nc addObserver:gWinObserver
               selector:@selector(onWindowMovedOrResized:)
                   name:NSWindowDidResizeNotification
                 object:win];

        [[[NSWorkspace sharedWorkspace] notificationCenter]
            addObserver:gWinObserver
               selector:@selector(onPowerWake:)
                   name:NSWorkspaceDidWakeNotification
                 object:nil];

        [[NSDistributedNotificationCenter defaultCenter]
            addObserver:gWinObserver
               selector:@selector(onThemeChanged:)
                   name:@"AppleInterfaceThemeChangedNotification"
                 object:nil];

        ok = 1;
    });
    return ok;
}

void pintodo_win_set_pin_mode(int isTopmost) {
    dispatch_async(dispatch_get_main_queue(), ^{
        if (!gMainWindow) return;
        if (gWinObserver) gWinObserver.isTopmost = (isTopmost != 0);
        applyWindowPinMode(gMainWindow, isTopmost != 0);
    });
}

void pintodo_win_set_locked(int locked) {
    dispatch_async(dispatch_get_main_queue(), ^{
        if (!gMainWindow) return;
        applyWindowLock(gMainWindow, locked != 0);
    });
}

void pintodo_win_set_dark_mode(int darkMode) {
    dispatch_async(dispatch_get_main_queue(), ^{
        if (!gMainWindow) return;
        applyWindowDarkMode(gMainWindow, darkMode != 0);
    });
}

void pintodo_win_set_bounds(int x, int y, int w, int h) {
    dispatch_async(dispatch_get_main_queue(), ^{
        if (!gMainWindow) return;
        NSRect rect = topLeftToCocoaRect(x, y, w, h);
        [gMainWindow setFrame:rect display:YES animate:NO];
    });
}

int pintodo_win_get_bounds(int* x, int* y, int* w, int* h) {
    __block int ok = 0;
    runOnMainSync(^{
        if (!gMainWindow) return;
        cocoaRectToTopLeft(gMainWindow.frame, x, y, w, h);
        ok = 1;
    });
    return ok;
}

int pintodo_win_get_work_area(int refX, int refY, int refW, int refH, int* wx, int* wy, int* ww, int* wh) {
    __block int ok = 0;
    runOnMainSync(^{
        NSRect refRect = topLeftToCocoaRect(refX, refY, refW, refH);
        NSPoint center = NSMakePoint(NSMidX(refRect), NSMidY(refRect));
        NSScreen *chosen = nil;
        for (NSScreen *s in [NSScreen screens]) {
            if (NSPointInRect(center, s.frame)) {
                chosen = s;
                break;
            }
        }
        if (!chosen && gMainWindow && gMainWindow.screen) {
            chosen = gMainWindow.screen;
        }
        if (!chosen) {
            chosen = [NSScreen mainScreen];
        }
        if (!chosen) return;
        cocoaRectToTopLeft(chosen.visibleFrame, wx, wy, ww, wh);
        ok = 1;
    });
    return ok;
}

void pintodo_win_get_mouse(int* mx, int* my, int* leftDown) {
    runOnMainSync(^{
        NSPoint pt = [NSEvent mouseLocation];
        CGFloat ph = primaryScreenHeight();
        if (mx) *mx = (int)llround(pt.x);
        if (my) *my = (int)llround(ph - pt.y);
        if (leftDown) *leftDown = (([NSEvent pressedMouseButtons] & 1) != 0) ? 1 : 0;
    });
}

void pintodo_win_show_focus(int isTopmost) {
    dispatch_async(dispatch_get_main_queue(), ^{
        if (!gMainWindow) return;
        [NSApp activateIgnoringOtherApps:YES];
        applyWindowPinMode(gMainWindow, isTopmost != 0);
        [gMainWindow makeKeyAndOrderFront:nil];
    });
}

void pintodo_win_hide(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        if (!gMainWindow) return;
        [gMainWindow orderOut:nil];
    });
}

int pintodo_win_is_system_dark(void) {
    NSString *style = [[NSUserDefaults standardUserDefaults] stringForKey:@"AppleInterfaceStyle"];
    if (style && [style caseInsensitiveCompare:@"Dark"] == NSOrderedSame) {
        return 1;
    }
    return 0;
}

void pintodo_win_detach(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        if (gWinObserver) {
            [[NSNotificationCenter defaultCenter] removeObserver:gWinObserver];
            [[[NSWorkspace sharedWorkspace] notificationCenter] removeObserver:gWinObserver];
            [[NSDistributedNotificationCenter defaultCenter] removeObserver:gWinObserver];
            gWinObserver = nil;
        }
        gMainWindow = nil;
    });
}

// ============================================================================
// Menu Bar Status Item (Tray)
// ============================================================================

@interface PinTodoTrayHandler : NSObject
@property (nonatomic, strong) NSStatusItem *statusItem;
@property (nonatomic, strong) NSMenuItem *itemShow;
@property (nonatomic, strong) NSMenuItem *itemTopmost;
@property (nonatomic, strong) NSMenuItem *itemLock;
@property (nonatomic, strong) NSMenuItem *itemSettings;
@property (nonatomic, strong) NSMenuItem *itemQuit;
@end

@implementation PinTodoTrayHandler
- (void)actShow:(id)sender     { pintodoDarwinOnTrayAction(1); }
- (void)actPin:(id)sender      { pintodoDarwinOnTrayAction(2); }
- (void)actLock:(id)sender     { pintodoDarwinOnTrayAction(3); }
- (void)actSettings:(id)sender { pintodoDarwinOnTrayAction(4); }
- (void)actQuit:(id)sender     { pintodoDarwinOnTrayAction(5); }
@end

static PinTodoTrayHandler *gTrayHandler = nil;

int pintodo_tray_start(const unsigned char* pngBytes, int pngLen) {
    NSData *imgData = (pngBytes && pngLen > 0) ? [NSData dataWithBytes:pngBytes length:(NSUInteger)pngLen] : nil;
    __block int ok = 0;
    runOnMainSync(^{
        if (gTrayHandler) {
            ok = 1;
            return;
        }
        PinTodoTrayHandler *h = [[PinTodoTrayHandler alloc] init];
        NSStatusItem *item = [[NSStatusBar systemStatusBar] statusItemWithLength:NSSquareStatusItemLength];
        if (!item) {
            ok = 0;
            return;
        }
        if (imgData) {
            NSImage *img = [[NSImage alloc] initWithData:imgData];
            if (img) {
                [img setSize:NSMakeSize(18, 18)];
                item.button.image = img;
            }
        }
        if (!item.button.image) {
            item.button.title = @"PT";
        }
        item.button.toolTip = @"PinTodo";

        NSMenu *menu = [[NSMenu alloc] init];
        h.itemShow = [[NSMenuItem alloc] initWithTitle:@"显示 / 聚焦 PinTodo" action:@selector(actShow:) keyEquivalent:@""];
        h.itemShow.target = h;
        [menu addItem:h.itemShow];
        [menu addItem:[NSMenuItem separatorItem]];

        h.itemTopmost = [[NSMenuItem alloc] initWithTitle:@"始终置顶" action:@selector(actPin:) keyEquivalent:@""];
        h.itemTopmost.target = h;
        [menu addItem:h.itemTopmost];

        h.itemLock = [[NSMenuItem alloc] initWithTitle:@"锁定位置" action:@selector(actLock:) keyEquivalent:@""];
        h.itemLock.target = h;
        [menu addItem:h.itemLock];

        [menu addItem:[NSMenuItem separatorItem]];

        h.itemSettings = [[NSMenuItem alloc] initWithTitle:@"设置..." action:@selector(actSettings:) keyEquivalent:@""];
        h.itemSettings.target = h;
        [menu addItem:h.itemSettings];

        h.itemQuit = [[NSMenuItem alloc] initWithTitle:@"退出 PinTodo" action:@selector(actQuit:) keyEquivalent:@""];
        h.itemQuit.target = h;
        [menu addItem:h.itemQuit];

        item.menu = menu;
        h.statusItem = item;
        gTrayHandler = h;
        ok = 1;
    });
    return ok;
}

void pintodo_tray_update(int isTopmost, int locked, int isEn) {
    dispatch_async(dispatch_get_main_queue(), ^{
        if (!gTrayHandler) return;
        gTrayHandler.itemTopmost.state = isTopmost ? NSControlStateValueOn : NSControlStateValueOff;
        gTrayHandler.itemLock.state = locked ? NSControlStateValueOn : NSControlStateValueOff;
        if (isEn) {
            gTrayHandler.statusItem.button.toolTip = @"PinTodo — Desktop Todo";
            gTrayHandler.itemShow.title = @"Show / Focus PinTodo";
            gTrayHandler.itemTopmost.title = @"Always on Top";
            gTrayHandler.itemLock.title = @"Lock Position";
            gTrayHandler.itemSettings.title = @"Settings...";
            gTrayHandler.itemQuit.title = @"Quit PinTodo";
        } else {
            gTrayHandler.statusItem.button.toolTip = @"PinTodo — 桌面待办";
            gTrayHandler.itemShow.title = @"显示 / 聚焦 PinTodo";
            gTrayHandler.itemTopmost.title = @"始终置顶";
            gTrayHandler.itemLock.title = @"锁定位置";
            gTrayHandler.itemSettings.title = @"设置...";
            gTrayHandler.itemQuit.title = @"退出 PinTodo";
        }
    });
}

void pintodo_tray_stop(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        if (!gTrayHandler) return;
        if (gTrayHandler.statusItem) {
            [[NSStatusBar systemStatusBar] removeStatusItem:gTrayHandler.statusItem];
        }
        gTrayHandler = nil;
    });
}

// ============================================================================
// Global Hotkeys via Carbon RegisterEventHotKey
// ============================================================================

static EventHandlerRef gHotKeyHandler = NULL;
static EventHotKeyRef gHotKeyRefs[4] = { NULL, NULL, NULL, NULL };

static OSStatus pinTodoCarbonHotKeyCallback(EventHandlerCallRef nextHandler, EventRef theEvent, void *userData) {
    EventHotKeyID hkID;
    OSStatus status = GetEventParameter(theEvent, kEventParamDirectObject, typeEventHotKeyID, NULL, sizeof(hkID), NULL, &hkID);
    if (status == noErr) {
        pintodoDarwinOnHotkey((int)hkID.id);
    }
    return noErr;
}

int pintodo_hotkey_install_handler(void) {
    __block int ok = 0;
    runOnMainSync(^{
        if (gHotKeyHandler != NULL) {
            ok = 1;
            return;
        }
        EventTypeSpec eventType;
        eventType.eventClass = kEventClassKeyboard;
        eventType.eventKind = kEventHotKeyPressed;
        OSStatus status = InstallApplicationEventHandler(
            NewEventHandlerUPP(pinTodoCarbonHotKeyCallback),
            1,
            &eventType,
            NULL,
            &gHotKeyHandler
        );
        ok = (status == noErr) ? 1 : 0;
    });
    return ok;
}

int pintodo_hotkey_register(int id, unsigned int carbonMods, unsigned int carbonKeyCode) {
    if (id < 1 || id > 2) return 0;
    __block int ok = 0;
    runOnMainSync(^{
        if (gHotKeyRefs[id] != NULL) {
            UnregisterEventHotKey(gHotKeyRefs[id]);
            gHotKeyRefs[id] = NULL;
        }
        EventHotKeyID hkID;
        hkID.signature = 'PINT';
        hkID.id = (UInt32)id;
        EventHotKeyRef ref = NULL;
        OSStatus status = RegisterEventHotKey(
            (UInt32)carbonKeyCode,
            (UInt32)carbonMods,
            hkID,
            GetApplicationEventTarget(),
            0,
            &ref
        );
        if (status == noErr && ref != NULL) {
            gHotKeyRefs[id] = ref;
            ok = 1;
        } else {
            ok = 0;
        }
    });
    return ok;
}

void pintodo_hotkey_unregister(int id) {
    if (id < 1 || id > 2) return;
    dispatch_async(dispatch_get_main_queue(), ^{
        if (gHotKeyRefs[id] != NULL) {
            UnregisterEventHotKey(gHotKeyRefs[id]);
            gHotKeyRefs[id] = NULL;
        }
    });
}

void pintodo_hotkey_cleanup(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        for (int i = 1; i <= 2; i++) {
            if (gHotKeyRefs[i] != NULL) {
                UnregisterEventHotKey(gHotKeyRefs[i]);
                gHotKeyRefs[i] = NULL;
            }
        }
        if (gHotKeyHandler != NULL) {
            RemoveEventHandler(gHotKeyHandler);
            gHotKeyHandler = NULL;
        }
    });
}
