package main

import "testing"

func TestCheckContentSafety_AdultPrecision(t *testing.T) {
	mustBlock := []string{
		"AV拍摄指南",
		"AV Quay Chụp Chỉ Nam",
		"简介: 怎么也火不了的十八线AV女演员乔桥与公司六位常驻男演员之间的拍摄情事",
		"Xuyên Thấu Thịt Văn Bị Thao Lật Ra Làm Sao Bây Giờ",
		"Nhục Dục Nuông Chiều",
		"Một Giọt Đều Không Cho Lỗ Hổng! (Cao H Dạy Dỗ)",
		"Nữ Phối Nghịch Tập (H)",
		"Nhanh Mặc Chi Kiều Hoa Khó Khăn Dưỡng (H)",
		"Ngày Ngày Thâu Hoan (Ngắn Cao H Tập Hợp)",
		"Huyệt Dâm Cắm Vào Đặc Biệt Tụ Tập",
		"Tình Sắc Hấp Dẫn (NP)",
		"Mỹ Nhân Thực Sắc (Cao H)",
		"Trong Hí Ngoài Hí (1 V1) H",
		"校园高H合集",
		"PO18 肉文精选",
		"那个男人有点野 BL（1v1）h",
		"Nam Nhân Kia Có Chút Dã BL (1 V1) H",
		"那个男人有点野 BL（1v1）h\nNam Nhân Kia Có Chút Dã BL (1 V1) H\n分手买醉时遇到了个极品男人",
		"错位关系（校园1v1）h",
		"Sai Chỗ Quan Hệ (Sân Trường 1 V1) H",
		"Say Cốt (Cổ Ngôn 1 V1 Cao H)",
		"Nhuyễn Hương (1 V1) H",
		"Dụ Bắt (Cao H)",
		"Sắc Tình Trò Chơi Sinh Tồn (NPH)",
		"Xâm Nhập (Cao H Loạn Luân)",
		"Anh Đào [Thầy Trò H]",
		"(Nhanh Mặc) Ăn Thịt Hành Trình",
		"Thịt Văn Thực Tiễn Giáo Trình (1 V1)",
		"分手买醉时遇到了个极品男人。更没想到，每次碰上，都要被男人操一晚上……耽美1v1 he",
	}
	for _, sample := range mustBlock {
		blocked, reason := checkContentSafety(sample)
		if !blocked || reason != "adult_content" {
			t.Errorf("expected adult_content block for %q, got blocked=%v reason=%q", sample, blocked, reason)
		}
	}

	mustAllow := []string{
		"Kiếm Tới\n剑来\nPhong Hỏa Hí Chư Hầu",
		"Đấu Phá Thương Khung\n斗破苍穹",
		"Quỷ Bí Chi Chủ\n诡秘之主",
		"Cả Ngày Thời Gian\n长日光阴",
		"Kinh Doanh Nghịch Lý [Ngành Giải Trí]",
		"Siêu Phẩm Thầy Tướng\n超品相师",
		"Tiên Phủ Trường Sinh\n仙府长生",
		"Ngọt Sủng 1v1: Tổng Tài Cưng Chiều Vợ Yêu\n甜宠1v1：总裁宠爱娇妻",
		"Xuyên Không Về Làm Nông (1v1 HE)",
		"Trùng Sinh Chi Thần Y Đích Nữ (1v1)",
		"Avatar: Con Đường Của Nước",
		"Save the World in 30 Days",
		"Triệu Thị Đích Nữ [NP]", // Single soft tag [NP] alone without erotic context must NOT false-positive
		"Sư Phụ Dạy Dỗ Đồ Đệ Tu Tiên", // Single soft word "dạy dỗ" alone must NOT false-positive
	}
	for _, sample := range mustAllow {
		blocked, reason := checkContentSafety(sample)
		if blocked {
			t.Errorf("FALSE POSITIVE: expected clean novel %q to be allowed, got blocked reason=%q", sample, reason)
		}
	}
}
