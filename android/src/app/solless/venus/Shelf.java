package app.solless.venus;

import android.content.Context;
import java.io.*;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.util.*;
import org.json.*;

/** Texts kept in Venus: only the ones somebody pressed Save for. They stay on the phone, in Venus's own folder. */
final class Shelf {
    private static File dir(Context c) { File d = new File(c.getFilesDir(), "saved"); d.mkdirs(); return d; }
    private static File at(Context c, String id) { return id.matches("[0-9a-f]{16}") ? new File(dir(c), id + ".json") : null; }

    private static JSONObject read(File f) {
        try { return new JSONObject(new String(Files.readAllBytes(f.toPath()), StandardCharsets.UTF_8)); }
        catch (IOException | JSONException e) { return null; }
    }

    private static List<JSONObject> all(Context c) {
        List<JSONObject> l = new ArrayList<>();
        File[] f = dir(c).listFiles((d, n) -> n.endsWith(".json"));
        if (f != null) for (File x : f) { JSONObject o = read(x); if (o != null) l.add(o); }
        l.sort((a, b) -> Long.compare(b.optLong("when"), a.optLong("when")));
        return l;
    }

    static synchronized String list(Context c) {
        JSONArray a = new JSONArray();
        for (JSONObject o : all(c)) { o.remove("text"); a.put(o); }
        return a.toString();
    }

    static synchronized String text(Context c, String id) {
        File f = at(c, id);
        JSONObject o = f == null ? null : read(f);
        return o == null ? "" : o.optString("text");
    }

    static synchronized boolean has(Context c, String text) {
        for (JSONObject o : all(c)) if (o.optString("text").equals(text.trim())) return true;
        return false;
    }

    /** Its id, or "" when it couldn't be saved. With the id of one that's there, it takes its place. */
    static synchronized String keep(Context c, String id, String text) {
        text = text.trim();
        if (text.isEmpty()) return "";
        for (JSONObject o : all(c)) if (o.optString("text").equals(text)) return o.optString("id");
        File f = at(c, id);
        if (f == null || !f.exists()) f = at(c, id = String.format(Locale.ROOT, "%016x", new Random().nextLong()));
        File part = new File(f.getPath() + ".new");
        try {
            String s = new JSONObject().put("id", id).put("title", title(text)).put("when", System.currentTimeMillis()).put("words", text.split("\\s+").length).put("text", text).toString();
            try (FileOutputStream o = new FileOutputStream(part)) { o.write(s.getBytes(StandardCharsets.UTF_8)); o.getFD().sync(); }
            return part.renameTo(f) ? id : "";
        } catch (IOException | JSONException e) { part.delete(); return ""; }
    }

    static synchronized void drop(Context c, String id) { File f = at(c, id); if (f != null) f.delete(); }

    private static String title(String text) {
        String line = text.split("\n", 2)[0].trim();
        String[] w = line.split("\\s+");
        return w.length <= 8 ? line : String.join(" ", Arrays.copyOf(w, 8)).replaceAll("[,;:.]+$", "");
    }
}
