// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
package app.iter.tunnel;

import android.app.ActivityManager;
import android.app.AlarmManager;
import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.ComponentName;
import android.content.Context;
import android.content.Intent;
import android.content.ServiceConnection;
import android.content.SharedPreferences;
import android.content.pm.PackageManager;
import android.net.ConnectivityManager;
import android.net.LinkAddress;
import android.net.LinkProperties;
import android.net.Network;
import android.net.NetworkCapabilities;
import android.net.NetworkRequest;
import android.net.VpnService;
import android.net.wifi.WifiInfo;
import android.net.wifi.WifiManager;
import android.Manifest;
import android.os.Binder;
import android.os.Build;
import android.os.Handler;
import android.os.IBinder;
import android.os.Looper;
import android.os.Parcel;
import android.os.ParcelFileDescriptor;
import android.os.Process;
import android.os.RemoteException;
import android.os.SystemClock;
import android.provider.Settings;
import android.security.keystore.KeyGenParameterSpec;
import android.security.keystore.KeyPermanentlyInvalidatedException;
import android.security.keystore.KeyProperties;
import android.util.Base64;
import android.util.Log;

import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

import java.io.File;
import java.io.IOException;
import java.net.Inet4Address;
import java.net.InetAddress;
import java.nio.charset.StandardCharsets;
import java.security.KeyStore;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

import javax.crypto.AEADBadTagException;
import javax.crypto.Cipher;
import javax.crypto.KeyGenerator;
import javax.crypto.SecretKey;
import javax.crypto.spec.GCMParameterSpec;

/**
 * Android's half of Iter: it does what the other half (Core) asks of the tablet, and tells it what the tablet has to say.
 * One and the same network of Iter's stands on the tablet from the first "hold" to "let", whatever country the tunnel leads to: while
 * nobody reads from it, what goes into it goes nowhere, and that is the block. It is never laid anew in between, because Android lets a
 * few packets of other apps out beside it whenever it is; and a second process holds it too (Hand), so that it goes on standing if
 * Android ends this one.
 */
final class Hub {
    static final String TAG = "Iter";
    static final String OFF = "app.iter.tunnel.OFF", NET = "app.iter.tunnel.NET", STILL = "app.iter.tunnel.STILL";
    private static final int SEAL = 1;
    private static Hub one;

    /** Whether Iter writes down what it does: only while a tester asks for it from a computer (adb shell setprop log.tag.Iter DEBUG). */
    static final boolean loud = Log.isLoggable(TAG, Log.DEBUG);

    static void note(String s, Throwable e) { if (loud) Log.w(TAG, s, e); }

    static synchronized Hub of(Context c) {
        if (one == null) one = new Hub(c.getApplicationContext());
        return one;
    }

    private final Context c;
    private final Handler main = new Handler(Looper.getMainLooper());
    private final ExecutorService road = Executors.newSingleThreadExecutor();    // the tunnel's network: one thing after the other
    private final ExecutorService work = Executors.newCachedThreadPool();        // whatever may take its time
    private final SharedPreferences kept;
    private final ConnectivityManager net;

    private Front front;                                                         // the page, if it is open (main thread)
    private Tunnel service;                                                      // the VPN service, while it runs (guarded by this)
    private volatile ParcelFileDescriptor laid;                                  // the tunnel's network (written on the road)
    private volatile JSONObject state = new JSONObject();
    private volatile Network under;                                              // the network the tablet is really on
    private final long born = SystemClock.elapsedRealtime();
    private boolean taking;                                                      // what was open is to be taken up, and the other half has not said yet how that went (main thread)
    private int vain;                                                            // how many times in a row that was begun before, and came to nothing (the same)

    private Hub(Context c) {
        this.c = c;
        kept = c.getSharedPreferences("tablet", Context.MODE_PRIVATE);
        net = (ConnectivityManager) c.getSystemService(Context.CONNECTIVITY_SERVICE);
        taking = kept.getBoolean("on", false) && kept.getInt("start", -1) == starts();   // read before anything is written over it
        vain = taking ? kept.getInt("vain", 0) : 0;
        mind();                                                                  // before all else: Android may end Iter in this very moment
        if (taking) kept.edit().putInt("vain", vain + 1).commit();
        File folder = new File(c.getFilesDir(), "keep");
        folder.mkdirs();
        Core.start(folder.getPath().getBytes(StandardCharsets.UTF_8), loud);
        Thread t = new Thread(new Runnable() { @Override public void run() { listen(); } }, "iter");
        t.setDaemon(true);
        t.start();
        watch();
        if (taking) awake("again");                                              // Android ended Iter while its tunnel was open, or a new version took its place
        else road.execute(new Runnable() { @Override public void run() { release(); } });   // nothing was protected: nothing goes on being held
    }

    /** How often this tablet has been switched on: a tunnel that was open before the last time is not opened again by itself. */
    private int starts() { return Settings.Global.getInt(c.getContentResolver(), Settings.Global.BOOT_COUNT, 0); }

    // ---------- the two roads ----------

    static JSONObject word(String t) {
        JSONObject m = new JSONObject();
        put(m, "t", t);
        return m;
    }

    static JSONObject put(JSONObject m, String k, Object v) {
        try { m.put(k, v); } catch (JSONException e) { throw new IllegalArgumentException(e); }
        return m;
    }

    void give(JSONObject m) { Core.give(m.toString().getBytes(StandardCharsets.UTF_8)); }

    /** One of the page's own messages goes on to the other half. */
    void pass(JSONObject m) { give(put(word("page"), "m", m)); }

    private void listen() {
        for (;;) {
            final JSONObject m;
            try {
                m = new JSONObject(new String(Core.take(), StandardCharsets.UTF_8));
            } catch (JSONException e) {
                continue;
            }
            switch (m.optString("t")) {
                case "page": toPage(m.optJSONObject("m")); break;
                case "state": main.post(new Runnable() { @Override public void run() { stands(m); } }); break;
                case "again": main.post(new Runnable() { @Override public void run() { taking = false; stands(state); } }); break;
                case "hold": road.execute(new Runnable() { @Override public void run() { lay(m); } }); break;
                case "outside": road.execute(new Runnable() { @Override public void run() { outside(m); } }); break;
                case "let": road.execute(new Runnable() { @Override public void run() { lift(); } }); break;
                case "tidy": if (!m.optBoolean("held")) road.execute(new Runnable() { @Override public void run() { lift(); } }); break;
                case "find": work.execute(new Runnable() { @Override public void run() { find(m); } }); break;
                case "seal": case "unseal": work.execute(new Runnable() { @Override public void run() { crypt(m); } }); break;
                default: note("not known: " + m.optString("t"), null);
            }
        }
    }

    private void answer(JSONObject to, JSONObject a) { give(put(a, "n", to.optInt("n"))); }

    private static String why(Exception e) { return e.getClass().getSimpleName() + ": " + e.getMessage(); }

    void toPage(final JSONObject m) {
        main.post(new Runnable() { @Override public void run() { if (front != null) front.hear(m); } });
    }

    // ---------- the page's window ----------

    void opened(Front f) { front = f; give(word("here")); looked(); }

    void closed(Front f, boolean forGood) {
        if (front == f) front = null;
        if (forGood) give(word("gone"));
    }

    // ---------- the tunnel's network ----------

    /** The VPN service, started if it is not there. */
    private Tunnel service() throws InterruptedException {
        synchronized (this) { if (service != null) return service; }
        begin();
        synchronized (this) {
            for (long end = System.nanoTime() + 6_000_000_000L, left; service == null && (left = (end - System.nanoTime()) / 1_000_000L) > 0; ) wait(left);
            return service;
        }
    }

    private void begin() {
        Intent i = new Intent(c, Tunnel.class);
        if (Build.VERSION.SDK_INT >= 26) c.startForegroundService(i); else c.startService(i);
    }

    void began(Tunnel t) {
        synchronized (this) { service = t; notifyAll(); }
        later(6500);
    }

    synchronized void ended(Tunnel t) { if (service == t) service = null; }

    private static int slash(String s) { return s.indexOf('/'); }

    /** Iter's network, for the other half: the one that stands, or a new one if there is none. */
    private void lay(JSONObject m) {
        JSONObject a = word("answer");
        try {
            main.removeCallbacks(rest);
            Tunnel t = service();
            if (t == null) throw new IOException("the VPN service did not start");
            if (laid == null) laid = back(m.getJSONArray("addresses").getString(0));
            if (laid == null) laid = fresh(t, m);
            share();
            put(a, "fd", laid.dup().detachFd());
            main.post(new Runnable() { @Override public void run() { seal(); } });
        } catch (Exception e) {
            note("the network was not laid", e);
            put(a, "err", why(e));
        }
        answer(m, a);
    }

    private ParcelFileDescriptor fresh(Tunnel t, JSONObject m) throws Exception {
        VpnService.Builder b = t.new Builder();
        b.setSession("Iter").setMtu(m.getInt("mtu")).setBlocking(true).setConfigureIntent(window());
        if (Build.VERSION.SDK_INT >= 29) b.setMetered(false);
        JSONArray l = m.getJSONArray("addresses");
        for (int i = 0; i < l.length(); i++) { String s = l.getString(i); b.addAddress(InetAddress.getByName(s.substring(0, slash(s))), Integer.parseInt(s.substring(slash(s) + 1))); }
        l = m.getJSONArray("names");
        for (int i = 0; i < l.length(); i++) b.addDnsServer(InetAddress.getByName(l.getString(i)));
        l = m.getJSONArray("routes");
        for (int i = 0; i < l.length(); i++) { String s = l.getString(i); b.addRoute(InetAddress.getByName(s.substring(0, slash(s))), Integer.parseInt(s.substring(slash(s) + 1))); }
        ParcelFileDescriptor p = b.establish();
        if (p == null) {                                                         // the person took the permission back in Android's own settings
            give(word("refused"));
            throw new IOException("Android does not let Iter open a VPN");
        }
        if (loud) Log.d(TAG, "a new network was laid");
        return p;
    }

    /** The network that the second hand has gone on holding since Android ended the process before this one, if it still stands. */
    private ParcelFileDescriptor back(String address) throws Exception {
        if (hands().isEmpty() || !there(InetAddress.getByName(address.substring(0, slash(address))))) return null;
        IBinder h = hand(3000);
        if (h == null) return null;
        Parcel in = Parcel.obtain(), out = Parcel.obtain();
        try {
            h.transact(Hand.GIVE, in, out, 0);
            out.readException();
            ParcelFileDescriptor p = out.readInt() == 0 ? null : out.readFileDescriptor();
            if (loud) Log.d(TAG, "the second hand gave back " + p);
            return p;
        } catch (RemoteException | RuntimeException e) {
            note("the second hand", e);
            return null;
        } finally {
            in.recycle();
            out.recycle();
        }
    }

    /** Whether Android still sends what the apps say into a network with this address. */
    private boolean there(InetAddress own) {
        for (Network n : net.getAllNetworks()) {
            NetworkCapabilities x = net.getNetworkCapabilities(n);
            LinkProperties l = net.getLinkProperties(n);
            if (x == null || l == null || !x.hasTransport(NetworkCapabilities.TRANSPORT_VPN)) continue;
            for (LinkAddress a : l.getLinkAddresses()) if (own.equals(a.getAddress())) return true;
        }
        return false;
    }

    private void lift() {
        ParcelFileDescriptor p = laid;
        laid = null;
        release();
        if (p != null) try { p.close(); } catch (IOException ignored) { }
        later(2500);
    }

    // ---------- the second hand (all of it on the road) ----------

    private final Object joint = new Object();
    private IBinder hand;                                                        // the second process, once it is there (guarded by joint)
    private boolean sent;                                                        // it was asked for (the same)
    private final IBinder me = new Binder();                                     // by which it hears that this process is gone
    private final ServiceConnection link = new ServiceConnection() {
        @Override public void onServiceConnected(ComponentName n, IBinder b) {
            synchronized (joint) { if (!sent) return; hand = b; joint.notifyAll(); }
            road.execute(new Runnable() { @Override public void run() { share(); } });
        }
        @Override public void onServiceDisconnected(ComponentName n) { synchronized (joint) { hand = null; } }   // Android starts it again
    };

    /** The second process. If it is not there it is asked for, and waited for so long. */
    private IBinder hand(long patience) {
        synchronized (joint) {
            if (!sent) sent = c.bindService(new Intent(c, Hand.class), link, Context.BIND_AUTO_CREATE | Context.BIND_IMPORTANT);
            try {
                for (long end = SystemClock.elapsedRealtime() + patience, left; sent && hand == null && (left = end - SystemClock.elapsedRealtime()) > 0; ) joint.wait(left);
            } catch (InterruptedException ignored) { }
            return hand;
        }
    }

    /** The second hand takes hold of the network that stands. If it is not there yet, it does so when it comes. */
    private void share() {
        ParcelFileDescriptor p = laid;
        IBinder h = p == null ? null : hand(0);
        if (h == null) return;
        Parcel in = Parcel.obtain(), out = Parcel.obtain();
        try {
            in.writeStrongBinder(me);
            in.writeFileDescriptor(p.getFileDescriptor());
            h.transact(Hand.HOLD, in, out, 0);
            out.readException();
        } catch (RemoteException | RuntimeException e) {
            note("the second hand", e);
            synchronized (joint) { if (hand == h) hand = null; }
        } finally {
            in.recycle();
            out.recycle();
        }
    }

    private List<Integer> hands() {
        List<Integer> out = new ArrayList<>();
        List<ActivityManager.RunningAppProcessInfo> l = ((ActivityManager) c.getSystemService(Context.ACTIVITY_SERVICE)).getRunningAppProcesses();
        if (l != null) for (ActivityManager.RunningAppProcessInfo i : l) if (i.processName.endsWith(":hand")) out.add(i.pid);
        return out;
    }

    /** The second hand lets go: its process ends, also one that was left from before this one began. */
    private void release() {
        synchronized (joint) {
            if (sent) try { c.unbindService(link); } catch (RuntimeException e) { note("the second hand", e); }
            sent = false;
            hand = null;
        }
        for (int pid : hands()) Process.killProcess(pid);
    }

    private void outside(JSONObject m) {
        JSONObject a = word("answer");
        Tunnel t;
        synchronized (this) { t = service; }
        JSONArray l = m.optJSONArray("fds");
        boolean ok = t != null && l != null && l.length() > 0;
        for (int i = 0; ok && i < l.length(); i++) ok = t.protect(l.optInt(i, -1));
        if (!ok) put(a, "err", "the tunnel's own sockets could not be taken out of the tunnel");
        answer(m, a);
    }

    /** Android has given the VPN to another app, or the person has ended it in Android's settings. */
    void taken() {
        road.execute(new Runnable() { @Override public void run() { give(word("taken")); lift(); } });
    }

    private void find(JSONObject m) {
        JSONObject a = word("answer");
        try {
            Network n = under;
            if (n == null) throw new IOException("no network");
            JSONArray l = new JSONArray();
            for (InetAddress x : n.getAllByName(m.optString("host"))) l.put(x.getHostAddress());
            put(a, "list", l);
        } catch (Exception e) {
            put(a, "err", why(e));
        }
        answer(m, a);
    }

    // ---------- how things stand, and the seal at the top of the screen ----------

    private void stands(JSONObject m) {
        state = m;
        String s = m.optString("state");
        boolean on = "on".equals(s) || "lost".equals(s) || (("opening".equals(s) || taking) && kept.getBoolean("on", false));   // moving from one country to another, too
        SharedPreferences.Editor e = kept.edit().putBoolean("on", on).putInt("start", starts()).putString("when", m.optString("when"));
        if (!on || "on".equals(s)) { vain = 0; e.putInt("vain", 0); }
        e.apply();
        mind();
        arrivals("wifi".equals(m.optString("when")));
        if (!m.optBoolean("waits")) waited = 0; else if (waited == 0) waited = SystemClock.elapsedRealtime();
        if ("off".equals(s)) later(2500);
        seal();
    }

    String when() { return kept.getString("when", "press"); }

    boolean isOff() { return "off".equals(state.optString("state", "off")); }

    private long linger, waited;                                                 // until then the service stays, though Iter is off; since then Iter waits for a way out

    /** Looks, a little later, whether the service is still needed. */
    private void later(final long ms) {
        main.post(new Runnable() { @Override public void run() {
            main.removeCallbacks(rest);
            main.postDelayed(rest, Math.max(ms, linger - SystemClock.elapsedRealtime()));
        } });
    }

    /** Nothing is open and nothing is awaited: the service ends. */
    private final Runnable rest = new Runnable() {
        @Override public void run() {
            Tunnel t;
            if (taking || (waited != 0 && isOff() && SystemClock.elapsedRealtime() - waited < 600_000)) { main.postDelayed(rest, 15_000); return; }   // the internet is not there yet
            synchronized (Hub.this) {
                if (service == null || laid != null || !isOff()) return;
                t = service;
                service = null;
            }
            t.stopForeground(true);
            t.stopSelf();
        }
    };

    void seal() {
        Tunnel t;
        synchronized (this) { t = service; }
        if (t == null) return;
        if (laid != null && !state.optBoolean("seal", true)) t.stopForeground(true);  // Android itself keeps the service while its network stands
        else foreground(t);
    }

    void foreground(Tunnel t) {
        try { t.startForeground(SEAL, notice()); } catch (RuntimeException e) { note("the seal could not be shown", e); }
    }

    private PendingIntent window() {
        return PendingIntent.getActivity(c, 0, new Intent(c, Front.class).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK), PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT);
    }

    private Notification notice() {
        JSONObject s = state;
        Notification.Builder b;
        if (Build.VERSION.SDK_INT >= 26) {
            NotificationManager nm = (NotificationManager) c.getSystemService(Context.NOTIFICATION_SERVICE);
            NotificationChannel ch = new NotificationChannel("seal", "Iter", NotificationManager.IMPORTANCE_LOW);
            ch.setShowBadge(false);
            nm.createNotificationChannel(ch);
            b = new Notification.Builder(c, "seal");
        } else {
            b = new Notification.Builder(c).setPriority(Notification.PRIORITY_LOW);
        }
        boolean off = isOff();
        long since = s.optLong("since");
        b.setSmallIcon(R.drawable.seal).setContentTitle(s.optString("text", "Iter")).setContentIntent(window()).setOngoing(true).setShowWhen(since > 0)
            .setCategory(Notification.CATEGORY_SERVICE).setVisibility(Notification.VISIBILITY_PUBLIC).setColor("lost".equals(s.optString("state")) ? 0xffb0563f : 0xff2f4a8f);
        if (since > 0) b.setWhen(since);
        if (!off) {
            PendingIntent p = PendingIntent.getBroadcast(c, 0, new Intent(OFF, null, c, Woken.class), PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT);
            b.addAction(new Notification.Action.Builder(null, s.optString("off", "Off"), p).build());
        }
        return b.build();
    }

    // ---------- started by Android, not by a person ----------

    /** The tablet was switched on, or has joined a network: Iter connects, if the person chose that it should. */
    void awake(String word) {
        boolean again = "again".equals(word);                                    // something may still be held (Hand): the other half takes it up, or lets it go
        try { if (VpnService.prepare(c) != null && !again) return; } catch (RuntimeException e) { if (!again) return; }
        linger = SystemClock.elapsedRealtime() + 9000;                           // long enough to hear what network this is
        try { begin(); } catch (RuntimeException e) { note("Android does not let Iter start now", e); if (!again) return; }
        give(word(word));
    }

    /**
     * While its tunnel is open, or is still to be taken up again, Iter has Android look in on it: if it is gone by then, it begins anew, and the first
     * lines above see to the rest. An update makes that needful. Android only queues its order to end the old version, and on a busy tablet the order
     * comes so late that it ends the new one as well, in its first moments, and forgets that it was running. So the wait is short at first; the long
     * one wakes no sleeping tablet.
     */
    void mind() {
        AlarmManager a = (AlarmManager) c.getSystemService(Context.ALARM_SERVICE);
        PendingIntent p = PendingIntent.getBroadcast(c, 2, new Intent(STILL, null, c, Woken.class), PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT);
        long now = SystemClock.elapsedRealtime();
        if (!taking && !kept.getBoolean("on", false)) a.cancel(p);
        else if (taking || now - born < 30_000) a.set(AlarmManager.ELAPSED_REALTIME_WAKEUP, now + (5000L << Math.min(vain, 6)), p);
        else a.set(AlarmManager.ELAPSED_REALTIME, now + 300_000, p);
    }

    /** What Iter does by itself on other people's Wi-Fi, it must be woken for: Android tells it when a network arrives. */
    private void arrivals(boolean on) {
        if (on == kept.getBoolean("arrivals", false) && !(on && !asked)) return;
        asked = true;
        PendingIntent p = PendingIntent.getBroadcast(c, 1, new Intent(NET, null, c, Woken.class), PendingIntent.FLAG_UPDATE_CURRENT | (Build.VERSION.SDK_INT >= 31 ? PendingIntent.FLAG_MUTABLE : 0));
        try {
            if (on) net.registerNetworkCallback(new NetworkRequest.Builder().addTransportType(NetworkCapabilities.TRANSPORT_WIFI).addCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET).build(), p);
            else net.unregisterNetworkCallback(p);
            kept.edit().putBoolean("arrivals", on).apply();
        } catch (RuntimeException e) {
            note("arrivals", e);
        }
    }

    private boolean asked;                                                       // since the app began (a tablet switched off forgets it)

    // ---------- the network the tablet is on, beside the tunnel ----------

    private final Map<Network, NetworkCapabilities> can = new LinkedHashMap<>();
    private final Map<Network, LinkProperties> links = new LinkedHashMap<>();
    private String told = "";

    private void watch() {
        net.registerNetworkCallback(new NetworkRequest.Builder().addCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET).addCapability(NetworkCapabilities.NET_CAPABILITY_NOT_VPN).build(), new ConnectivityManager.NetworkCallback() {
            @Override public void onCapabilitiesChanged(Network n, NetworkCapabilities x) { synchronized (can) { can.put(n, x); } looked(); }
            @Override public void onLinkPropertiesChanged(Network n, LinkProperties x) { synchronized (can) { links.put(n, x); } looked(); }
            @Override public void onLost(Network n) { synchronized (can) { can.remove(n); links.remove(n); } looked(); }
        });
        looked();
    }

    private static int rank(NetworkCapabilities x) {
        int r = x.hasCapability(NetworkCapabilities.NET_CAPABILITY_VALIDATED) ? 10 : 0;
        return r + (x.hasTransport(NetworkCapabilities.TRANSPORT_ETHERNET) ? 3 : x.hasTransport(NetworkCapabilities.TRANSPORT_WIFI) ? 2 : 1);
    }

    /** Looks at the network again, and says so if anything about it is new. */
    void looked() {
        JSONObject m = word("net");
        synchronized (can) {
            Network best = null;
            for (Map.Entry<Network, NetworkCapabilities> e : can.entrySet()) if (best == null || rank(e.getValue()) >= rank(can.get(best))) best = e.getKey();
            under = best;
            if (best != null) {
                NetworkCapabilities x = can.get(best);
                boolean wifi = x.hasTransport(NetworkCapabilities.TRANSPORT_WIFI);
                String name = wifi ? name() : "";
                LinkProperties l = links.get(best);
                boolean four = l == null;
                if (l != null) for (LinkAddress a : l.getLinkAddresses()) four |= a.getAddress() instanceof Inet4Address;
                boolean ever = Build.VERSION.SDK_INT < 29 || c.checkSelfPermission(Manifest.permission.ACCESS_BACKGROUND_LOCATION) == PackageManager.PERMISSION_GRANTED;
                put(m, "id", best.toString()); put(m, "name", name); put(m, "wifi", wifi); put(m, "ask", wifi && (name.isEmpty() || !ever));
                put(m, "always", ever || Build.VERSION.SDK_INT < 30 ? "" : String.valueOf(c.getPackageManager().getBackgroundPermissionOptionLabel()));
                put(m, "internet", x.hasCapability(NetworkCapabilities.NET_CAPABILITY_VALIDATED)); put(m, "online", true); put(m, "v6", !four);
            }
            String s = m.toString();
            if (s.equals(told)) return;
            told = s;
            give(m);
        }
    }

    /** The name of the Wi-Fi network, if Android tells it: only to an app that may know where the tablet is. */
    @SuppressWarnings("deprecation")
    private String name() {
        try {
            WifiInfo i = ((WifiManager) c.getSystemService(Context.WIFI_SERVICE)).getConnectionInfo();
            String s = i == null ? null : i.getSSID();
            if (s == null || s.length() < 3 || !s.startsWith("\"") || !s.endsWith("\"")) return "";
            return s.substring(1, s.length() - 1);
        } catch (RuntimeException e) {
            return "";
        }
    }

    // ---------- the tablet's key store ----------

    private void crypt(JSONObject m) {
        JSONObject a = word("answer");
        boolean close = "seal".equals(m.optString("t"));
        try {
            byte[] data = Base64.decode(m.optString("data"), Base64.DEFAULT), out;
            byte[] name = ("Iter " + m.optString("name")).getBytes(StandardCharsets.UTF_8);
            KeyStore ks = KeyStore.getInstance("AndroidKeyStore");
            ks.load(null);
            SecretKey k = (SecretKey) ks.getKey("iter", null);
            if (k == null && !close) throw new AEADBadTagException("the key is gone");
            if (k == null) {
                KeyGenerator g = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore");
                g.init(new KeyGenParameterSpec.Builder("iter", KeyProperties.PURPOSE_ENCRYPT | KeyProperties.PURPOSE_DECRYPT).setBlockModes(KeyProperties.BLOCK_MODE_GCM)
                    .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE).setKeySize(256).build());
                k = g.generateKey();
            }
            Cipher x = Cipher.getInstance("AES/GCM/NoPadding");
            if (close) {
                x.init(Cipher.ENCRYPT_MODE, k);
                x.updateAAD(name);
                byte[] iv = x.getIV(), body = x.doFinal(data);
                out = new byte[1 + iv.length + body.length];
                out[0] = (byte) iv.length;
                System.arraycopy(iv, 0, out, 1, iv.length);
                System.arraycopy(body, 0, out, 1 + iv.length, body.length);
            } else {
                int n = data.length == 0 ? 0 : data[0];
                if (n < 12 || n > 16 || data.length < 1 + n + 16) throw new AEADBadTagException("cut short");
                x.init(Cipher.DECRYPT_MODE, k, new GCMParameterSpec(128, data, 1, n));
                x.updateAAD(name);
                out = x.doFinal(data, 1 + n, data.length - 1 - n);
            }
            put(a, "data", Base64.encodeToString(out, Base64.NO_WRAP));
        } catch (AEADBadTagException | KeyPermanentlyInvalidatedException e) {
            put(a, "err", "never");
        } catch (Exception e) {
            put(a, "err", why(e));
        }
        answer(m, a);
    }
}
