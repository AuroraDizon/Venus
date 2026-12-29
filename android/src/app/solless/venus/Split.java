package app.solless.venus;

import java.util.ArrayList;
import java.util.Arrays;
import java.util.HashSet;
import java.util.List;
import java.util.Locale;
import java.util.Set;

/** Cuts a text into sentences. What is said has the same length as the text, so the places stay right. */
final class Split {
    static final int LONG = 600;
    private static final Set<String> SHORT = new HashSet<>(Arrays.asList("mr", "mrs", "ms", "dr", "prof", "st", "sr", "jr", "vs", "e.g", "i.e", "no", "vol", "fig", "pp", "gen", "col", "lt", "sgt", "capt", "rev", "approx", "cf"));

    /** from and to of each piece */
    static List<int[]> split(String s) {
        List<int[]> out = new ArrayList<>();
        int a = 0;
        for (int i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            if (c == '\n') {
                if (lineEnds(s, a, i)) { add(out, s, a, i); a = i + 1; }
            } else if (end(c)) {
                int j = i + 1;
                while (j < s.length() && (end(s.charAt(j)) || "\"'”’)]»".indexOf(s.charAt(j)) >= 0)) j++;
                boolean wide = c > 0x3000;
                if (!wide && j < s.length() && !Character.isWhitespace(s.charAt(j))) { i = j - 1; continue; }
                int q = j;
                while (q < s.length() && Character.isWhitespace(s.charAt(q))) q++;
                if (!wide && j > i + 1 && q < s.length() && Character.isLowerCase(s.charAt(q)) && !s.substring(j, q).contains("\n\n")) { i = j - 1; continue; } // “Stop!” she said
                if (c == '.' && j == i + 1) {
                    int k = i;
                    while (k > a && !Character.isWhitespace(s.charAt(k - 1)) && "(\"“".indexOf(s.charAt(k - 1)) < 0) k--;
                    int n = j;
                    while (n < s.length() && Character.isWhitespace(s.charAt(n))) n++;
                    String w = s.substring(k, i).toLowerCase(Locale.ROOT);
                    boolean initial = i - k == 1 && Character.isUpperCase(s.charAt(k)) && !w.equals("i");
                    if (n < s.length() && (SHORT.contains(w) || initial || Character.isLowerCase(s.charAt(n))) && !s.substring(j, n).contains("\n\n")) continue;
                }
                add(out, s, a, j);
                a = j;
                i = j - 1;
            }
        }
        add(out, s, a, s.length());
        return out;
    }

    private static boolean end(char c) { return ".!?…。！？".indexOf(c) >= 0; }

    /** Text out of a PDF has a break at the end of every line, in the middle of sentences. */
    private static boolean lineEnds(String s, int a, int i) {
        int j = i + 1;
        while (j < s.length() && (s.charAt(j) == ' ' || s.charAt(j) == '\t')) j++;
        if (j >= s.length() || s.charAt(j) == '\n') return true;
        String line = s.substring(Math.max(a, s.lastIndexOf('\n', i - 1) + 1), i).trim();
        if (line.isEmpty()) return true;
        char last = line.charAt(line.length() - 1), next = s.charAt(j);
        if (end(last) || last == ':' || "•◦▪–—*·".indexOf(next) >= 0 || next == '-' && s.startsWith("- ", j)) return true;
        return line.length() < 45 && !Character.isLowerCase(next);
    }

    private static void add(List<int[]> out, String s, int a, int b) {
        while (a < b && Character.isWhitespace(s.charAt(a))) a++;
        while (b > a && Character.isWhitespace(s.charAt(b - 1))) b--;
        while (a < b) {
            int e = b;
            if (b - a > LONG) {
                e = -1;
                for (int i = a + LONG; i > a + 80 && e < 0; i--) if (Character.isWhitespace(s.charAt(i)) && ",;:".indexOf(s.charAt(i - 1)) >= 0) e = i;
                for (int i = a + LONG; i > a + 80 && e < 0; i--) if (Character.isWhitespace(s.charAt(i))) e = i;
                if (e < 0) e = Character.isLowSurrogate(s.charAt(a + LONG)) ? a + LONG - 1 : a + LONG;
            }
            boolean words = false;
            for (int i = a; i < e && !words; i++) words = Character.isLetterOrDigit(s.charAt(i)) || Character.isSurrogate(s.charAt(i)) && Character.isLetter(s.codePointAt(i));
            if (words) out.add(new int[]{a, e});
            a = e;
            while (a < b && Character.isWhitespace(s.charAt(a))) a++;
        }
    }

    /** The same length, without what would be read out as "asterisk". */
    static String speakable(String s) {
        StringBuilder o = new StringBuilder(s);
        for (int i = 0; i < o.length(); i++) if ("*_#`|~•◦▪\n\t".indexOf(o.charAt(i)) >= 0) o.setCharAt(i, ' ');
        return o.toString();
    }
}
