# READ-VP-007 — Căn chỉnh bản đọc VietPhrase
Owner: Codex · Domain: Reader · Priority: normal · Status: Verified locally
AC: Đầu đoạn, đầu câu và lời thoại viết hoa; tên nhân vật đúng giữa câu; giữ đoạn gốc.
Plan: Đối chiếu chương 12, chuẩn hóa trong converter, kiểm tra bằng fixture và chương thật.
Test plan: câu thoại, trích từ giữa câu, tên riêng, chuỗi rỗng, chương 12; npm test và guard:version.
Rollback: hoàn nguyên thay đổi converter và từ điển tên của task.

Evidence: regression VietPhrase PASS, guard:version PASS. API localhost trả “Chương 12 — Hẻm nhỏ”. Bộ test chung: 6 pass, 1 fail (API and recovery).
