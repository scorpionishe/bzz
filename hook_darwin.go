//go:build darwin

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework CoreGraphics -framework CoreFoundation -framework Carbon -framework ApplicationServices

#include <CoreGraphics/CoreGraphics.h>
#include <Carbon/Carbon.h>
#include <ApplicationServices/ApplicationServices.h>

// Must match BZZ_USERDATA in replacer_darwin.go — stamped on events WE synthesize.
#define BZZ_USERDATA 0x627a7a

// goKeyCallback returns 1 to suppress the event, 0 to pass through.
extern int goKeyCallback(int64_t keycode, UniChar character, int64_t flags);
extern void goHyperEvent(uint32_t type, uint16_t keycode, int64_t flags);

static CFMachPortRef activeTap;
static bool watchesHyper;

static CGEventRef eventCallback(CGEventTapProxy proxy, CGEventType type, CGEventRef event, void *refcon) {
    if (type == kCGEventTapDisabledByTimeout || type == kCGEventTapDisabledByUserInput) {
        if (watchesHyper) goHyperEvent(type, 0, 0);
        if (activeTap) CGEventTapEnable(activeTap, true);
        return event;
    }

    if (CGEventGetIntegerValueField(event, kCGEventSourceUserData) == BZZ_USERDATA) return event;
    CGKeyCode keycode = 0;
    if (type == kCGEventFlagsChanged || type == kCGEventKeyDown || type == kCGEventKeyUp) {
        keycode = (CGKeyCode)CGEventGetIntegerValueField(event, kCGKeyboardEventKeycode);
    }
    CGEventFlags flags = CGEventGetFlags(event);
    if (watchesHyper) goHyperEvent(type, keycode, (int64_t)flags);
    if (type != kCGEventKeyDown) return event;

    UniChar chars[4];
    UniCharCount len = 0;
    CGEventKeyboardGetUnicodeString(event, 4, &len, chars);
    UniChar ch = (len > 0) ? chars[0] : 0;

    int suppress = goKeyCallback((int64_t)keycode, ch, (int64_t)flags);
    if (suppress) return NULL;
    return event;
}

static bool checkAccessibility(void) {
    return AXIsProcessTrusted();
}

static void promptAccessibility(void) {
    NSDictionary *opts = @{(__bridge id)kAXTrustedCheckOptionPrompt: @YES};
    AXIsProcessTrustedWithOptions((__bridge CFDictionaryRef)opts);
}

static CFMachPortRef createTap(bool hyper) {
    watchesHyper = hyper;
    CGEventMask mask = CGEventMaskBit(kCGEventKeyDown);
    if (hyper) {
        mask |= CGEventMaskBit(kCGEventFlagsChanged) | CGEventMaskBit(kCGEventKeyUp) |
                CGEventMaskBit(kCGEventLeftMouseDown) | CGEventMaskBit(kCGEventRightMouseDown) |
                CGEventMaskBit(kCGEventOtherMouseDown) | CGEventMaskBit(kCGEventScrollWheel) |
                CGEventMaskBit(NX_SYSDEFINED);
    }
    activeTap = CGEventTapCreate(
        kCGSessionEventTap,
        kCGHeadInsertEventTap,
        kCGEventTapOptionDefault,
        mask,
        eventCallback,
        NULL
    );
    return activeTap;
}

static int isTapNull(CFMachPortRef p) { return p == NULL; }

static bool isKeyDown(uint16_t keycode) {
    return CGEventSourceKeyState(kCGEventSourceStateCombinedSessionState, (CGKeyCode)keycode);
}
*/
import "C"

import (
	"errors"
	"runtime"
	"sync/atomic"
)

const (
	kCGEventFlagMaskCommand = 1 << 20
	// Highest real macOS virtual keycode (kVK_UpArrow in HIToolbox/Events.h).
	// Keycode 0x7F is Apple's power/synthetic sentinel: macOS and some external
	// keyboards (e.g. Wobkey Fn+Tab) emit KeyDown(0x7F) with no KeyUp, leaving
	// CGEventSourceKeyState(0x7F) stuck true until sleep or reboot.
	maxMacKeycode = 0x7E
)

func isTrackableMacKey(keycode uint16) bool {
	return keycode <= maxMacKeycode
}

// onKeyEvent is set by main() — called synchronously from CGEventTap callback.
// Returns true to suppress the event.
var onKeyEvent func(keycode uint16, char rune, flags int64) bool

// Only the event tap's run-loop thread mutates the gesture state.
var hyperGesture = hyperTap{
	isKeyDown: func(code uint16) bool {
		return bool(C.isKeyDown(C.uint16_t(code)))
	},
}
var onHyperRelease func()

//export goHyperEvent
func goHyperEvent(kind C.uint32_t, keycode C.uint16_t, flags C.int64_t) {
	switch kind {
	case C.kCGEventFlagsChanged:
		extra := keycode == C.kVK_CapsLock || keycode == C.kVK_Function || flags&C.kCGEventFlagMaskSecondaryFn != 0
		if hyperGesture.flags(int64(flags), extra) && onHyperRelease != nil {
			onHyperRelease()
		}
	case C.kCGEventKeyDown, C.kCGEventKeyUp:
		if isTrackableMacKey(uint16(keycode)) {
			hyperGesture.key(uint16(keycode), kind == C.kCGEventKeyDown)
		}
	case C.kCGEventTapDisabledByTimeout, C.kCGEventTapDisabledByUserInput:
		hyperGesture.reset()
	default:
		hyperGesture.interrupt()
	}
}

//export goKeyCallback
func goKeyCallback(keycode C.int64_t, character C.UniChar, flags C.int64_t) C.int {
	// A real keystroke arriving while a replace is in flight: suppress it now and
	// queue it for replay once the replace finishes. This stops the user's fast
	// typing from interleaving with our synthetic backspace+retype.
	if atomic.LoadInt32(&replacing) == 1 {
		captureReplay(uint16(keycode), rune(character), int64(flags))
		return 1
	}

	if onKeyEvent != nil {
		if onKeyEvent(uint16(keycode), rune(character), int64(flags)) {
			return 1 // suppress
		}
	}
	return 0
}

func startHook(onHyperTap func()) error {
	if !bool(C.checkAccessibility()) {
		C.promptAccessibility()
		return errors.New("grant Accessibility in System Settings > Privacy & Security > Accessibility, then restart")
	}

	onHyperRelease = onHyperTap
	tap := C.createTap(C.bool(onHyperTap != nil))
	if C.isTapNull(tap) != 0 {
		return errors.New("failed to create event tap")
	}

	src := C.CFMachPortCreateRunLoopSource(C.kCFAllocatorDefault, tap, 0)

	ready := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		rl := C.CFRunLoopGetCurrent()
		C.CFRunLoopAddSource(rl, src, C.kCFRunLoopCommonModes)
		C.CGEventTapEnable(tap, C.bool(true))
		close(ready)
		C.CFRunLoopRun()
	}()
	<-ready
	return nil
}
