// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
package app.iter.tunnel;

import android.Manifest;
import android.annotation.SuppressLint;
import android.app.Activity;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.content.res.Configuration;
import android.location.LocationManager;
import android.net.Uri;
import android.net.VpnService;
import android.os.Build;
import android.os.Bundle;
import android.os.SystemClock;
import android.provider.DocumentsContract;
import android.provider.Settings;
import android.util.Base64;
import android.util.Log;
import android.view.View;
import android.view.ViewGroup;
import android.view.Window;
import android.webkit.ConsoleMessage;
import android.webkit.JavascriptInterface;
import android.webkit.RenderProcessGoneDetail;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceRequest;
import android.webkit.WebResourceResponse;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;

import org.json.JSONException;
import org.json.JSONObject;

import java.io.ByteArrayInputStream;
import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.util.Collections;

/**
 * Iter's page in Android's web view. The page is answered from inside the app, at an address of its own; every other address is refused,
 * so nothing it could ask for would leave the tablet. What needs a person's answer (a file, a VPN, the name of the network) is asked here.
 */
public final class Front extends Activity {
    private static final String HOST = "iter.localhost", HOME = "https://" + HOST + "/";
    private static final int VPN = 1, FILE = 2, NAME = 3, ALWAYS = 4, NOTICE = 5;
    private static final int DAY = 0xfff2f1fb, NIGHT = 0xff11101b;

    private Hub hub;
    private WebView web;
    private boolean alive;                                                       // the page has said that it is there
    private JSONObject asked;                                                    // what waits for a person's answer
    private String pick = "";                                                    // a country another app asked for

    @SuppressLint({"SetJavaScriptEnabled", "AddJavascriptInterface"})
    @Override protected void onCreate(Bundle b) {
        super.onCreate(b);
        hub = Hub.of(this);
        String look = getPreferences(Context.MODE_PRIVATE).getString("look", night() ? "night" : "day");
        if (Hub.loud) WebView.setWebContentsDebuggingEnabled(true);
        web = new WebView(this);
        WebSettings s = web.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);
        s.setAllowFileAccess(false);
        s.setAllowContentAccess(false);
        s.setTextZoom(100);
        s.setMediaPlaybackRequiresUserGesture(false);
        web.setOverScrollMode(View.OVER_SCROLL_NEVER);
        web.addJavascriptInterface(this, "IterHost");
        web.setWebChromeClient(new WebChromeClient() {
            @Override public boolean onConsoleMessage(ConsoleMessage m) { if (Hub.loud) Log.i(Hub.TAG, "page: " + m.message() + " (" + m.lineNumber() + ")"); return true; }
        });
        web.setWebViewClient(new WebViewClient() {
            @Override public WebResourceResponse shouldInterceptRequest(WebView v, WebResourceRequest r) { return page(r.getUrl()); }
            @Override public boolean shouldOverrideUrlLoading(WebView v, WebResourceRequest r) { return !HOST.equals(r.getUrl().getHost()); }
            @Override public boolean onRenderProcessGone(WebView v, RenderProcessGoneDetail d) { recreate(); return true; }   // the page begins again; the tunnel is not touched
        });
        dress(look);
        setContentView(web);
        web.loadUrl(HOME);
        named(getIntent());
    }

    private WebResourceResponse page(Uri u) {
        if (u != null && HOST.equals(u.getHost()) && ("/".equals(u.getPath()) || "".equals(u.getPath()))) {
            try {
                return new WebResourceResponse("text/html", "utf-8", 200, "OK", Collections.singletonMap("Cache-Control", "no-store"), getAssets().open("Iter.html"));
            } catch (IOException e) {
                Hub.note("the page is not in the app", e);
            }
        }
        return new WebResourceResponse("text/plain", "utf-8", 404, "None", Collections.<String, String>emptyMap(), new ByteArrayInputStream(new byte[0]));
    }

    private boolean night() { return (getResources().getConfiguration().uiMode & Configuration.UI_MODE_NIGHT_MASK) == Configuration.UI_MODE_NIGHT_YES; }

    /** The tablet's own bars, and the ground before the page is drawn, follow the page's Day or Night. */
    private void dress(String look) {
        boolean dark = "night".equals(look);
        int ground = dark ? NIGHT : DAY;
        Window w = getWindow();
        w.setStatusBarColor(ground);
        w.getDecorView().setBackgroundColor(ground);
        web.setBackgroundColor(ground);
        int bars = dark ? 0 : View.SYSTEM_UI_FLAG_LIGHT_STATUS_BAR;
        if (Build.VERSION.SDK_INT >= 26) {
            w.setNavigationBarColor(ground);
            if (!dark) bars |= View.SYSTEM_UI_FLAG_LIGHT_NAVIGATION_BAR;
        }
        w.getDecorView().setSystemUiVisibility(bars);
        getPreferences(Context.MODE_PRIVATE).edit().putString("look", look).apply();
    }

    // ---------- the page speaks ----------

    /** IterHost.post, on a thread of the web view's own. */
    @JavascriptInterface public void post(String j) {
        final JSONObject m;
        try { m = new JSONObject(j); } catch (JSONException e) { return; }
        runOnUiThread(new Runnable() { @Override public void run() { said(m); } });
    }

    private void said(JSONObject m) {
        switch (m.optString("t")) {
            case "hello":
                alive = true;
                hear(Hub.put(Hub.word("look"), "night", night()));
                hub.pass(m);
                picked();
                break;
            case "page": dress(m.optString("look")); hub.pass(m); break;
            case "load": asked = m; choose(); break;
            case "connect": connect(m); break;
            case "wifi-ask": name(); break;
            default: hub.pass(m);
        }
    }

    void hear(JSONObject m) {
        if (alive && m != null) web.evaluateJavascript("Iter.hear(" + JSONObject.quote(m.toString()) + ")", null);
    }

    // ---------- what a person is asked ----------

    @SuppressWarnings("deprecation")
    private void connect(JSONObject m) {
        Intent ask;
        try { ask = VpnService.prepare(this); } catch (RuntimeException e) { hub.give(Hub.word("refused")); return; }
        if (ask != null) {
            asked = m;
            try { startActivityForResult(ask, VPN); } catch (RuntimeException e) { hub.give(Hub.word("refused")); }
            return;
        }
        hub.pass(m);
        if (Build.VERSION.SDK_INT >= 33 && checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED && !getPreferences(MODE_PRIVATE).getBoolean("notice", false)) {
            getPreferences(MODE_PRIVATE).edit().putBoolean("notice", true).apply();
            requestPermissions(new String[]{Manifest.permission.POST_NOTIFICATIONS}, NOTICE);
        }
    }

    @SuppressWarnings("deprecation")
    private void choose() {
        Intent i = new Intent(Intent.ACTION_OPEN_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE).setType("*/*");
        if (Build.VERSION.SDK_INT >= 26) i.putExtra(DocumentsContract.EXTRA_INITIAL_URI, DocumentsContract.buildDocumentUri("com.android.externalstorage.documents", "primary:Download"));
        try {
            startActivityForResult(i, FILE);
        } catch (RuntimeException e) {                                           // a tablet without that chooser has the older one
            try { startActivityForResult(new Intent(Intent.ACTION_GET_CONTENT).addCategory(Intent.CATEGORY_OPENABLE).setType("*/*"), FILE); } catch (RuntimeException x) { bad(); }
        }
    }

    private void bad() { hear(Hub.put(Hub.word("said"), "what", "bad")); }

    @Override protected void onActivityResult(int what, int how, Intent data) {
        final JSONObject m = asked;
        asked = null;
        if (what == VPN) {
            if (how == RESULT_OK && m != null) connect(m); else hub.give(Hub.word("refused"));
        } else if (what == FILE && how == RESULT_OK && data != null && data.getData() != null && m != null) {
            final Uri u = data.getData();
            new Thread(new Runnable() { @Override public void run() { read(u, m); } }, "file").start();
        }
    }

    /** Reads the file a person chose, and hands its words on. The window keeps nothing of it. */
    private void read(Uri u, JSONObject m) {
        try (InputStream in = getContentResolver().openInputStream(u)) {
            ByteArrayOutputStream out = new ByteArrayOutputStream();
            byte[] b = new byte[8192];
            for (int n; in != null && (n = in.read(b)) > 0 && out.size() <= 64 << 10; ) out.write(b, 0, n);
            hub.pass(Hub.put(m, "text", Base64.encodeToString(out.toByteArray(), Base64.NO_WRAP)));
        } catch (IOException | RuntimeException e) {
            runOnUiThread(new Runnable() { @Override public void run() { bad(); } });
        }
    }

    private boolean may(String what) { return checkSelfPermission(what) == PackageManager.PERMISSION_GRANTED; }

    private long since;                                                          // when a permission was asked for

    private void ask(int what, String... names) { since = SystemClock.elapsedRealtime(); requestPermissions(names, what); }

    /** Android tells an app the name of its Wi-Fi network only if the app may know where the tablet is, and only while that is switched on;
        and from Android 10, while the app's page is closed, only if it may always know. */
    @SuppressWarnings("deprecation")
    private void name() {
        final String near = Manifest.permission.ACCESS_COARSE_LOCATION, fine = Manifest.permission.ACCESS_FINE_LOCATION, ever = Manifest.permission.ACCESS_BACKGROUND_LOCATION;
        if (!may(fine)) { if (Build.VERSION.SDK_INT == 29) ask(NAME, near, fine, ever); else ask(NAME, near, fine); return; }
        if (Build.VERSION.SDK_INT >= 29 && !may(ever)) { ask(ALWAYS, ever); return; }
        LocationManager l = (LocationManager) getSystemService(LOCATION_SERVICE);
        boolean on = l != null && (Build.VERSION.SDK_INT >= 28 ? l.isLocationEnabled() : Settings.Secure.getInt(getContentResolver(), Settings.Secure.LOCATION_MODE, 0) != 0);
        if (!on) try { startActivity(new Intent(Settings.ACTION_LOCATION_SOURCE_SETTINGS)); } catch (RuntimeException ignored) { }
        hub.looked();
    }

    @Override public void onRequestPermissionsResult(int what, String[] names, int[] how) {
        if (what == NOTICE) { hub.seal(); return; }                              // it was shown before Android allowed it: once more
        if (what != NAME && what != ALWAYS) return;
        if (may(what == NAME ? Manifest.permission.ACCESS_FINE_LOCATION : Manifest.permission.ACCESS_BACKGROUND_LOCATION)) { name(); return; }
        if (SystemClock.elapsedRealtime() - since < 400)                         // Android asked nothing: after two refusals only its own settings can change that
            try { startActivity(new Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.fromParts("package", getPackageName(), null))); } catch (RuntimeException ignored) { }
        hub.looked();
    }

    // ---------- the window's own life ----------

    /** iter:FR, from another app: the page chooses that country, and does not connect. */
    private void named(Intent i) {
        Uri u = i == null ? null : i.getData();
        String s = u == null || !"iter".equalsIgnoreCase(u.getScheme()) ? null : u.getSchemeSpecificPart();
        if (s == null) return;
        s = s.replace("/", "").toUpperCase(java.util.Locale.ROOT);
        if (!s.matches("[A-Z]{2}")) return;
        pick = s;
        picked();
    }

    private void picked() {
        if (!alive || pick.isEmpty()) return;
        hear(Hub.put(Hub.word("pick"), "country", pick));
        pick = "";
    }

    @Override protected void onNewIntent(Intent i) { super.onNewIntent(i); setIntent(i); named(i); }

    @Override public void onConfigurationChanged(Configuration n) { super.onConfigurationChanged(n); hear(Hub.put(Hub.word("look"), "night", night())); }

    @Override protected void onStart() { super.onStart(); hub.opened(this); web.onResume(); }

    @Override protected void onStop() { web.onPause(); super.onStop(); }

    @Override protected void onDestroy() {
        hub.closed(this, isFinishing());
        alive = false;
        ((ViewGroup) web.getParent()).removeView(web);
        web.destroy();
        super.onDestroy();
    }

    @SuppressWarnings("deprecation")
    @Override public void onBackPressed() {
        web.evaluateJavascript("Iter.back()", new android.webkit.ValueCallback<String>() {
            @Override public void onReceiveValue(String v) { if (!"true".equals(v)) moveTaskToBack(true); }
        });
    }
}
