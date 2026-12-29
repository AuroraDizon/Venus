package app.solless.venus;

import android.app.Activity;
import android.content.Intent;
import android.os.Bundle;
import android.widget.Toast;

/** Takes highlighted or shared text, has it read, and is gone again: you stay in the app you were in. */
public class Take extends Activity {
    @Override protected void onCreate(Bundle saved) {
        super.onCreate(saved);
        Intent i = getIntent();
        CharSequence t = i.getCharSequenceExtra(Intent.ACTION_PROCESS_TEXT.equals(i.getAction()) ? Intent.EXTRA_PROCESS_TEXT : Intent.EXTRA_TEXT);
        if (saved == null) {
            if (t == null || t.toString().trim().isEmpty()) Toast.makeText(this, "There’s no text in that to read.", Toast.LENGTH_LONG).show();
            else Reader.read(this, t.toString(), 0);
        }
        finish();
    }
}
