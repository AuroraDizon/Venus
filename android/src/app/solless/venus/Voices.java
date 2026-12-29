package app.solless.venus;

import android.speech.tts.TextToSpeech;
import android.speech.tts.Voice;
import java.util.*;
import org.json.*;

/** The voices this phone has, sorted and with names people can tell apart. */
final class Voices {
    // Google doesn't say in its app which of its voices are men; these are the ones known to be
    private static final Set<String> MEN = new HashSet<>(Arrays.asList("en-gb-x-rjs", "en-gb-x-gbb", "en-gb-x-gbd", "en-us-x-iol", "en-us-x-iom", "en-us-x-tpd", "en-au-x-aub", "en-au-x-aud", "en-in-x-end", "en-in-x-ene"));
    private static final Set<String> WOMEN = new HashSet<>(Arrays.asList("en-gb-x-gba", "en-gb-x-gbc", "en-gb-x-gbg", "en-gb-x-fis", "en-us-x-sfg", "en-us-x-iob", "en-us-x-iog", "en-us-x-tpc", "en-us-x-tpf", "en-au-x-aua", "en-au-x-auc", "en-au-x-afh", "en-in-x-ena", "en-in-x-enc", "en-in-x-ahp"));
    private static final Map<String, String> NAMES = new HashMap<>();
    static {
        String[] n = {"en-gb-x-rjs", "George", "en-gb-x-gbb", "Arthur", "en-gb-x-gbd", "Edmund", "en-gb-x-gba", "Alice", "en-gb-x-gbc", "Clara", "en-gb-x-gbg", "Grace", "en-gb-x-fis", "Fiona"};
        for (int i = 0; i < n.length; i += 2) NAMES.put(n[i], n[i + 1]);
    }

    static String root(String name) { return name.toLowerCase(Locale.ROOT).replaceAll("-(local|network|language)$", ""); }

    /** 1 a man, 2 a woman, 0 not known */
    static int kind(String name) {
        String r = root(name);
        return MEN.contains(r) || r.contains("#male") ? 1 : WOMEN.contains(r) || r.contains("#female") ? 2 : 0;
    }

    static List<Voice> all(TextToSpeech tts) {
        List<Voice> l = new ArrayList<>();
        try {
            Set<Voice> s = tts.getVoices();
            if (s != null) for (Voice v : s) if (v != null && v.getLocale() != null && !v.getName().toLowerCase(Locale.ROOT).endsWith("-language")) l.add(v);
        } catch (RuntimeException e) { /* some phones' voices can't be listed */ }
        l.sort(Comparator.comparing((Voice v) -> rank(v)).thenComparing(v -> v.getLocale().getDisplayName(Locale.UK)).thenComparing(v -> root(v.getName()).equals("en-gb-x-rjs") ? "" : root(v.getName())).thenComparing(v -> v.isNetworkConnectionRequired()));
        return l;
    }

    private static int rank(Voice v) {
        Locale o = v.getLocale();
        if (!"en".equals(two(o))) return 9;
        int c = "GB".equals(country(o)) ? 0 : "US".equals(country(o)) ? 2 : 4, k = kind(v.getName());
        return c * 2 + (k == 1 ? 0 : k == 2 ? 1 : 2);
    }

    private static String two(Locale l) { return l.getLanguage().equals("eng") ? "en" : l.getLanguage(); }
    private static String country(Locale l) { return l.getCountry().equals("GBR") ? "GB" : l.getCountry().equals("USA") ? "US" : l.getCountry(); }
    static boolean missing(Voice v) { return v.getFeatures() != null && v.getFeatures().contains(TextToSpeech.Engine.KEY_FEATURE_NOT_INSTALLED); }

    /** Google's engine only fetches a voice once something is to be said with it. This says nothing. */
    static void fetch(TextToSpeech tts, Voice v) {
        if (v == null || !missing(v) || v.isNetworkConnectionRequired()) return;
        android.os.Bundle b = new android.os.Bundle();
        b.putFloat(TextToSpeech.Engine.KEY_PARAM_VOLUME, 0);
        tts.setVoice(v);
        tts.speak(".", TextToSpeech.QUEUE_FLUSH, b, "fetch");
    }

    /** A British man, on the phone itself if possible; else anybody British; else English. */
    static Voice first(List<Voice> l) {
        Voice best = null;
        int top = -1;
        for (Voice v : l) {
            if (!"en".equals(two(v.getLocale()))) continue;
            boolean gb = "GB".equals(country(v.getLocale()));
            int p = (gb ? 100 : 0) + (kind(v.getName()) == 1 ? 40 : 0) + (missing(v) ? 0 : 20) + (v.isNetworkConnectionRequired() ? 0 : 10) + (root(v.getName()).equals("en-gb-x-rjs") ? 5 : 0);
            if (p > top) { top = p; best = v; }
        }
        return best;
    }

    static JSONArray list(List<Voice> l) throws JSONException {
        JSONArray out = new JSONArray();
        Map<String, String> names = new HashMap<>();
        Map<String, Integer> count = new HashMap<>();
        for (Voice v : l) {
            int k = kind(v.getName());
            String place = v.getLocale().getDisplayName(Locale.UK), r = root(v.getName()), name = names.get(r);
            String group = !"en".equals(two(v.getLocale())) ? place : ("GB".equals(country(v.getLocale())) ? "British" : "US".equals(country(v.getLocale())) ? "American" : "AU".equals(country(v.getLocale())) ? "Australian" : "IN".equals(country(v.getLocale())) ? "Indian" : place) + (k == 1 ? " men" : k == 2 ? " women" : " voices");
            if (name == null) {
                int n = count.merge(group, 1, Integer::sum);
                name = NAMES.containsKey(r) ? NAMES.get(r) : "Voice " + n;
                names.put(r, name);
            }
            out.put(new JSONObject().put("id", v.getName()).put("name", name).put("group", group).put("about", v.isNetworkConnectionRequired() ? "uses the internet" : missing(v) ? "is fetched when you choose it" : ""));
        }
        return out;
    }
}
