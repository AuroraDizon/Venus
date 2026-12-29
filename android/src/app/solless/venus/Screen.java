package app.solless.venus;

import android.accessibilityservice.*;
import android.graphics.*;
import android.os.*;
import android.view.accessibility.*;
import java.util.*;

/**
 * Finds the text under a tap and what comes after it. It's only asked when somebody presses "Read from where I tap",
 * and again when that text is finished, to scroll on. What happens on the screen otherwise is not looked at.
 */
public class Screen extends AccessibilityService {
    static Screen me;
    private static final int MOST = 6000; // places looked at, so that an endless page doesn't take for ever
    private final Handler main = new Handler(Looper.getMainLooper());
    private final Set<String> read = new HashSet<>();
    private AccessibilityNodeInfo scroller;
    private String app = "";
    private int count, turn;

    /** Text of its own on the screen. */
    private static final class Leaf {
        final AccessibilityNodeInfo node;
        final String text;
        final Rect at = new Rect();
        Leaf(AccessibilityNodeInfo n, String t) { node = n; text = t; n.getBoundsInScreen(at); }
    }

    @Override protected void onServiceConnected() {
        me = this;
        AccessibilityServiceInfo i = getServiceInfo();
        i.eventTypes = 0; // nothing has to be told by itself
        setServiceInfo(i);
        if (Float.me != null) Float.me.changed(false);
    }
    @Override public void onAccessibilityEvent(AccessibilityEvent e) { }
    @Override public void onInterrupt() { }
    @Override public boolean onUnbind(android.content.Intent i) { me = null; return super.onUnbind(i); }
    @Override public void onDestroy() { if (me == this) me = null; super.onDestroy(); }

    void readAt(int x, int y) {
        int mine = ++turn;
        new Thread(() -> {
            String wrong = null;
            try { wrong = from(x, y, mine); }
            catch (RuntimeException e) { wrong = "Venus couldn’t read that place. Try another word."; }
            String w = wrong;
            if (w != null) main.post(() -> Float.note(w));
        }, "screen").start();
    }

    private AccessibilityNodeInfo windowAt(int x, int y) {
        for (AccessibilityWindowInfo w : getWindows()) { // the one in front first
            Rect r = new Rect();
            w.getBoundsInScreen(r);
            if (!r.contains(x, y) || w.getType() == AccessibilityWindowInfo.TYPE_ACCESSIBILITY_OVERLAY) continue;
            AccessibilityNodeInfo n = w.getRoot();
            if (n == null || getPackageName().contentEquals(n.getPackageName() == null ? "" : n.getPackageName()) && w.getType() != AccessibilityWindowInfo.TYPE_APPLICATION) continue;
            return n;
        }
        return getRootInActiveWindow();
    }

    /** All text below a node, in reading order. */
    private boolean gather(AccessibilityNodeInfo n, List<Leaf> out) {
        if (n == null || ++count > MOST || n.isPassword()) return false;
        boolean any = false;
        for (int i = 0; i < n.getChildCount(); i++) any |= gather(n.getChild(i), out);
        CharSequence t = n.getText();
        if (any || t == null) return any;
        String s = t.toString();
        if (s.trim().isEmpty()) return false;
        out.add(new Leaf(n, s));
        return true;
    }

    private static boolean button(Leaf l) {
        String c = String.valueOf(l.node.getClassName());
        return c.endsWith("Button") || c.endsWith("EditText") || c.endsWith("CheckBox") || c.endsWith("Switch") || c.endsWith("Spinner") || c.endsWith("TabWidget");
    }

    private String from(int x, int y, int mine) {
        AccessibilityNodeInfo root = windowAt(x, y);
        List<Leaf> all = new ArrayList<>();
        for (int t = 0; t < 4 && all.size() < 2; t++) { // browsers begin to describe their pages when they are first asked
            if (t > 0) { SystemClock.sleep(350); root = windowAt(x, y); }
            all.clear();
            count = 0;
            gather(root, all);
        }
        int start = -1;
        long least = Long.MAX_VALUE;
        for (int i = 0; i < all.size(); i++) {
            Rect r = all.get(i).at;
            long size = (long) r.width() * r.height();
            if (r.contains(x, y) && size > 0 && size < least) { least = size; start = i; }
        }
        for (int i = 0; start < 0 && i < all.size(); i++) if (all.get(i).at.top >= y && !button(all.get(i))) start = i; // between two lines: the next one
        if (start < 0) return "Venus finds no text there. Some apps show their text as a picture, and that can’t be read.";
        Leaf first = all.get(start);
        int at = letter(first, x, y);
        app = String.valueOf(root.getPackageName());
        read.clear();
        scroller = null;
        for (AccessibilityNodeInfo n = first.node; n != null && scroller == null; n = n.getParent()) if (n.isScrollable()) scroller = n;
        String text = join(all.subList(start, all.size()));
        if (mine != turn) return null;
        begin(text, at);
        return null;
    }

    private void begin(String text, int at) {
        main.post(() -> { Float.note(""); Reader.read(this, text, at, this::more); });
    }

    private String join(List<Leaf> l) {
        StringBuilder o = new StringBuilder();
        Leaf was = null;
        for (Leaf n : l) {
            if (was != null && button(n)) continue;
            read.add(n.text.trim());
            if (was != null) { // a link in the middle of a line goes on with it
                boolean same = n.at.top < was.at.bottom - was.at.height() / 4 && n.at.bottom > was.at.top && !n.at.isEmpty() && !was.at.isEmpty() && !was.text.endsWith("\n");
                o.append(same ? " " : "\n");
            }
            o.append(n.text);
            was = n;
        }
        return o.toString();
    }

    /** Which letter of a text is under the finger. */
    private static int letter(Leaf l, int x, int y) {
        int n = Math.min(l.text.length(), 20000);
        try {
            Bundle b = new Bundle();
            b.putInt(AccessibilityNodeInfo.EXTRA_DATA_TEXT_CHARACTER_LOCATION_ARG_START_INDEX, 0);
            b.putInt(AccessibilityNodeInfo.EXTRA_DATA_TEXT_CHARACTER_LOCATION_ARG_LENGTH, n);
            if (l.node.refreshWithExtraData(AccessibilityNodeInfo.EXTRA_DATA_TEXT_CHARACTER_LOCATION_KEY, b)) {
                Parcelable[] r = l.node.getExtras().getParcelableArray(AccessibilityNodeInfo.EXTRA_DATA_TEXT_CHARACTER_LOCATION_KEY);
                int best = -1;
                double least = Double.MAX_VALUE;
                for (int i = 0; r != null && i < r.length; i++) {
                    if (!(r[i] instanceof RectF)) continue;
                    RectF q = (RectF) r[i];
                    if (q.isEmpty()) continue;
                    double dy = y < q.top ? q.top - y : y > q.bottom ? y - q.bottom : 0, dx = x < q.left ? q.left - x : x > q.right ? x - q.right : 0, d = dy * 20 + dx;
                    if (d < least) { least = d; best = i; }
                }
                if (best >= 0) return best;
            }
        } catch (RuntimeException e) { /* then a guess */ }
        if (l.at.isEmpty()) return 0;
        double lines = Math.max(1, Math.round(Math.sqrt((double) n * l.at.height() / l.at.width() * .5))), line = Math.floor((y - l.at.top) * lines / l.at.height());
        return (int) Math.max(0, Math.min(n - 1, (line + (double) (x - l.at.left) / l.at.width()) * n / lines));
    }

    /** Whether the app that is read from is still to be seen. The floating planet is a window too, so all are looked at. */
    private boolean inFront() {
        for (AccessibilityWindowInfo w : getWindows()) {
            if (w.getType() != AccessibilityWindowInfo.TYPE_APPLICATION) continue;
            AccessibilityNodeInfo n = w.getRoot();
            if (n != null && app.contentEquals(String.valueOf(n.getPackageName()))) return true;
        }
        return false;
    }

    /** The text is finished: scroll on, and read what is new. */
    private void more() {
        int mine = turn;
        new Thread(() -> {
            String next = "";
            try {
                AccessibilityNodeInfo s = scroller;
                if (s != null && inFront() && s.refresh() && s.performAction(AccessibilityNodeInfo.ACTION_SCROLL_FORWARD)) {
                    for (int t = 0; t < 5 && next.isEmpty(); t++) {
                        SystemClock.sleep(450);
                        List<Leaf> all = new ArrayList<>(), fresh = new ArrayList<>();
                        count = 0;
                        s.refresh();
                        gather(s, all);
                        for (Leaf l : all) if (!read.contains(l.text.trim()) && !button(l)) fresh.add(l);
                        next = join(fresh);
                    }
                }
            } catch (RuntimeException e) { next = ""; }
            String n = next;
            main.post(() -> {
                if (mine != turn || Reader.me == null || !Reader.active) return;
                if (n.trim().isEmpty()) Reader.me.end("");
                else Reader.read(this, n, 0, this::more);
            });
        }, "screen").start();
    }
}
