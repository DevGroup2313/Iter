// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
package app.iter.tunnel;

import android.app.Service;
import android.content.Context;
import android.content.Intent;
import android.os.Binder;
import android.os.Build;
import android.os.IBinder;
import android.os.Parcel;
import android.os.ParcelFileDescriptor;
import android.os.RemoteException;

import java.io.IOException;

/**
 * A second, very small process of Iter's. It holds Iter's network too, and does nothing else with it: a network stands for as long as
 * anyone holds it. So if Android ends the first process, or it fails, nothing gets out: this one goes on holding, and has the first one
 * started again, to which it gives the network back. When Iter is turned off, this process ends (Hub).
 */
public final class Hand extends Service {
    static final int HOLD = 1, GIVE = 2;

    private static ParcelFileDescriptor held;                                    // as long as the process lives, whether or not Android still counts the service
    private static IBinder first;                                                // the first process: Android says when it is gone
    private static Context app;

    private static final IBinder.DeathRecipient gone = new IBinder.DeathRecipient() {
        @Override public void binderDied() {
            synchronized (Hand.class) { first = null; }
            Intent i = new Intent(app, Tunnel.class);
            try {
                if (Build.VERSION.SDK_INT >= 26) app.startForegroundService(i); else app.startService(i);
            } catch (RuntimeException ignored) { }                               // then Android starts it again itself, a little later
        }
    };

    private final Binder door = new Binder() {
        @Override protected boolean onTransact(int code, Parcel in, Parcel out, int flags) throws RemoteException {
            if (code == GIVE) {
                synchronized (Hand.class) {
                    out.writeNoException();
                    out.writeInt(held == null ? 0 : 1);
                    if (held != null) out.writeFileDescriptor(held.getFileDescriptor());
                }
                return true;
            }
            if (code != HOLD) return super.onTransact(code, in, out, flags);
            IBinder who = in.readStrongBinder();
            ParcelFileDescriptor now = in.readFileDescriptor(), was;
            synchronized (Hand.class) {
                was = held;
                held = now;
                if (who != first) { who.linkToDeath(gone, 0); first = who; }
            }
            if (was != null) try { was.close(); } catch (IOException ignored) { }
            if (out != null) out.writeNoException();
            return true;
        }
    };

    @Override public void onCreate() { super.onCreate(); app = getApplicationContext(); }

    @Override public IBinder onBind(Intent i) { return door; }
}
