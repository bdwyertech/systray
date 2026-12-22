// Native smoke test (requires a macOS desktop):
// go run testdata/search_darwin.go
package main

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>

static void press(NSString *chars, unsigned short code) {
    [NSApp postEvent:[NSEvent keyEventWithType:NSEventTypeKeyDown location:NSZeroPoint
        modifierFlags:code >= 123 ? NSEventModifierFlagFunction : 0
        timestamp:NSProcessInfo.processInfo.systemUptime windowNumber:0 context:nil
        characters:chars charactersIgnoringModifiers:chars isARepeat:NO keyCode:code] atStart:NO];
}

static void exerciseMenu(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        NSMenu *root = [(id)NSApp.delegate valueForKey:@"menu"];
        NSMenu *submenu = [root itemAtIndex:0].submenu;
        NSMenuItem *dev = [submenu itemAtIndex:0];
        NSMenuItem *prod = [submenu itemAtIndex:1];
        NSMenuItem *removed = [submenu itemAtIndex:2];
        __block int step = 0;
        NSTimer *timer = [NSTimer timerWithTimeInterval:0.15 repeats:YES block:^(NSTimer *timer) {
            NSCAssert(removed.hidden, @"search restored an application-hidden item");
            switch (step++) {
            case 0: press(@"\uf701", 125); break; // Down
            case 1: press(@"\uf703", 124); break; // Right
            case 2: press(@"p", 35); break;
            case 3: press(@".", 47); break;
            case 4: press(@"*", 67); break;
            case 5: press(@"d", 2); break;
            case 6:
                NSCAssert(dev.hidden && !prod.hidden, @"case-insensitive regex did not filter");
                press(@"[", 33);
                break;
            case 7:
                NSCAssert(dev.hidden && prod.hidden, @"invalid expression left an item selectable");
                press(@"\177", 51);
                break;
            case 8:
                NSCAssert(dev.hidden && !prod.hidden, @"Backspace did not restore matches");
                press(@"\033", 53);
                break;
            case 9:
                NSCAssert(!dev.hidden && !prod.hidden, @"Escape did not clear the query");
                press(@"p", 35);
                break;
            case 10: press(@"\uf702", 123); break; // Left
            case 11: press(@"\uf703", 124); break;
            case 12:
                NSCAssert(!dev.hidden && !prod.hidden, @"reopened submenu retained its query");
                press(@"p", 35);
                break;
            case 13:
                if (submenu.highlightedItem.hidden) press(@"\r", 36);
                break;
            case 14: press(@"\uf701", 125); break;
            case 15: press(@"\r", 36); [timer invalidate]; break;
            }
        }];
        timer.fireDate = [NSDate dateWithTimeIntervalSinceNow:0.5];
        [NSRunLoop.mainRunLoop addTimer:timer forMode:NSEventTrackingRunLoopMode];
        [root popUpMenuPositioningItem:nil atLocation:NSMakePoint(200, 400) inView:nil];
        [timer invalidate];
    });
}
*/
import "C"

import (
	"log"
	"time"

	"fyne.io/systray"
)

func main() {
	systray.Run(func() {
		menu := systray.AddMenuItem("Profiles", "")
		menu.SetSearchable(true)
		dev := menu.AddSubMenuItem("dev", "")
		prod := menu.AddSubMenuItem("PROD", "")
		menu.AddSubMenuItem("previous-prod", "").Hide()
		C.exerciseMenu()
		select {
		case <-dev.ClickedCh:
			log.Fatal("Return activated a filtered-out item")
		case <-prod.ClickedCh:
			log.Print("PASS: selected the matching profile")
		case <-time.After(8 * time.Second):
			log.Fatal("timed out waiting for menu selection")
		}
		systray.Quit()
	}, nil)
}
