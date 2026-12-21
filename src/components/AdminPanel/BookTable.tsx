import { useState } from "react";

export type Book = {
  id: number;
  title: string;
  author: string;
  hasCover: boolean;
  chapters: number;
  issues: number;
  description: string | null;
};

type Props = {
  books: Book[];
  describe: (book: Book) => void;
  onDelete: (book: Book) => Promise<void>;
};

const normalize = (text: string) =>
  text
    .toLowerCase()
    .normalize("NFD")
    .replace(/\p{M}/gu, "")
    .replaceAll("đ", "d");
const pageSize = 30;

export function BookTable({ books, describe, onDelete }: Props) {
  const [query, setQuery] = useState("");
  const [page, setPage] = useState(0);
  const [busyId, setBusyId] = useState<number | null>(null);
  const search = normalize(query.trim());
  const list = books.filter((b) =>
    normalize(b.title + " " + b.author).includes(search),
  );
  const pages = Math.max(1, Math.ceil(list.length / pageSize));
  const current = Math.min(page, pages - 1);
  const offset = current * pageSize;

  return (
    <>
      <div className="ht-toolbar">
        <input
          type="search"
          id="query"
          className="ht-search-input"
          aria-label="Tìm tên truyện hoặc tác giả"
          placeholder="Tìm tên truyện hoặc tác giả…"
          value={query}
          onChange={(event) => {
            setQuery(event.target.value);
            setPage(0);
          }}
        />
        <span className="ht-meta" id="count">
          {list.length} truyện
        </span>
      </div>
      <div className="ht-table-wrap">
        <table className="ht-table">
          <thead>
            <tr>
              <th>Truyện</th>
              <th>Tác giả</th>
              <th className="ht-right">Chương</th>
              <th className="ht-right">Thao tác</th>
            </tr>
          </thead>
          <tbody id="rows">
            {list.length === 0 && (
              <tr>
                <td colSpan={4} className="ht-empty">
                  Không tìm thấy truyện.
                </td>
              </tr>
            )}
            {list.slice(offset, offset + pageSize).map((book) => (
              <tr key={book.id}>
                <td>
                  <div className="name">
                    {book.hasCover ? (
                      <img
                        className="thumb"
                        alt=""
                        loading="lazy"
                        src={"/thanhtung/cover/" + book.id}
                      />
                    ) : (
                      <span className="thumb">{book.title[0]}</span>
                    )}
                    <a
                      href={"/truyen/" + book.id}
                      target="_blank"
                      rel="noreferrer"
                      className="ht-cell-strong"
                    >
                      {book.title}
                    </a>
                  </div>
                </td>
                <td className="ht-muted">{book.author}</td>
                <td className="ht-right ht-num">
                  {book.chapters.toLocaleString("vi-VN")}
                  {book.issues ? " · " + book.issues + " lỗi" : ""}
                </td>
                <td className="ht-right">
                  <div className="c2-row-btns" style={{ justifyContent: "flex-end" }}>
                    <button type="button" onClick={() => describe(book)}>
                      {book.description ? "Sửa mô tả" : "+ Mô tả"}
                    </button>
                    <button
                      type="button"
                      className="ht-btn-danger"
                      disabled={busyId === book.id}
                      onClick={async () => {
                        if (
                          !confirm(
                            `Xóa sạch truyện "${book.title}" cùng toàn bộ ${book.chapters} chương?`,
                          )
                        )
                          return;
                        setBusyId(book.id);
                        try {
                          await onDelete(book);
                        } finally {
                          setBusyId(null);
                        }
                      }}
                    >
                      {busyId === book.id ? "…" : "Xóa"}
                    </button>
                  </div>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <div className="c2-controls c2-pager">
        <span id="index" className="ht-meta" style={{ marginRight: "auto" }}>
          Trang {current + 1} / {pages}
        </span>
        <button
          id="prev"
          type="button"
          disabled={current === 0}
          onClick={() => setPage(current - 1)}
        >
          Trang trước
        </button>
        <button
          id="next"
          type="button"
          disabled={current + 1 >= pages}
          onClick={() => setPage(current + 1)}
        >
          Trang sau
        </button>
      </div>
    </>
  );
}
