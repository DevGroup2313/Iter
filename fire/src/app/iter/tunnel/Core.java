// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
package app.iter.tunnel;

/** The other half of Iter, in Go (fire/internal/tablet, core/): it decides, and it carries the tunnel. The two speak in JSON. */
final class Core {
    static { System.loadLibrary("iter"); }

    private Core() { }

    /** Begins, once for the life of the app, in a folder no other app can read. */
    static native void start(byte[] folder, boolean loud);

    /** Says something to it; never waits. */
    static native void give(byte[] json);

    /** Waits for the next thing it wants shown or done. */
    static native byte[] take();
}
