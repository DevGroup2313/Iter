// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
package app.iter.tunnel;

import android.content.Intent;
import android.net.VpnService;

/** The VPN service, as Android knows it. It decides nothing: Hub does what the other half asks. */
public final class Tunnel extends VpnService {
    @Override public int onStartCommand(Intent i, int flags, int id) {
        Hub h = Hub.of(this);
        h.foreground(this);                                                      // within five seconds, or Android ends the app
        h.began(this);
        if (i != null && VpnService.SERVICE_INTERFACE.equals(i.getAction())) h.give(Hub.word("always"));   // Android's own "always-on VPN"
        return START_STICKY;                                                     // if Android ends Iter, it starts it again, and Hub takes up what was open
    }

    @Override public void onRevoke() { Hub.of(this).taken(); }

    @Override public void onDestroy() {
        Hub.of(this).ended(this);
        super.onDestroy();
    }
}
