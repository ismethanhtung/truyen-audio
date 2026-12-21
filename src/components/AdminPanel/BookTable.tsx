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
type Props = { books: Book[]; describe: (book: Book) => void };
const normalize = (text: string) =>
  text
    .toLowerCase()
    .normalize("NFD")
    .replace(/\p{M}/gu, "")
    .replaceAll("đ", "d");
const pageSize = 30;

export function BookTable({ books, describe }: Props) {
  const [query, setQuery] = useState("");
  const [page, setPage] = useState(0);
  const search = normalize(query.trim());
  const list = books.filter((b) =>
    normalize(b.title + " " + b.author).includes(search),
  );
  const pages = Math.max(1, Math.ceil(list.length / pageSize));
  const current = Math.min(page, pages - 1);
  const offset = current * pageSize;
  return (
    <>
      <div className="tools">
        <input
          type="search"
          id="query"
          aria-label="Tìm tên truyện hoặc tác giả"
          placeholder="Tìm tên truyện hoặc tác giả…"
          value={query}
          onChange={(event) => {
            setQuery(event.target.value);
            setPage(0);
          }}
        />
        <small id="count">{list.length} truyện</small>
      </div>
      <div className="row head">
        <span>Truyện</span>
        <span>Tác giả</span>
        <span>Chương</span>
        <span>Mô tả</span>
      </div>
      <div id="rows">
        {list.length === 0 && "Không tìm thấy truyện."}
        {list.slice(offset, offset + pageSize).map((book) => (
          <div className="row" key={book.id}>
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
              <b>{book.title}</b>
            </div>
            <span>{book.author}</span>
            <span>
              {book.chapters.toLocaleString("vi-VN")}
              {book.issues ? " · " + book.issues + " mục lỗi" : ""}
            </span>
            <button onClick={() => describe(book)}>
              {book.description ? "Chỉnh sửa" : "+ Thêm"}
            </button>
          </div>
        ))}
      </div>
      <div className="tools">
        <button
          id="prev"
          disabled={current === 0}
          onClick={() => setPage(current - 1)}
        >
          Trang trước
        </button>
        <span id="index">
          Trang {current + 1} / {pages}
        </span>
        <button
          id="next"
          disabled={current + 1 >= pages}
          onClick={() => setPage(current + 1)}
        >
          Trang sau
        </button>
      </div>
    </>
  );
}
