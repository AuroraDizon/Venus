package app.solless.venus;

import android.graphics.*;
import android.graphics.pdf.PdfDocument;
import android.text.*;
import java.io.*;
import java.nio.charset.StandardCharsets;
import java.util.zip.*;

/** The text as a Word document, a PDF or plain text. */
final class Files {
    static String mime(String kind) { return kind.equals("pdf") ? "application/pdf" : kind.equals("docx") ? "application/vnd.openxmlformats-officedocument.wordprocessingml.document" : "text/plain"; }

    /** how the text begins, for the name of the file */
    static String name(String text) {
        String[] w = text.trim().split("\n", 2)[0].trim().split("\\s+");
        StringBuilder o = new StringBuilder();
        for (int i = 0; i < Math.min(8, w.length); i++) o.append(i == 0 ? "" : " ").append(w[i]);
        String s = o.toString().replaceAll("[<>:\"/\\\\|?*\\x00-\\x1f]+", " ").replaceAll("^[ .]+|[ .,;:]+$", "");
        if (s.length() > 80) s = s.substring(0, 80).trim();
        return s.isEmpty() ? "Venus" : s;
    }

    static void write(OutputStream out, String text, String kind) throws IOException {
        text = text.trim();
        if (kind.equals("pdf")) pdf(out, text);
        else if (kind.equals("docx")) word(out, text);
        else out.write((text + "\n").getBytes(StandardCharsets.UTF_8));
    }

    private static void pdf(OutputStream out, String text) throws IOException {
        final int w = 612, h = 792, side = 76, top = 72;
        TextPaint p = new TextPaint(Paint.ANTI_ALIAS_FLAG);
        p.setTypeface(Typeface.SERIF);
        p.setTextSize(11.5f);
        p.setColor(0xff14181e);
        StaticLayout l = StaticLayout.Builder.obtain(text, 0, text.length(), p, w - 2 * side).setLineSpacing(0, 1.35f).build();
        PdfDocument d = new PdfDocument();
        try {
            for (int line = 0, n = 1; line < l.getLineCount(); n++) {
                int first = l.getLineTop(line), last = line;
                while (last < l.getLineCount() && (last == line || l.getLineBottom(last) - first <= h - 2 * top)) last++;
                PdfDocument.Page page = d.startPage(new PdfDocument.PageInfo.Builder(w, h, n).create());
                Canvas c = page.getCanvas();
                c.translate(side, top - first);
                c.clipRect(0, first, w - 2 * side, l.getLineBottom(last - 1));
                l.draw(c);
                d.finishPage(page);
                line = last;
            }
            d.writeTo(out);
        } finally { d.close(); }
    }

    private static String esc(String s) {
        StringBuilder o = new StringBuilder();
        for (int i = 0; i < s.length(); ) {
            int c = s.codePointAt(i);
            i += Character.charCount(c);
            if (c == '&') o.append("&amp;");
            else if (c == '<') o.append("&lt;");
            else if (c == '>') o.append("&gt;");
            else if (c == '\t' || c >= 32 && c < 0xd800 || c > 0xdfff && c < 0xfffe || c > 0xffff) o.appendCodePoint(c);
        }
        return o.toString();
    }

    private static void word(OutputStream out, String text) throws IOException {
        StringBuilder b = new StringBuilder();
        for (String par : text.split("\n[ \t]*\n\\s*")) {
            b.append("<w:p>");
            String[] l = par.split("\n");
            for (int i = 0; i < l.length; i++) b.append(i > 0 ? "<w:r><w:br/></w:r>" : "").append("<w:r><w:t xml:space=\"preserve\">").append(esc(l[i])).append("</w:t></w:r>");
            b.append("</w:p>");
        }
        String head = "<?xml version=\"1.0\" encoding=\"UTF-8\" standalone=\"yes\"?>\n", ns = " xmlns:w=\"http://schemas.openxmlformats.org/wordprocessingml/2006/main\"", off = "http://schemas.openxmlformats.org/", app = "application/vnd.openxmlformats-";
        ZipOutputStream z = new ZipOutputStream(out);
        String[] f = {
            "[Content_Types].xml", "<Types xmlns=\"" + off + "package/2006/content-types\"><Default Extension=\"rels\" ContentType=\"" + app + "package.relationships+xml\"/><Default Extension=\"xml\" ContentType=\"application/xml\"/><Override PartName=\"/word/document.xml\" ContentType=\"" + app + "officedocument.wordprocessingml.document.main+xml\"/><Override PartName=\"/word/styles.xml\" ContentType=\"" + app + "officedocument.wordprocessingml.styles+xml\"/></Types>",
            "_rels/.rels", "<Relationships xmlns=\"" + off + "package/2006/relationships\"><Relationship Id=\"rId1\" Type=\"" + off + "officeDocument/2006/relationships/officeDocument\" Target=\"word/document.xml\"/></Relationships>",
            "word/_rels/document.xml.rels", "<Relationships xmlns=\"" + off + "package/2006/relationships\"><Relationship Id=\"rId1\" Type=\"" + off + "officeDocument/2006/relationships/styles\" Target=\"styles.xml\"/></Relationships>",
            "word/styles.xml", "<w:styles" + ns + "><w:docDefaults><w:rPrDefault><w:rPr><w:rFonts w:ascii=\"Georgia\" w:hAnsi=\"Georgia\" w:cs=\"Georgia\" w:eastAsia=\"Georgia\"/><w:sz w:val=\"23\"/></w:rPr></w:rPrDefault><w:pPrDefault><w:pPr><w:spacing w:after=\"180\" w:line=\"324\" w:lineRule=\"auto\"/></w:pPr></w:pPrDefault></w:docDefaults><w:style w:type=\"paragraph\" w:default=\"1\" w:styleId=\"Normal\"><w:name w:val=\"Normal\"/></w:style></w:styles>",
            "word/document.xml", "<w:document" + ns + "><w:body>" + b + "<w:sectPr><w:pgSz w:w=\"12240\" w:h=\"15840\"/><w:pgMar w:top=\"1440\" w:right=\"1440\" w:bottom=\"1440\" w:left=\"1440\" w:header=\"720\" w:footer=\"720\" w:gutter=\"0\"/></w:sectPr></w:body></w:document>"};
        for (int i = 0; i < f.length; i += 2) {
            z.putNextEntry(new ZipEntry(f[i]));
            z.write((head + f[i + 1]).getBytes(StandardCharsets.UTF_8));
            z.closeEntry();
        }
        z.finish();
    }
}
