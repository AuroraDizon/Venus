package app.solless.venus;

import android.app.*;
import android.content.*;
import android.media.*;
import android.media.session.*;
import android.os.*;
import android.speech.tts.*;
import java.util.*;
import org.json.*;

/** Reads aloud, also while the screen is off, with buttons in the notification and on the lock screen. */
public class Reader extends Service implements TextToSpeech.OnInitListener {
    interface Page { void changed(boolean text); void shelf(); }

    static final String READ = "read", TOGGLE = "toggle", STOP = "stop", NEXT = "next", BACK = "back", KEEP = "keep";
    private int keptJob = -1; // the text that was saved from the notification
    static Page page, floating; // the window, and the floating planet
    static Reader me;
    // the text to begin with: too long, perhaps, to travel in an Intent
    private static String waiting;
    private static int waitingFrom;
    private static Runnable waitingMore;
    private Runnable more; // where more text comes from when this is finished
    // what the window shows; it stays when the reading is over
    static String text = "", error = "";
    static int job;
    static boolean active, paused, waking, fetching;
    static int[] piece = {0, 0}, word = {0, 0};

    private final Handler main = new Handler(Looper.getMainLooper());
    private TextToSpeech tts;
    private boolean ready;
    private List<int[]> pieces = new ArrayList<>();
    private int waited; // half seconds, for a voice that is being fetched
    private int at, said, turn; // the piece, how far into it, and which try this is
    private MediaSession session;
    private AudioManager audio;
    private AudioFocusRequest focus;
    // The voice sounds in Google's app, and Android sends the buttons of headphones to the app that made
    // a sound last. So Venus plays silence of its own beside it.
    private AudioTrack silence;
    private boolean lostForNow, noisy;
    private PowerManager.WakeLock awake; // so the next sentence comes with the screen off too

    static void read(Context c, String t, int from) { read(c, t, from, null); }

    static void read(Context c, String t, int from, Runnable more) {
        waitingMore = more;
        t = t.replace("\r\n", "\n").replace('\r', '\n').replace('\u00a0', ' ').replaceAll("\\s+$", "");
        if (t.length() > 2000000) t = t.substring(0, 2000000);
        waiting = t;
        waitingFrom = from;
        send(c, READ);
    }

    static void send(Context c, String what) {
        c.startForegroundService(new Intent(c, Reader.class).setAction(what));
    }

    @Override public IBinder onBind(Intent i) { return null; }

    @Override public void onCreate() {
        super.onCreate();
        me = this;
        audio = getSystemService(AudioManager.class);
        NotificationChannel ch = new NotificationChannel("reading", "Reading aloud", NotificationManager.IMPORTANCE_LOW);
        ch.setShowBadge(false);
        getSystemService(NotificationManager.class).createNotificationChannel(ch);
        session = new MediaSession(this, "Venus");
        session.setCallback(new MediaSession.Callback() {
            @Override public void onPlay() { pause(false); }
            @Override public void onPause() { pause(true); }
            @Override public void onStop() { end(""); }
            @Override public void onCustomAction(String a, android.os.Bundle b) { if (a.equals(KEEP)) keep(); }
            @Override public void onSkipToNext() { skip(1); }
            @Override public void onSkipToPrevious() { skip(-1); }
        });
        awake = getSystemService(PowerManager.class).newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "venus:reading");
        awake.setReferenceCounted(false);
        tts = open(this, this);
        registerReceiver(unplugged, new IntentFilter(AudioManager.ACTION_AUDIO_BECOMING_NOISY));
        noisy = true;
    }

    /** Google's voices if the phone has them, for they are the most and the best. */
    static TextToSpeech open(Context c, TextToSpeech.OnInitListener l) {
        String google = "com.google.android.tts";
        try {
            c.getPackageManager().getPackageInfo(google, 0);
            return new TextToSpeech(c, l, google);
        } catch (android.content.pm.PackageManager.NameNotFoundException e) {
            return new TextToSpeech(c, l);
        }
    }

    private final BroadcastReceiver unplugged = new BroadcastReceiver() { // headphones pulled out
        @Override public void onReceive(Context c, Intent i) { pause(true); }
    };

    @Override public void onInit(int status) {
        main.post(() -> {
            if (me != this) return;
            if (status != TextToSpeech.SUCCESS) { end("This phone has no voices yet. Install “Speech Services by Google” from the Play Store."); return; }
            ready = true;
            tts.setAudioAttributes(attributes());
            tts.setOnUtteranceProgressListener(new Progress());
            if (active && !paused) speak();
        });
    }

    private static AudioAttributes attributes() {
        return new AudioAttributes.Builder().setUsage(AudioAttributes.USAGE_MEDIA).setContentType(AudioAttributes.CONTENT_TYPE_SPEECH).build();
    }

    @Override public int onStartCommand(Intent i, int flags, int id) {
        String what = i == null || i.getAction() == null ? STOP : i.getAction();
        if (what.equals(READ) && waiting != null) {
            begin(waiting, waitingFrom);
            Float.show(this);
        }
        front(); // Android wants this after every start
        switch (what) {
            case TOGGLE: pause(!paused); break;
            case NEXT: skip(1); break;
            case BACK: skip(-1); break;
            case KEEP: keep(); break;
            case STOP: end(""); break;
        }
        if (!active) end(error);
        return START_NOT_STICKY;
    }

    private void begin(String t, int from) {
        waiting = null;
        more = waitingMore;
        waitingMore = null;
        pieces = Split.split(t);
        error = "";
        if (pieces.isEmpty()) { error = "There’s nothing to read yet."; active = false; tell(true); return; }
        text = t;
        job++;
        at = 0;
        while (at < pieces.size() - 1 && pieces.get(at)[1] <= from) at++;
        said = 0;
        active = true;
        paused = false;
        if (focus == null) focus = new AudioFocusRequest.Builder(AudioManager.AUDIOFOCUS_GAIN).setAudioAttributes(attributes()).setOnAudioFocusChangeListener(this::focused, main).build();
        audio.requestAudioFocus(focus);
        session.setActive(true);
        speak();
        tell(true);
    }

    private void hush(boolean on) {
        try {
            if (silence == null && on) {
                int hz = 8000;
                silence = new AudioTrack.Builder().setAudioAttributes(attributes()).setAudioFormat(new AudioFormat.Builder().setSampleRate(hz).setEncoding(AudioFormat.ENCODING_PCM_16BIT).setChannelMask(AudioFormat.CHANNEL_OUT_MONO).build())
                    .setTransferMode(AudioTrack.MODE_STATIC).setBufferSizeInBytes(hz * 2).build();
                silence.write(new short[hz], 0, hz);
                silence.setLoopPoints(0, hz, -1);
            }
            if (silence != null) { if (on) silence.play(); else silence.pause(); }
        } catch (RuntimeException e) { silence = null; /* only the headphones' buttons need it */ }
    }

    private void focused(int change) { // a call, or another app that plays something
        if (change == AudioManager.AUDIOFOCUS_GAIN) {
            if (lostForNow) pause(false);
            lostForNow = false;
        } else if (active && !paused) {
            pause(true);
            lostForNow = change != AudioManager.AUDIOFOCUS_LOSS;
        }
    }

    static float speed(Context c) { return c.getSharedPreferences("venus", MODE_PRIVATE).getFloat("speed", 1); }

    private void speak() {
        awake.acquire(10 * 60 * 1000);
        hush(true);
        int[] p = pieces.get(at);
        piece = p.clone();
        word = new int[]{p[0] + said, p[0] + said};
        waking = true;
        if (!ready) return; // onInit goes on
        List<Voice> l = Voices.all(tts);
        String want = getSharedPreferences("venus", MODE_PRIVATE).getString("voice", "");
        Voice v = null;
        for (Voice x : l) if (x.getName().equals(want)) v = x;
        if (v == null) v = Voices.first(l);
        turn++;
        fetching = false;
        if (v != null && Voices.missing(v) && !v.isNetworkConnectionRequired() && waited < 24) {
            // until a voice has arrived, Google's engine reads with another one: wait, but not for ever
            if (waited++ == 0) Voices.fetch(tts, v);
            fetching = true;
            int mine = turn;
            main.postDelayed(() -> { if (active && !paused && turn == mine) speak(); }, 500);
            tell(false);
            return;
        }
        waited = 0;
        if (v != null) tts.setVoice(v);
        else tts.setLanguage(Locale.UK);
        tts.setSpeechRate(speed(this));
        // two at a time, so there's no gap between them
        say(at, said, TextToSpeech.QUEUE_FLUSH);
        if (at + 1 < pieces.size()) say(at + 1, 0, TextToSpeech.QUEUE_ADD);
    }

    private void say(int i, int from, int how) {
        int[] p = pieces.get(i);
        String id = turn + "/" + i + "/" + from;
        if (tts.speak(Split.speakable(text.substring(p[0] + from, p[1])), how, null, id) != TextToSpeech.SUCCESS) main.post(() -> end("The voice couldn’t be started."));
    }

    private final class Progress extends UtteranceProgressListener {
        private void on(String id, java.util.function.BiConsumer<Integer, Integer> f) {
            String[] s = id.split("/");
            if (s.length < 3) return;
            main.post(() -> { if (active && !paused && Integer.parseInt(s[0]) == turn) f.accept(Integer.parseInt(s[1]), Integer.parseInt(s[2])); });
        }
        @Override public void onStart(String id) {
            on(id, (i, from) -> {
                at = i;
                said = from;
                waking = false;
                piece = pieces.get(i).clone();
                word = new int[]{piece[0] + from, piece[0] + from};
                awake.acquire(10 * 60 * 1000);
                front();
                tell(false);
            });
        }
        @Override public void onRangeStart(String id, int a, int b, int frame) {
            on(id, (i, from) -> {
                if (i != at) return;
                said = from + a;
                word = new int[]{Math.min(piece[0] + from + a, piece[1]), Math.min(piece[0] + from + b, piece[1])};
                tell(false);
            });
        }
        @Override public void onDone(String id) {
            on(id, (i, from) -> {
                if (i + 1 >= pieces.size()) finished();
                else if (i + 2 < pieces.size()) say(i + 2, 0, TextToSpeech.QUEUE_ADD);
            });
        }
        @Override public void onError(String id) { onError(id, TextToSpeech.ERROR); }
        @Override public void onError(String id, int code) {
            on(id, (i, from) -> end(code == TextToSpeech.ERROR_NETWORK || code == TextToSpeech.ERROR_NETWORK_TIMEOUT ? "This voice needs the internet. Choose another one." : code == TextToSpeech.ERROR_NOT_INSTALLED_YET ? "This voice is still being downloaded. Try again in a minute, or choose another one." : "The voice stopped (" + code + ")."));
        }
    }

    void pause(boolean on) {
        if (!active || paused == on) return;
        paused = on;
        lostForNow = false;
        if (on) {
            turn++;
            tts.stop();
            awake.release();
            hush(false);
        } else {
            audio.requestAudioFocus(focus);
            speak();
        }
        front();
        tell(false);
    }

    void skip(int by) {
        if (!active) return;
        if (by < 0 && said > 25) by++;
        if (at + by >= pieces.size()) { finished(); return; }
        at = Math.max(0, at + by);
        said = 0;
        paused = false;
        speak();
        front();
        tell(false);
    }

    void seek(int place) {
        if (!active) return;
        at = 0;
        while (at < pieces.size() - 1 && pieces.get(at)[1] <= place) at++;
        said = 0;
        paused = false;
        speak();
        front();
        tell(false);
    }

    /** saves the text in Venus, from the notification */
    void keep() {
        if (!active || text.isEmpty()) return;
        boolean ok = !Shelf.keep(this, "", text).isEmpty();
        if (ok) keptJob = job;
        android.widget.Toast.makeText(this, ok ? "Saved in Venus" : "It couldn’t be saved.", android.widget.Toast.LENGTH_SHORT).show();
        front();
        if (page != null) page.shelf();
        if (floating != null) floating.shelf();
    }

    /** another voice or speed */
    void again() { if (active && !paused) speak(); }

    private void finished() {
        if (more == null) { end(""); return; }
        Runnable m = more;
        more = null;
        turn++;
        tts.stop();
        waking = true;
        tell(false);
        m.run();
    }

    void end(String why) {
        more = null;
        active = paused = waking = false;
        error = why;
        turn++;
        if (tts != null) tts.stop();
        if (focus != null) audio.abandonAudioFocusRequest(focus);
        session.setActive(false);
        hush(false);
        awake.release();
        stopForeground(STOP_FOREGROUND_REMOVE);
        stopSelf();
        tell(false);
        if (!why.isEmpty() && page == null) android.widget.Toast.makeText(this, why, android.widget.Toast.LENGTH_LONG).show();
    }

    private static void tell(boolean text) {
        if (page != null) page.changed(text);
        if (floating != null) floating.changed(text);
    }

    static boolean saved() { return me != null && me.keptJob == job; }

    static JSONObject state(boolean whole) {
        JSONObject o = new JSONObject();
        try {
            o.put("active", active).put("paused", paused).put("waking", waking).put("fetching", fetching).put("job", job).put("piece", new JSONArray(Arrays.asList(piece[0], piece[1]))).put("word", new JSONArray(Arrays.asList(word[0], word[1]))).put("part", text.isEmpty() ? 0 : (double) word[0] / text.length()).put("err", error);
            if (whole) o.put("text", text);
        } catch (JSONException e) { throw new IllegalStateException(e); }
        return o;
    }

    private Notification.Action action(int icon, String name, String what) {
        PendingIntent p = PendingIntent.getForegroundService(this, what.hashCode(), new Intent(this, Reader.class).setAction(what), PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT);
        return new Notification.Action.Builder(android.graphics.drawable.Icon.createWithResource(this, icon), name, p).build();
    }

    private void front() {
        String line = active && piece[1] <= text.length() ? text.substring(piece[0], Math.min(piece[1], piece[0] + 160)).replace('\n', ' ') : "Venus";
        session.setMetadata(new MediaMetadata.Builder().putString(MediaMetadata.METADATA_KEY_TITLE, line).putString(MediaMetadata.METADATA_KEY_ARTIST, "Venus").build());
        boolean saved = keptJob == job;
        session.setPlaybackState(new PlaybackState.Builder().addCustomAction(KEEP, saved ? "Saved" : "Save in Venus", saved ? R.drawable.marked : R.drawable.mark).setActions(PlaybackState.ACTION_PLAY | PlaybackState.ACTION_PAUSE | PlaybackState.ACTION_PLAY_PAUSE | PlaybackState.ACTION_STOP | PlaybackState.ACTION_SKIP_TO_NEXT | PlaybackState.ACTION_SKIP_TO_PREVIOUS)
            .setState(!active ? PlaybackState.STATE_STOPPED : paused ? PlaybackState.STATE_PAUSED : PlaybackState.STATE_PLAYING, PlaybackState.PLAYBACK_POSITION_UNKNOWN, 1).build());
        Notification n = new Notification.Builder(this, "reading").setSmallIcon(R.drawable.small).setContentTitle(line).setContentText(paused ? "Paused" : "Reading aloud").setOngoing(!paused).setShowWhen(false).setColor(0xff9a47ff)
            .setContentIntent(PendingIntent.getActivity(this, 1, new Intent(this, Main.class), PendingIntent.FLAG_IMMUTABLE)).setVisibility(Notification.VISIBILITY_PRIVATE)
            .addAction(action(R.drawable.back, "Back", BACK)).addAction(paused ? action(R.drawable.play, "Go on", TOGGLE) : action(R.drawable.pause, "Pause", TOGGLE)).addAction(action(R.drawable.next, "Next", NEXT)).addAction(action(R.drawable.close, "Stop", STOP)).addAction(action(saved ? R.drawable.marked : R.drawable.mark, saved ? "Saved" : "Save", KEEP))
            .setStyle(new Notification.MediaStyle().setMediaSession(session.getSessionToken()).setShowActionsInCompactView(1, 2, 3)).build();
        if (Build.VERSION.SDK_INT >= 29) startForeground(1, n, android.content.pm.ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PLAYBACK);
        else startForeground(1, n);
    }

    @Override public void onDestroy() {
        if (me == this) me = null;
        active = paused = waking = false;
        turn++;
        if (noisy) unregisterReceiver(unplugged);
        awake.release();
        if (silence != null) silence.release();
        tts.shutdown();
        session.release();
        super.onDestroy();
    }
}
