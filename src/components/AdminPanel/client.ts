export type Log = {
  source_id: string;
  story?: number;
  url: string;
  title: string;
  chapters: number;
  outcome: string;
  note: string;
};
export type Job = {
  state: string;
  stage: string;
  total: number;
  free: number;
  busy: boolean;
  imported: number;
  skipped: number;
  failed: number;
  review: number;
  chapters: number;
  bytes: number;
  limit: number;
  title: string;
  label: string;
  sections: Record<string, string>;
  items: Log[];
};
export const labels: Record<string, string> = {
  running: "Đang chạy",
  paused: "Đã dừng",
  finished: "Đã xong",
  idle: "Sẵn sàng",
  ready: "Chưa chạy",
  saved: "Đã lưu",
  failed: "Thất bại",
  review: "Cần kiểm tra",
  skipped: "Bỏ qua",
};
export async function post(path: string, data: unknown = {}) {
  const response = await fetch("/thanhtung/" + path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  });
  if (!response.ok) {
    if (response.status === 401 && path !== "login") location.reload();
    throw Error((await response.text()) || "Máy chủ không phản hồi.");
  }
  return response;
}
export async function request<T>(path: string, data: unknown = {}): Promise<T> {
  return (await post(path, data)).json();
}
export const errorMessage = (e: unknown) =>
  e instanceof Error ? e.message : "Không kết nối được máy chủ.";
