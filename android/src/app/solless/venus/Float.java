package app.solless.venus;

import android.annotation.SuppressLint;
import android.app.*;
import android.content.*;
import android.content.res.Configuration;
import android.graphics.*;
import android.graphics.drawable.GradientDrawable;
import android.os.*;
import android.provider.Settings;
import android.text.*;
import android.text.style.*;
import android.view.*;
import android.widget.*;
import org.json.*;

/** The little planet that floats above other apps, and the small player it opens into. */
public class Float extends Service implements Reader.Page {
    static Float me;

    private WindowManager windows;
    private WindowManager.LayoutParams at;
    private Frame root;
    private Planet dot, inCard;
    private View card;
    private TextView words, speed, copied, tapped;
    private View veil; // over the screen while a place is chosen
    private ImageView play, back, next, save;
    private boolean open, reading; // the card is open; the copied text is wanted
    private String told = "";
    private int[] paint;
    private int homeX, homeY; // where the planet was before it opened
    private String natural = "", said = "";
    private final Handler main = new Handler(Looper.getMainLooper());

    static SharedPreferences prefs(Context c) { return c.getSharedPreferences("venus", MODE_PRIVATE); }
    static boolean wanted(Context c) { return prefs(c).getBoolean("float", false) && Settings.canDrawOverlays(c); }

    /** Shows the planet if it's wanted. Called while Venus can be seen or begins to read. */
    static void show(Context c) {
        if (!wanted(c)) return;
        if (me != null) { me.changed(true); return; }
        try { c.startForegroundService(new Intent(c, Float.class)); } catch (RuntimeException e) { /* Android doesn't allow it at this moment; the notification is still there */ }
    }

    static void remove() { if (me != null) me.stopSelf(); }

    @Override public IBinder onBind(Intent i) { return null; }

    private int dp(float v) { return Math.round(v * getResources().getDisplayMetrics().density); }

    @Override public int onStartCommand(Intent i, int flags, int id) {
        NotificationChannel ch = new NotificationChannel("floating", "Floating planet", NotificationManager.IMPORTANCE_MIN);
        ch.setShowBadge(false);
        getSystemService(NotificationManager.class).createNotificationChannel(ch);
        Notification n = new Notification.Builder(this, "floating").setSmallIcon(R.drawable.small).setContentTitle("The floating planet is on").setContentText("You can turn it off in Venus’s settings").setShowWhen(false)
            .setContentIntent(PendingIntent.getActivity(this, 2, new Intent(this, Main.class), PendingIntent.FLAG_IMMUTABLE)).build();
        if (Build.VERSION.SDK_INT >= 34) startForeground(2, n, 1 << 30); // "special use"
        else startForeground(2, n);
        if (!wanted(this)) { stopSelf(); return START_NOT_STICKY; }
        if (root == null) build();
        return START_STICKY;
    }

    @Override public void onCreate() { super.onCreate(); me = this; Reader.floating = this; }

    /** A frame that can tell when it's allowed to see the clipboard: Android only shows that to what's in front. */
    private final class Frame extends FrameLayout {
        Frame(Context c) { super(c); }
        @Override public void onWindowFocusChanged(boolean has) {
            super.onWindowFocusChanged(has);
            if (has && reading) main.postDelayed(Float.this::readCopied, 120);
        }
        @Override public boolean onTouchEvent(MotionEvent e) {
            if (e.getActionMasked() == MotionEvent.ACTION_OUTSIDE && open) { open(false); return true; }
            return super.onTouchEvent(e);
        }
    }

    /** The planet, with how far the reading is around it. */
    private final class Planet extends View {
        private final Paint p = new Paint(Paint.ANTI_ALIAS_FLAG | Paint.FILTER_BITMAP_FLAG);
        private final Path sign = new Path();
        private final boolean signed;
        Planet(Context c, boolean signed) { super(c); this.signed = signed; }
        @Override protected void onDraw(Canvas c) {
            float w = getWidth(), m = w / 2, r = m * .80f;
            p.setStyle(Paint.Style.FILL);
            p.setShader(new RadialGradient(m, m + w * .03f, m, new int[]{0x90000000, 0x70000000, 0}, new float[]{0, .82f, 1}, Shader.TileMode.CLAMP));
            c.drawCircle(m, m, m, p);
            p.setShader(null);
            p.setColor(paint[0] | 0xff000000);
            c.drawCircle(m, m, r * 1.04f, p);
            p.setColor(0xffffffff);
            c.drawBitmap(planet(), null, new RectF(m - r * .82f, m - r * .82f, m + r * .82f, m + r * .82f), p);
            p.setStyle(Paint.Style.STROKE);
            p.setStrokeWidth(w * .038f);
            RectF o = new RectF(m - r * .95f, m - r * .95f, m + r * .95f, m + r * .95f);
            p.setColor(paint[1] & 0xffffff | 0x50000000);
            c.drawOval(o, p);
            if (Reader.active && !Reader.text.isEmpty()) {
                p.setColor(line());
                p.setStrokeCap(Paint.Cap.ROUND);
                c.drawArc(o, -90, 360f * Reader.word[0] / Reader.text.length(), false, p);
            }
            if (!signed || !Reader.active) return;
            float x = m + r * .70f, y = x, k = w * .15f;
            p.setStyle(Paint.Style.FILL);
            p.setColor(paint[2]);
            c.drawCircle(x, y, k, p);
            p.setColor(on(paint[2]));
            if (Reader.paused) {
                sign.reset();
                sign.moveTo(x - k * .3f, y - k * .5f);
                sign.lineTo(x + k * .55f, y);
                sign.lineTo(x - k * .3f, y + k * .5f);
                sign.close();
                c.drawPath(sign, p);
            } else {
                c.drawRect(x - k * .42f, y - k * .45f, x - k * .12f, y + k * .45f, p);
                c.drawRect(x + k * .12f, y - k * .45f, x + k * .42f, y + k * .45f, p);
            }
        }
    }

    private static float shine(int c) { return (.3f * Color.red(c) + .59f * Color.green(c) + .11f * Color.blue(c)) / 255; }
    private static int on(int c) { return shine(c) > .5f ? 0xff241503 : 0xffffffff; }
    private int line() { return Math.abs(shine(paint[2]) - shine(paint[0])) < .22f ? paint[1] : paint[2]; }

    private Bitmap made;
    private Bitmap planet() { // with the clouds of the theme
        if (made != null) return made;
        BitmapFactory.Options o = new BitmapFactory.Options();
        o.inScaled = false;
        o.inMutable = true;
        Bitmap b = BitmapFactory.decodeResource(getResources(), R.drawable.planet, o);
        if (!natural.equals("none")) {
            int w = b.getWidth(), h = b.getHeight(), t = paint[4];
            int[] a = new int[w * h];
            b.getPixels(a, 0, w, 0, 0, w, h);
            for (int i = 0; i < a.length; i++) {
                int q = a[i];
                float g = shine(q);
                a[i] = q & 0xff000000 | tint(Color.red(t), g, Color.red(q)) << 16 | tint(Color.green(t), g, Color.green(q)) << 8 | tint(Color.blue(t), g, Color.blue(q));
            }
            b.setPixels(a, 0, w, 0, 0, w, h);
        }
        return made = b;
    }
    private static int tint(int to, float g, int was) { return Math.min(255, Math.round(.82f * (to * g * 1.2f + 102 * g * g * g) + .18f * was)); }

    private void colors() {
        int[] p = {0xff191026, 0xffbb9cf0, 0xff1f0099, 0xffebe4f6, 0xff9a47ff, 0xffffe14d};
        natural = "";
        try {
            JSONArray a = new JSONArray(prefs(this).getString("paint", "[]"));
            for (int i = 0; i < p.length && i < a.length(); i++) {
                if (i == 4 && a.getString(i).equals("none")) natural = "none";
                else p[i] = Color.parseColor(a.getString(i));
            }
        } catch (JSONException | IllegalArgumentException e) { /* the usual colors */ }
        paint = p;
        made = null;
    }

    private ImageView button(int icon, String name, int size, View.OnClickListener go) {
        ImageView v = new ImageView(this);
        v.setImageResource(icon);
        v.setColorFilter(paint[3]);
        v.setContentDescription(name);
        v.setPadding(dp(11), dp(11), dp(11), dp(11));
        v.setOnClickListener(go);
        v.setLayoutParams(new LinearLayout.LayoutParams(0, dp(size), 1));
        return v;
    }

    private TextView wide(String name, boolean strong, View.OnClickListener go) {
        TextView v = new TextView(this);
        v.setText(name);
        v.setTextColor(strong ? on(paint[2]) : paint[3]);
        v.setTextSize(16);
        v.setGravity(Gravity.CENTER);
        v.setBackground(strong ? shape(paint[2], 16, 0) : shape(paint[1] & 0xffffff | 0x26000000, 16, 0));
        v.setOnClickListener(go);
        LinearLayout.LayoutParams l = new LinearLayout.LayoutParams(-1, dp(48));
        l.topMargin = dp(6);
        v.setLayoutParams(l);
        return v;
    }

    /** Waits for a tap on the word to begin with. */
    @SuppressLint("ClickableViewAccessibility")
    private void choose() {
        if (Screen.me == null) {
            open(false);
            startActivity(new Intent(this, Main.class).putExtra("tap", true).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK));
            return;
        }
        if (veil != null) return;
        if (Reader.active && Reader.me != null) Reader.me.pause(true);
        open(false);
        root.setVisibility(View.GONE);
        FrameLayout v = new FrameLayout(this);
        v.setBackgroundColor(0x38000000);
        TextView t = new TextView(this);
        t.setText("Tap the word to start from");
        t.setTextColor(paint[3]);
        t.setTextSize(17);
        t.setPadding(dp(18), dp(12), dp(8), dp(12));
        TextView no = new TextView(this);
        no.setText("Cancel");
        no.setTextColor(line());
        no.setTextSize(17);
        no.setPadding(dp(12), dp(12), dp(18), dp(12));
        no.setOnClickListener(x -> unveil());
        LinearLayout l = new LinearLayout(this);
        l.setBackground(shape(paint[0] | 0xff000000, 22, paint[1] & 0xffffff | 0x60000000));
        l.addView(t);
        l.addView(no);
        FrameLayout.LayoutParams p = new FrameLayout.LayoutParams(-2, -2, Gravity.BOTTOM | Gravity.CENTER_HORIZONTAL);
        p.bottomMargin = dp(48);
        v.addView(l, p);
        v.setOnTouchListener((w, e) -> {
            if (e.getActionMasked() != MotionEvent.ACTION_UP) return true;
            int x = Math.round(e.getRawX()), y = Math.round(e.getRawY());
            unveil();
            said = "Finding the text…";
            main.postDelayed(() -> { if (Screen.me != null) Screen.me.readAt(x, y); }, 150);
            return true;
        });
        WindowManager.LayoutParams q = new WindowManager.LayoutParams(-1, -1, WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY, WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE | WindowManager.LayoutParams.FLAG_LAYOUT_IN_SCREEN, PixelFormat.TRANSLUCENT);
        q.setTitle("Venus, choosing a place");
        try { windows.addView(v, q); veil = v; } catch (RuntimeException e) { root.setVisibility(View.VISIBLE); }
    }

    private void unveil() {
        if (veil != null) windows.removeView(veil);
        veil = null;
        if (root != null) root.setVisibility(View.VISIBLE);
    }

    private GradientDrawable shape(int color, float round, int edge) {
        GradientDrawable d = new GradientDrawable();
        d.setColor(color);
        d.setCornerRadius(dp(round));
        if (edge != 0) d.setStroke(dp(1), edge);
        return d;
    }

    @SuppressLint({"ClickableViewAccessibility", "RtlHardcoded"})
    private void build() {
        windows = getSystemService(WindowManager.class);
        colors();
        root = new Frame(this);
        dot = new Planet(this, true);
        dot.setContentDescription("Venus: open the small player");
        dot.setOnClickListener(v -> open(true));
        dot.setOnTouchListener(new Drag());
        root.addView(dot, new FrameLayout.LayoutParams(dp(68), dp(68)));

        LinearLayout c = new LinearLayout(this), top = new LinearLayout(this), row = new LinearLayout(this);
        c.setOrientation(LinearLayout.VERTICAL);
        c.setPadding(dp(10), dp(8), dp(10), dp(8));
        c.setBackground(shape(paint[0] | 0xff000000, 24, paint[1] & 0xffffff | 0x60000000));
        c.setElevation(dp(8));
        c.setOnTouchListener(new Drag());
        top.setGravity(Gravity.CENTER_VERTICAL);
        inCard = new Planet(this, false);
        inCard.setContentDescription("Make it small again");
        inCard.setOnClickListener(v -> open(false));
        inCard.setOnTouchListener(new Drag());
        top.addView(inCard, new LinearLayout.LayoutParams(dp(56), dp(56)));
        words = new TextView(this);
        words.setTextColor(paint[3]);
        words.setTextSize(16);
        words.setMaxLines(5);
        words.setMinLines(2);
        words.setGravity(Gravity.CENTER_VERTICAL);
        words.setPadding(dp(10), 0, dp(4), 0);
        words.setContentDescription("Open Venus");
        words.setOnClickListener(v -> { open(false); startActivity(new Intent(this, Main.class).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)); });
        top.addView(words, new LinearLayout.LayoutParams(0, -2, 1));
        c.addView(top);

        back = button(R.drawable.back, "Back a sentence", 48, v -> { if (Reader.me != null) Reader.me.skip(-1); });
        play = button(R.drawable.play, "Play", 48, v -> toggle());
        next = button(R.drawable.next, "On a sentence", 48, v -> { if (Reader.me != null) Reader.me.skip(1); });
        speed = new TextView(this);
        speed.setTextColor(paint[3]);
        speed.setTextSize(16);
        speed.setGravity(Gravity.CENTER);
        speed.setOnClickListener(v -> faster());
        speed.setLayoutParams(new LinearLayout.LayoutParams(0, dp(48), 1.1f));
        save = button(R.drawable.mark, "Save in Venus", 48, v -> { if (Reader.me != null) Reader.me.keep(); });
        ImageView stop = button(R.drawable.close, "Stop, or hide the planet", 48, v -> close());
        for (View v : new View[]{back, play, next, speed, save, stop}) row.addView(v);
        c.addView(row, new LinearLayout.LayoutParams(-1, -2));

        tapped = wide("Read from where I tap", true, v -> choose());
        c.addView(tapped);
        copied = wide("Read what I copied", false, v -> askCopied());
        c.addView(copied);
        card = c;
        card.setVisibility(View.GONE);
        root.addView(card, new FrameLayout.LayoutParams(Math.min(dp(330), getResources().getDisplayMetrics().widthPixels - dp(16)), -2));

        at = new WindowManager.LayoutParams(-2, -2, WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY, WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE | WindowManager.LayoutParams.FLAG_WATCH_OUTSIDE_TOUCH, PixelFormat.TRANSLUCENT);
        at.gravity = Gravity.TOP | Gravity.LEFT;
        at.setTitle("Venus");
        android.util.DisplayMetrics d = getResources().getDisplayMetrics();
        at.x = prefs(this).getInt("floatX", d.widthPixels - dp(76));
        at.y = prefs(this).getInt("floatY", d.heightPixels / 3);
        inside(dp(68), dp(68));
        try { windows.addView(root, at); } catch (RuntimeException e) { root = null; stopSelf(); return; } // the permission was taken back
        changed(true);
    }

    /** Colors of another theme: made anew. */
    void restyle() {
        if (root == null) return;
        boolean was = open;
        windows.removeView(root);
        root = null;
        open = false;
        build();
        if (was && root != null) open(true);
    }

    private void inside(int w, int h) {
        android.util.DisplayMetrics d = getResources().getDisplayMetrics();
        at.x = Math.max(0, Math.min(at.x, d.widthPixels - w));
        at.y = Math.max(0, Math.min(at.y, d.heightPixels - h));
    }

    private void open(boolean on) {
        if (root == null || open == on) return;
        open = on;
        dot.setVisibility(on ? View.GONE : View.VISIBLE);
        card.setVisibility(on ? View.VISIBLE : View.GONE);
        if (on) {
            homeX = at.x;
            homeY = at.y;
            int w = card.getLayoutParams().width;
            card.measure(View.MeasureSpec.makeMeasureSpec(w, View.MeasureSpec.EXACTLY), 0);
            inside(w, card.getMeasuredHeight());
        } else {
            at.x = homeX;
            at.y = homeY;
            inside(dp(68), dp(68));
        }
        windows.updateViewLayout(root, at);
        changed(true);
    }

    /** Dragging, on the planet and on the small player; a tap goes through to the click. */
    private final class Drag implements View.OnTouchListener {
        private float x, y;
        private int fromX, fromY;
        private boolean moved;
        @SuppressLint("ClickableViewAccessibility")
        @Override public boolean onTouch(View v, MotionEvent e) {
            switch (e.getActionMasked()) {
                case MotionEvent.ACTION_DOWN:
                    x = e.getRawX();
                    y = e.getRawY();
                    fromX = at.x;
                    fromY = at.y;
                    moved = false;
                    return true;
                case MotionEvent.ACTION_MOVE:
                    if (!moved && Math.hypot(e.getRawX() - x, e.getRawY() - y) < ViewConfiguration.get(Float.this).getScaledTouchSlop()) return true;
                    moved = true;
                    at.x = fromX + Math.round(e.getRawX() - x);
                    at.y = fromY + Math.round(e.getRawY() - y);
                    inside(root.getWidth(), root.getHeight());
                    windows.updateViewLayout(root, at);
                    return true;
                case MotionEvent.ACTION_UP:
                    if (!moved) v.performClick();
                    else {
                        homeX = at.x;
                        homeY = at.y;
                        prefs(Float.this).edit().putInt("floatX", at.x).putInt("floatY", at.y).apply();
                    }
                    return true;
            }
            return false;
        }
    }

    private void toggle() {
        if (Reader.active && Reader.me != null) Reader.me.pause(!Reader.paused);
        else if (!Reader.text.isEmpty()) Reader.read(this, Reader.text, 0);
        else askCopied();
    }

    private void faster() {
        float[] l = {1, 1.2f, 1.5f, 1.75f, 2, 2.5f, .8f};
        int i = 0;
        float now = Reader.speed(this);
        while (i < l.length && Math.abs(l[i] - now) > .01f) i++;
        prefs(this).edit().putFloat("speed", l[(i + 1) % l.length]).apply();
        if (Reader.me != null) Reader.me.again();
        changed(false);
        if (Reader.page != null) Reader.page.changed(false);
    }

    private void close() {
        if (Reader.active && Reader.me != null) { Reader.me.end(""); open(false); return; }
        stopSelf();
    }

    /** Something to tell, in the small player itself: Android hides an app's short messages when its notifications are off. */
    static void note(String s) {
        if (me == null) return;
        me.reading = false;
        me.said = s;
        if (!s.isEmpty()) me.open(true);
        me.changed(false);
    }

    private void askCopied() {
        reading = true;
        said = "Looking at what you copied…";
        changed(false);
        try { startActivity(new Intent(this, Paste.class).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK | Intent.FLAG_ACTIVITY_NO_ANIMATION | Intent.FLAG_ACTIVITY_MULTIPLE_TASK)); }
        catch (RuntimeException e) { comeForward(); return; }
        main.postDelayed(this::comeForward, 1800); // some phones don't let it open
    }

    /** The other way: the planet itself takes the focus for a moment. */
    private void comeForward() {
        if (!reading || root == null) return;
        at.flags &= ~WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE;
        windows.updateViewLayout(root, at);
        main.postDelayed(this::readCopied, 900);
    }

    private void readCopied() {
        if (!reading || root == null) return;
        CharSequence t = null;
        try {
            ClipData c = getSystemService(android.content.ClipboardManager.class).getPrimaryClip();
            if (c != null && c.getItemCount() > 0) t = c.getItemAt(0).coerceToText(this);
        } catch (RuntimeException e) { /* too large, or not ours to see */ }
        at.flags |= WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE;
        windows.updateViewLayout(root, at);
        if (t == null || t.toString().trim().isEmpty()) note("Venus can’t see any copied text. Highlight some text and choose Copy, then try again. Or open Venus and press Paste.");
        else { note(""); Reader.read(this, t.toString(), 0); }
    }

    @Override public void shelf() { changed(false); }

    @Override public void changed(boolean whole) {
        if (root == null) return;
        dot.invalidate();
        inCard.invalidate();
        if (!Reader.active && !Reader.error.isEmpty() && !Reader.error.equals(told)) { // what went wrong has to be seen
            told = Reader.error;
            if (!open) { open(true); return; }
        }
        if (Reader.active) told = "";
        if (!open) return;
        boolean on = Reader.active;
        for (View v : new View[]{back, next, save}) { v.setEnabled(on); v.setAlpha(on ? 1 : .3f); }
        play.setImageResource(on && !Reader.paused ? R.drawable.pause : R.drawable.play);
        play.setContentDescription(on && !Reader.paused ? "Pause" : on ? "Go on" : "Play");
        play.setColorFilter(line());
        save.setImageResource(on && Reader.saved() ? R.drawable.marked : R.drawable.mark);
        float s = Reader.speed(this);
        speed.setText((s == Math.round(s) ? String.valueOf(Math.round(s)) : String.valueOf(Math.round(s * 100) / 100.0)) + "×");
        copied.setVisibility(on ? View.GONE : View.VISIBLE);
        tapped.setText(on ? "Read from another place" : "Read from where I tap");
        if (on) said = "";
        words.setText(on ? Reader.fetching ? "Getting this voice…" : line(Reader.text, Reader.piece, Reader.word) : !said.isEmpty() ? said : !Reader.error.isEmpty() ? Reader.error : "Tap a word to start there, or copy some text first.");
    }

    /** The part of the sentence with the word being said, about two lines of it. */
    private CharSequence line(String t, int[] piece, int[] word) {
        int end = Math.min(piece[1], t.length()), from = piece[0], most = 74;
        while (word[0] - from > most - 16) { // whole words, a part at a time
            int k = t.lastIndexOf(' ', from + most - 16);
            from = k <= from ? from + most - 16 : k + 1;
        }
        int to = Math.min(end, from + most);
        if (to < end) { int k = t.lastIndexOf(' ', to); if (k > Math.max(from, word[1] - 1)) to = k; }
        if (from >= to) return "";
        SpannableString s = new SpannableString(t.substring(from, to).replace('\n', ' '));
        int a = Math.max(0, word[0] - from), b = Math.min(s.length(), word[1] - from);
        if (b > a) {
            s.setSpan(new BackgroundColorSpan(paint[5]), a, b, 0);
            s.setSpan(new ForegroundColorSpan(on(paint[5])), a, b, 0);
        }
        return s;
    }

    @Override public void onConfigurationChanged(Configuration c) {
        super.onConfigurationChanged(c);
        if (veil != null) unveil();
        if (root != null) restyle();
    }

    @Override public void onDestroy() {
        if (veil != null) try { windows.removeView(veil); } catch (RuntimeException e) { /* gone already */ }
        veil = null;
        if (root != null) try { windows.removeView(root); } catch (RuntimeException e) { /* gone already */ }
        root = null;
        if (me == this) me = null;
        if (Reader.floating == this) Reader.floating = null;
        super.onDestroy();
    }
}
