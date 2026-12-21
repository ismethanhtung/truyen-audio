function score(text: string) {
  const common = text.match(
    /[的了一是在不有我他这這个個为為人来來说說你她上也就到第章天地中下大小之书書道年时時]/gu,
  );
  const broken = text.match(/[\uFFFD\uE000-\uF8FF]/gu);
  return (common?.length || 0) - 5 * (broken?.length || 0);
}

function detect(bytes: Uint8Array) {
  if (bytes[0] === 255 && bytes[1] === 254) return "utf-16le";
  if (bytes[0] === 254 && bytes[1] === 255) return "utf-16be";
  if (bytes[0] === 239 && bytes[1] === 187 && bytes[2] === 191) return "utf-8";
  const sample = bytes.subarray(0, 65536);
  const options = { stream: sample.length < bytes.length };
  try {
    new TextDecoder("utf-8", { fatal: true }).decode(sample, options);
    return "utf-8";
  } catch {
    const gb = new TextDecoder("gb18030").decode(sample, options);
    const big = new TextDecoder("big5").decode(sample, options);
    return score(big) > score(gb) ? "big5" : "gb18030";
  }
}

export function decodeBook(bytes: Uint8Array, choice = "auto") {
  const encoding = choice === "auto" ? detect(bytes) : choice;
  const text = new TextDecoder(encoding).decode(bytes);
  if (!text.trim() || text.includes("\0"))
    throw Error("Tệp trống hoặc sai bảng mã. Hãy kiểm tra tệp TXT.");
  const errors = text.match(/\uFFFD/g)?.length || 0;
  if (errors)
    throw Error(
      "Có " + errors + " ký tự không đọc được. Hãy chọn bảng mã khác.",
    );
  return { encoding, text };
}
