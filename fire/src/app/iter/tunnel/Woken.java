// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
package app.iter.tunnel;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;

/** What wakes Iter when its page is not open: the tablet switched on, a network that arrives, an update, Android looking in on it, and the seal's own key. */
public final class Woken extends BroadcastReceiver {
    @Override public void onReceive(Context c, Intent i) {
        Hub h = Hub.of(c);
        switch (String.valueOf(i.getAction())) {
            case Hub.OFF: h.give(Hub.word("off")); break;
            case Hub.NET: if (h.isOff() && "wifi".equals(h.when())) h.awake("began"); break;
            case Hub.STILL: h.mind(); break;                                     // and if Iter was gone: as the next
            case Intent.ACTION_MY_PACKAGE_REPLACED: break;                       // Hub, which begins with this, has seen to it
            default: if (!"press".equals(h.when())) h.awake("began");
        }
    }
}
