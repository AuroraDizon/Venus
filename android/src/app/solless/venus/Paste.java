package app.solless.venus;

import android.app.Activity;
import android.content.*;
import android.os.*;

/** Comes to the front, unseen, for the moment it takes to look at what was copied: Android only shows that to the app in front. */
public class Paste extends Activity {
    private boolean done;
    private int tries;

    @Override public void onWindowFocusChanged(boolean has) {
        super.onWindowFocusChanged(has);
        if (has) look();
    }

    private void look() {
        if (done) return;
        CharSequence t = null;
        String wrong = "";
        try {
            ClipData c = getSystemService(ClipboardManager.class).getPrimaryClip();
            for (int i = 0; c != null && i < c.getItemCount() && (t == null || t.toString().trim().isEmpty()); i++) t = c.getItemAt(i).coerceToText(this);
        } catch (RuntimeException e) { wrong = "Android didn’t let Venus see what you copied. "; }
        boolean none = t == null || t.toString().trim().isEmpty();
        if (none && tries++ < 4) { // the focus sometimes comes a moment before the permission to look
            getWindow().getDecorView().postDelayed(this::look, 150);
            return;
        }
        done = true;
        if (none) Float.note(wrong + "Nothing is copied yet. Highlight some text, choose Copy, then press the button again.");
        else { Float.note(""); Reader.read(this, t.toString(), 0); }
        finish();
        overridePendingTransition(0, 0);
    }
}
