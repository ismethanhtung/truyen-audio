import { Icon } from "./Icon";
import { post, type Job } from "./client";
export function StudioNav({
  view,
  tab,
  job,
}: {
  view: (id: string) => void;
  tab: string;
  job?: Job;
}) {
  return (
    <>
      <header>
        <div>
          <strong>
            <span className="logo" data-icon="book" />
            Thong Thả <small>Studio</small>
          </strong>
          <button
            id="logout"
            onClick={() => post("logout").then(() => location.reload())}
          >
            Đăng xuất
          </button>
        </div>
      </header>
      <nav>
        <small>QUẢN LÝ NỘI DUNG</small>
        <button
          data-view="importer"
          className={tab === "importer" ? "active" : ""}
          onClick={() => view("importer")}
        >
          <Icon name="download" />
          Nhập truyện
        </button>
        <button
          data-view="catalog2"
          className={tab === "catalog2" ? "active" : ""}
          onClick={() => view("catalog2")}
        >
          <Icon name="copy" />
          Nhập truyện 2
        </button>
        <button
          data-view="library"
          className={tab === "library" ? "active" : ""}
          onClick={() => view("library")}
        >
          <Icon name="book" />
          Thư viện <b id="total">{job?.total ?? "–"}</b>
        </button>
        <button
          data-view="editor"
          className={tab === "editor" ? "active" : ""}
          onClick={() => view("editor")}
        >
          <Icon name="plus" />
          Thêm thủ công
        </button>
        <footer>
          <Icon name="disk" />
          <span>
            Ổ lưu trữ
            <br />
            <b id="disk">
              {job
                ? "Còn " + (job.free / 1024 ** 3).toFixed(1) + " GiB"
                : "Đang cập nhật"}
            </b>
          </span>
        </footer>
      </nav>
    </>
  );
}
