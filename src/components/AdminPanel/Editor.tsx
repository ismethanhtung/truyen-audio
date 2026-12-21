import { useEffect, useState, useRef, type FormEvent } from "react";
import { decodeBook } from "../../lib/decode";
import { post, request, errorMessage } from "./client";
function encoded(file: File) {
  return new Promise<string>((resolve, reject) => {
    const reader = new FileReader();
    reader.onerror = () => reject(reader.error);
    reader.onload = () => resolve(String(reader.result).split(",")[1]);
    reader.readAsDataURL(file);
  });
}
export function Editor({ finish }: { finish: (message: string) => void }) {
  const [file, setFile] = useState<File>(),
    [image, setImage] = useState<File>(),
    [title, setTitle] = useState(""),
    [encoding, setEncoding] = useState("auto");
  const [sample, setSample] = useState(""),
    [info, setInfo] = useState(""),
    [picture, setPicture] = useState(""),
    [busy, lock] = useState(false),
    [message, report] = useState("");
  const latest = useRef<File | undefined>(undefined);
  function choose(value?: File) {
    latest.current = value;
    setFile(value);
    setEncoding("auto");
    setSample("");
    setInfo("");
    if (value)
      request<{ title: string }>("title", { filename: value.name })
        .then((v) => {
          if (latest.current === value) setTitle((t) => t || v.title);
        })
        .catch(() => {});
  }
  useEffect(() => {
    if (!file) return;
    let valid = true;
    if (file.size > 56 * 1024 ** 2) {
      setInfo("Tệp TXT tối đa 56 MB.");
      return;
    }
    file
      .arrayBuffer()
      .then((data) => {
        if (!valid) return;
        const decoded = decodeBook(new Uint8Array(data), encoding);
        setSample(decoded.text.slice(0, 800));
        setInfo(decoded.encoding);
      })
      .catch((e) => {
        if (valid) {
          setInfo(errorMessage(e));
          setSample("");
        }
      });
    return () => {
      valid = false;
    };
  }, [file, encoding]);
  useEffect(() => {
    if (!image) {
      setPicture("");
      return;
    }
    const url = URL.createObjectURL(image);
    setPicture(url);
    return () => URL.revokeObjectURL(url);
  }, [image]);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (busy) return;
    const save = (event.nativeEvent as SubmitEvent).submitter?.id === "save";
    const fields = Object.fromEntries(new FormData(event.currentTarget));
    lock(true);
    report("Đang xử lý…");
    try {
      if (file && !sample) throw Error(info || "Chờ đọc xong tệp.");
      if (image && image.size > 3 * 1024 ** 2) throw Error("Bìa tối đa 3 MB.");
      const payload = {
        ...fields,
        text: fields.draft,
        status: fields.bookStatus,
        filename: file?.name,
        encoding,
        source: file ? await encoded(file) : undefined,
        cover: save && image ? await encoded(image) : undefined,
      };
      const res = await post(save ? "save" : "preview", payload);
      if (save) {
        finish(await res.text());
        return;
      }
      const p = await res.json();
      report(
        (p.issues.length
          ? "Thiếu nội dung ở mục " + p.issues.join(", ") + "\n"
          : "") +
          p.count +
          " chương\n" +
          p.first.join("\n") +
          (p.count > 5 ? "\n…\n" + p.last : ""),
      );
    } catch (e) {
      report(errorMessage(e));
    } finally {
      lock(false);
    }
  }
  return (
    <div id="editor">
      <div className="bar">
        <h1>Thêm truyện</h1>
        <button id="back" onClick={() => finish("")}>
          ← Thư viện
        </button>
      </div>
      <form onSubmit={submit} inert={busy}>
        <aside>
          <h2>Bản thảo</h2>
          <label htmlFor="file">Tệp TXT</label>
          <input
            id="file"
            onChange={(e) => choose(e.target.files?.[0])}
            type="file"
            accept=".txt,text/plain"
          />
          <p>VietPhrase gợi ý tên truyện từ tên tệp. Tối đa 56 MB.</p>
          <div id="fileInfo" hidden={!file}>
            <label htmlFor="encoding">Bảng mã</label>
            <select
              id="encoding"
              value={encoding}
              onChange={(e) => setEncoding(e.target.value)}
            >
              <option value="auto">Tự nhận diện</option>
              <option value="utf-8">UTF-8</option>
              <option value="gb18030">GB18030 / GBK</option>
              <option value="big5">Big5</option>
              <option value="utf-16le">UTF-16 LE</option>
              <option value="utf-16be">UTF-16 BE</option>
            </select>
            <output id="encodingInfo" role="status">
              {info}
            </output>
            <textarea
              id="sample"
              value={sample}
              rows={5}
              readOnly
              aria-label="Đầu bản thảo"
            />
          </div>
          <label htmlFor="draft">Hoặc dán nội dung</label>
          <textarea
            id="draft"
            name="draft"
            disabled={!!file}
            rows={6}
            placeholder="Chương 1…"
          />
          <p>
            Tự tách chương theo “Chương 1”, “Chapter 1” hoặc “第1章”. Văn bản
            liền được lưu thành một chương.
          </p>
          <label htmlFor="cover">Ảnh bìa · tùy chọn</label>
          <input
            id="cover"
            onChange={(e) => setImage(e.target.files?.[0])}
            type="file"
            accept="image/jpeg,image/png"
          />
          <p>JPG hoặc PNG, tối đa 3 MB</p>
          <img
            id="picture"
            alt="Bìa truyện"
            src={picture || undefined}
            hidden={!picture}
          />
        </aside>
        <aside>
          <h2>Thông tin truyện</h2>
          <label htmlFor="title">Tên truyện</label>
          <input
            id="title"
            name="title"
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            required
            maxLength={200}
          />
          <small id="titleHint" />
          <label htmlFor="author">Tác giả</label>
          <input id="author" name="author" required maxLength={160} />
          <label htmlFor="genre">Thể loại</label>
          <input id="genre" name="genre" maxLength={100} />
          <label htmlFor="description">Giới thiệu</label>
          <textarea
            id="description"
            name="description"
            maxLength={5000}
            rows={3}
          />
          <label htmlFor="language">Ngôn ngữ gốc</label>
          <select id="language" name="language">
            <option value="">Chưa xác định</option>
            <option value="zh">Tiếng Trung</option>
            <option value="vi">Tiếng Việt</option>
          </select>
          <label htmlFor="bookStatus">Trạng thái</label>
          <select id="bookStatus" name="bookStatus">
            <option value="">Chưa xác định</option>
            <option>Đang ra</option>
            <option>Hoàn thành</option>
            <option>Tạm dừng</option>
          </select>
          <details>
            <summary>Nguyên tác và từ khóa</summary>
            <label htmlFor="originalTitle">Tên gốc</label>
            <input id="originalTitle" name="originalTitle" maxLength={300} />
            <label htmlFor="originalAuthor">Tác giả gốc</label>
            <input id="originalAuthor" name="originalAuthor" maxLength={200} />
            <label htmlFor="tags">Từ khóa</label>
            <input id="tags" name="tags" maxLength={500} />
          </details>
          <output id="status" role="status">
            {message}
          </output>
          <div className="actions">
            <button id="preview">Xem trước</button>
            <button type="submit" className="primary" id="save">
              Lưu truyện
            </button>
          </div>
        </aside>
      </form>
    </div>
  );
}
