// 100% browser-local TXT & pasted-text chapter parser (File API -> RAM only, zero server upload).

export type LocalChapter = {
  id: number;
  title: string;
  body: string;
};

const CHAPTER_HEADING_RE =
  /^\s*(第\s*[0-9零〇一二两兩三四五六七八九十百千万萬]+\s*[章回节節卷].*|Chương\s+\d+.*|Chapter\s+\d+.*)$/im;

function decodeTextBuffer(buf: ArrayBuffer): string {
  const bytes = new Uint8Array(buf);
  // Check UTF-8 validity first
  try {
    const utf8 = new TextDecoder("utf-8", { fatal: true }).decode(bytes);
    return utf8.replace(/^\ufeff/, "");
  } catch {
    // Fallback to GB18030 (most Chinese TXT files)
    try {
      return new TextDecoder("gb18030").decode(bytes).replace(/^\ufeff/, "");
    } catch {
      return new TextDecoder("utf-8").decode(bytes).replace(/^\ufeff/, "");
    }
  }
}

export function splitLocalChapters(rawText: string, fallbackTitle = "Tài liệu cục bộ"): LocalChapter[] {
  const text = rawText.replace(/\r\n/g, "\n").replace(/\r/g, "\n").trim();
  if (!text) return [];

  const lines = text.split("\n");
  const chapters: LocalChapter[] = [];
  let curTitle = "";
  let curLines: string[] = [];

  for (const line of lines) {
    if (line.length <= 90 && CHAPTER_HEADING_RE.test(line)) {
      if (curLines.length > 0 || curTitle) {
        const body = curLines.join("\n").trim();
        if (body) {
          chapters.push({
            id: chapters.length + 1,
            title: curTitle || `Phần ${chapters.length + 1}`,
            body,
          });
        }
      }
      curTitle = line.trim();
      curLines = [];
    } else {
      curLines.push(line);
    }
  }

  const tail = curLines.join("\n").trim();
  if (tail) {
    chapters.push({
      id: chapters.length + 1,
      title: curTitle || fallbackTitle,
      body: tail,
    });
  }

  return chapters;
}

export async function readLocalTextFile(file: File): Promise<LocalChapter[]> {
  const buf = await file.arrayBuffer();
  const decoded = decodeTextBuffer(buf);
  const name = file.name.replace(/\.[^.]+$/, "") || "Tài liệu cục bộ";
  return splitLocalChapters(decoded, name);
}
