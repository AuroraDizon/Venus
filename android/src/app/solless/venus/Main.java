package app.solless.venus;

import android.annotation.SuppressLint;
import android.app.Activity;
import android.content.*;
import android.graphics.Color;
import android.os.*;
import android.provider.Settings;
import android.speech.tts.*;
import android.view.View;
import android.webkit.*;
import android.widget.FrameLayout;
import java.io.*;
import java.nio.charset.StandardCharsets;
import java.util.List;
import org.json.*;

/** The window. The screens are in web/, and the reading is in Reader. */
public class Main extends Activity implements Reader.Page {
    private WebView web;
    private FrameLayout frame;
    private SharedPreferences prefs;
    private TextToSpeech samples; // for trying voices
    private volatile String voices = "[]", chosen = "";
    private boolean loaded, asked;
    private String saveText, saveKind;

    @SuppressLint({"SetJavaScriptEnabled", "AddJavascriptInterface"})
    @Override protected void onCreate(Bundle saved) {
        super.onCreate(saved);
        prefs = getSharedPreferences("venus", MODE_PRIVATE);
        frame = new FrameLayout(this);
        frame.setBackgroundColor(prefs.getInt("night", Color.parseColor("#0d0815")));
        web = new WebView(this);
        web.setBackgroundColor(Color.TRANSPARENT);
        web.setOverScrollMode(View.OVER_SCROLL_NEVER);
        web.getSettings().setJavaScriptEnabled(true);
        web.getSettings().setTextZoom(100); // Venus has a letter size of its own
        web.addJavascriptInterface(new Phone(), "Phone");
        web.setWebViewClient(new WebViewClient() {
            @Override public void onPageFinished(WebView v, String u) { loaded = true; changed(true); tell("voices", voices); tell("floats", String.valueOf(Float.wanted(Main.this))); taps(); }
        });
        frame.addView(web, new FrameLayout.LayoutParams(-1, -1));
        frame.setOnApplyWindowInsetsListener((v, in) -> {
            v.setPadding(in.getSystemWindowInsetLeft(), in.getSystemWindowInsetTop(), in.getSystemWindowInsetRight(), in.getSystemWindowInsetBottom());
            return in.consumeSystemWindowInsets();
        });
        frame.setSystemUiVisibility(View.SYSTEM_UI_FLAG_LAYOUT_STABLE | View.SYSTEM_UI_FLAG_LAYOUT_FULLSCREEN | View.SYSTEM_UI_FLAG_LAYOUT_HIDE_NAVIGATION);
        setContentView(frame);
        web.loadDataWithBaseURL("https://venus.invalid/", asset("index.html"), "text/html", "utf-8", null);
    }

    private String asset(String name) {
        ByteArrayOutputStream o = new ByteArrayOutputStream();
        try (InputStream in = getAssets().open(name)) {
            byte[] b = new byte[1 << 16];
            for (int n; (n = in.read(b)) > 0; ) o.write(b, 0, n);
        } catch (IOException e) { throw new IllegalStateException(e); }
        return new String(o.toByteArray(), StandardCharsets.UTF_8);
    }

    @Override protected void onStart() {
        super.onStart();
        Reader.page = this;
        Float.show(this); // also when the permission was just given
        if (loaded) tell("floats", String.valueOf(Float.wanted(this)));
        taps();
        if (loaded) changed(true);
        listVoices(); // again each time: more may have been installed
    }

    @Override protected void onStop() {
        super.onStop();
        if (Reader.page == this) Reader.page = null;
        if (samples != null) { samples.shutdown(); samples = null; }
    }

    @Override protected void onDestroy() {
        web.destroy();
        super.onDestroy();
    }

    /** Tells whether reading from a tap is allowed, and goes there when the floating planet asked for it. */
    private void taps() {
        if (!loaded) return;
        boolean go = getIntent().getBooleanExtra("tap", false);
        getIntent().removeExtra("tap");
        tell("taps", (Screen.me != null) + "," + go);
    }

    @Override protected void onNewIntent(Intent i) { super.onNewIntent(i); setIntent(i); taps(); }
    @Override protected void onResume() { super.onResume(); web.postDelayed(this::taps, 700); }

    private void listVoices() {
        if (samples != null) samples.shutdown();
        TextToSpeech[] t = {null};
        t[0] = samples = Reader.open(this, status -> new Handler(Looper.getMainLooper()).post(() -> {
            if (t[0] != samples || samples == null) return;
            List<Voice> l = status == TextToSpeech.SUCCESS ? Voices.all(samples) : new java.util.ArrayList<>();
            Voice first = Voices.first(l);
            String want = prefs.getString("voice", "");
            boolean has = false;
            for (Voice v : l) has |= v.getName().equals(want);
            chosen = has ? want : first == null ? "" : first.getName();
            try { voices = Voices.list(l).toString(); } catch (JSONException e) { voices = "[]"; }
            tell("voices", voices);
            for (Voice v : l) if (v.getName().equals(chosen)) Voices.fetch(samples, v);
        }));
    }

    @Override protected void onActivityResult(int code, int result, Intent data) {
        super.onActivityResult(code, result, data);
        if (code != 2) return;
        android.net.Uri to = result == RESULT_OK && data != null ? data.getData() : null;
        String text = saveText, kind = saveKind;
        saveText = null;
        if (to == null) return;
        if (text == null) { tell("saved", "'Android closed Venus meanwhile. Please save it again.'"); return; }
        new Thread(() -> {
            String how = "Saved.";
            try (OutputStream out = getContentResolver().openOutputStream(to, "wt")) { Files.write(out, text, kind); }
            catch (IOException | RuntimeException e) { how = "It couldn’t be saved. " + e.getMessage(); }
            String say = JSONObject.quote(how);
            runOnUiThread(() -> tell("saved", say));
        }).start();
    }

    @Override public void onBackPressed() {
        web.evaluateJavascript("back()", r -> { if (!"true".equals(r)) moveTaskToBack(true); });
    }

    private void tell(String what, String with) {
        if (loaded && !isDestroyed()) web.evaluateJavascript(what + "(" + with + ")", null);
    }

    @Override public void shelf() { tell("shelved", ""); }
    @Override public void changed(boolean text) { tell("now", Reader.state(text).toString()); }

    /** What the screens can ask for. */
    public final class Phone {
        @JavascriptInterface public void read(String text, int from) {
            runOnUiThread(() -> {
                if (samples != null) samples.stop();
                if (Build.VERSION.SDK_INT >= 33 && !asked && checkSelfPermission("android.permission.POST_NOTIFICATIONS") != android.content.pm.PackageManager.PERMISSION_GRANTED) {
                    asked = true; // for the buttons in the notification; reading works without
                    requestPermissions(new String[]{"android.permission.POST_NOTIFICATIONS"}, 1);
                }
                Reader.read(Main.this, text, from);
            });
        }
        private void with(java.util.function.Consumer<Reader> f) { runOnUiThread(() -> { if (Reader.me != null) f.accept(Reader.me); }); }
        @JavascriptInterface public void toggle() { with(r -> r.pause(!Reader.paused)); }
        @JavascriptInterface public void stop() { with(r -> r.end("")); }
        @JavascriptInterface public void skip(int by) { with(r -> r.skip(by)); }
        @JavascriptInterface public void seek(int place) { with(r -> r.seek(place)); }
        @JavascriptInterface public String voice() { return chosen; }
        @JavascriptInterface public void choose(String id) {
            chosen = id;
            prefs.edit().putString("voice", id).apply();
            runOnUiThread(() -> {
                if (samples != null) for (Voice v : Voices.all(samples)) if (v.getName().equals(id)) Voices.fetch(samples, v);
                if (Reader.me != null) Reader.me.again();
            });
        }
        @JavascriptInterface public float speed() { return Reader.speed(Main.this); }
        @JavascriptInterface public void speed(float v) {
            prefs.edit().putFloat("speed", Math.max(.5f, Math.min(3, v))).apply();
            with(Reader::again);
        }
        @JavascriptInterface public void hear(String id, String line) {
            runOnUiThread(() -> {
                if (samples == null) return;
                if (Reader.me != null) Reader.me.pause(true);
                for (Voice v : Voices.all(samples)) if (v.getName().equals(id)) samples.setVoice(v);
                samples.speak(line, TextToSpeech.QUEUE_FLUSH, null, "sample");
            });
        }
        @JavascriptInterface public String shelf() { return Shelf.list(Main.this); }
        @JavascriptInterface public String kept(String id, boolean text) { return Shelf.text(Main.this, id); }
        @JavascriptInterface public String keepText(String id, String text) { return Shelf.keep(Main.this, id, text); }
        @JavascriptInterface public void drop(String id) { Shelf.drop(Main.this, id); }
        @JavascriptInterface public void save(String text, String kind) {
            runOnUiThread(() -> {
                saveText = text;
                saveKind = kind;
                try { startActivityForResult(new Intent(Intent.ACTION_CREATE_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE).setType(Files.mime(kind)).putExtra(Intent.EXTRA_TITLE, Files.name(text) + "." + kind), 2); }
                catch (RuntimeException e) { tell("saved", "'This phone has no place to save files.'"); }
            });
        }
        @JavascriptInterface public String kept(String k) { return prefs.getString("page." + k, ""); }
        @JavascriptInterface public void keep(String k, String v) { prefs.edit().putString("page." + k, v).apply(); }
        @JavascriptInterface public void color(String night, boolean day) {
            int c = Color.parseColor(night);
            prefs.edit().putInt("night", c).apply();
            runOnUiThread(() -> {
                frame.setBackgroundColor(c);
                int v = frame.getSystemUiVisibility(), light = View.SYSTEM_UI_FLAG_LIGHT_STATUS_BAR | View.SYSTEM_UI_FLAG_LIGHT_NAVIGATION_BAR;
                frame.setSystemUiVisibility(day ? v | light : v & ~light);
            });
        }
        @JavascriptInterface public void paint(String colors) {
            if (colors.equals(prefs.getString("paint", ""))) return;
            prefs.edit().putString("paint", colors).apply();
            runOnUiThread(() -> { if (Float.me != null) Float.me.restyle(); });
        }
        /** The floating planet on or off. Android has its own page for the permission. */
        @JavascriptInterface public void floating(boolean on) {
            prefs.edit().putBoolean("float", on).apply();
            runOnUiThread(() -> {
                if (!on) Float.remove();
                else if (Settings.canDrawOverlays(Main.this)) Float.show(Main.this);
                else {
                    try { startActivity(new Intent(Settings.ACTION_MANAGE_OVERLAY_PERMISSION, android.net.Uri.fromParts("package", getPackageName(), null))); }
                    catch (RuntimeException e) { tell("saved", "'This phone doesn’t allow floating windows.'"); }
                }
                tell("floats", String.valueOf(Float.wanted(Main.this)));
            });
        }
        /** Android's own page, where reading from a tap is allowed or not. */
        @JavascriptInterface public void allowTap() { runOnUiThread(() -> { try { startActivity(new Intent(Settings.ACTION_ACCESSIBILITY_SETTINGS)); } catch (RuntimeException e) { tell("saved", "'Open your phone’s Settings and look for Accessibility.'"); } }); }
        @JavascriptInterface public void appPage() { runOnUiThread(() -> { try { startActivity(new Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, android.net.Uri.fromParts("package", getPackageName(), null))); } catch (RuntimeException e) { /* no such page */ } }); }
        @JavascriptInterface public String clip() {
            ClipData c = getSystemService(ClipboardManager.class).getPrimaryClip();
            CharSequence t = c == null || c.getItemCount() == 0 ? null : c.getItemAt(0).coerceToText(Main.this);
            return t == null ? "" : t.toString();
        }
        @JavascriptInterface public void more() { // Android's own page for downloading voices
            runOnUiThread(() -> {
                for (Intent i : new Intent[]{new Intent(TextToSpeech.Engine.ACTION_INSTALL_TTS_DATA).setPackage("com.google.android.tts"), new Intent("com.android.settings.TTS_SETTINGS")}) {
                    try { startActivity(i); return; } catch (RuntimeException e) { /* the next one */ }
                }
            });
        }
    }
}
