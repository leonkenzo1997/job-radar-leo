package matcher

import (
	"testing"
	"time"

	"job-radar-leo/internal/models"
)

func TestIsITSoftwareJob_RejectsNonITAndNonSoftware(t *testing.T) {
	rejected := []models.Job{
		{Platform: "linkedin", Title: "Nestlé Vietnam Management Trainee", Company: "Nestlé"},
		{Platform: "linkedin", Title: "Influencer Marketing Manager", Company: "Nestlé"},
		{Platform: "topdev", Title: "NHÂN VIÊN KINH DOANH KÊNH SIÊU THỊ", Company: "DAELUX"},
		{Platform: "topdev", Title: "Korean Accounting and Finance Manager", Company: "CHEIL"},
		{Platform: "topdev", Title: "Mechanical Engineer", Company: "Dat Bike"},
		{Platform: "topdev", Title: "Site Engineer", Company: "Global Door"},
		{Platform: "topdev", Title: "Production Engineer Bộ Phận Khuôn Đúc (Tiếng Nhật)", Company: "Global Door"},
		{Platform: "topdev", Title: "Application Engineer (Analytical Instruments)", Company: "DKSH"},
		{Platform: "topdev", Title: "Manufacturing Quality Engineer", Company: "Dat Bike"},
		{Platform: "topdev", Title: "Service Engineer in Technology Solutions", Company: "DKSH"},
		{Platform: "topdev", Title: "Pre-sale Engineer – HCM", Company: "Mi Mi"},
		{Platform: "topdev", Title: "KỸ SƯ KINH DOANH (SALES ENGINEER)", Company: "An Tuong"},
		{Platform: "topdev", Title: "[HCM] Chief Marketing Officer", Company: "MindX"},
		{Platform: "topdev", Title: "Nhân Viên Hành Chính: Gán Nhãn Dữ Liệu Hình Anh AI - Không Yêu Cầu Kinh Nghiệm", Company: "Alchera"},
		{Platform: "topdev", Title: "Nhân Viên Livestream Operation", Company: "BeyondK"},
		{Platform: "topdev", Title: "HR Specialist (Talent Acquisition cum Operation)", Company: "Cathay Life"},
		{Platform: "topdev", Title: "Commercial Operation Manager", Company: "Huu Toan"},
		{Platform: "topdev", Title: "Sale Executive B2B", Company: "AnnaLink"},
		{Platform: "topdev", Title: "IT Senior Staff", Company: "Seah"},
		{Platform: "topdev", Title: "Senior Operations Manager (Engineering & Delivery)", Company: "Merlot"},
		{Platform: "vieclam24h", Title: "Nhân Viên Lập Trình Gia Công Máy Phay Mài CNC", Description: "Thành thạo phần mềm Mastercam và lập trình phay CNC"},
		{Platform: "vieclam24h", Title: "Kỹ Sư Lập Trình Plc - Đi Làm Ngay"},
		{Platform: "vieclam24h", Title: "Kỹ Sư MEP (Điện, Cấp Thoát Nước, HVAC)"},
		{Platform: "vieclam24h", Title: "Hardware Engineer"},
		{Platform: "vieclam24h", Title: "Kỹ Thuật Viên Sửa Chữa Iphone - Thu Nhập Đến 25 Triệu"},
		{Platform: "vieclam24h", Title: "Nhân Viên Sales B2C - Viettel"},
		{Platform: "vieclam24h", Title: "Nhân Viên Kinh Doanh Phần Mềm (B2B)"},
		{Platform: "vieclam24h", Title: "Sales Executive (Technology & Agency Solutions)"},
		{Platform: "vieclam24h", Title: "Chuyên Viên Digital Marketing & Quản Lý Sàn Tmđt"},
		{Platform: "vieclam24h", Title: "Nhân Viên IT SEO Website"},
		{Platform: "vieclam24h", Title: "Creative Designer (Ai & Motion)"},
		{Platform: "vieclam24h", Title: "Ui / Ux Designer"},
		{Platform: "vieclam24h", Title: "Nhân Viên Thiết Kế Website"},
		{Platform: "vieclam24h", Title: "Trợ Lý Giám Đốc Điều Hành – Quản Lý Dự Án"},
		{Platform: "vieclam24h", Title: "Chuyên Viên Phát Triển Đối Tác & Vận Hành"},
		{Platform: "vieclam24h", Title: "Nhân Viên Kiểm Duyệt Tài Khoản -Biết Tiếng Anh"},
		{Platform: "vieclam24h", Title: "Nhân Viên CSKH Tiếng Anh – Được Đào Tạo Khi Nhận Việc"},
		{Platform: "vieclam24h", Title: "Giáo Viên Tin Học - Khu Vực Hồ Chí Minh"},
		{Platform: "vieclam24h", Title: "Nhân Viên IT Helpdesk - Tiếng Anh Tốt"},
		{Platform: "vieclam24h", Title: "IT Systems Administrator – Quản Trị Hệ Thống CNTT"},
		{Platform: "vieclam24h", Title: "Chuyên Viên Quản Trị Hệ Thống"},
		{Platform: "vieclam24h", Title: "Trưởng Nhóm IT Làm Việc Tại Nhà Máy"},
		{Platform: "vieclam24h", Title: "Nhân Viên Triển Khai Phần Mềm Erp (Thứ 2 - Thứ 6)"},
		{Platform: "vieclam24h", Title: "Chuyên Viên Tư Vấn Phần Mềm (B2B, Saas)"},
		{Platform: "vieclam24h", Title: "Senior Business Analyst (Erp & Ai Solutions)"},
		{Platform: "vieclam24h", Title: "Project Manager (PM) – Khối Công Nghệ"},
		{Platform: "vieclam24h", Title: "Chuyên Viên Phân Tích Dữ Liệu", Company: "Mua Bán Nợ"},
		{Platform: "vieclam24h", Title: "Nhân Viên Kỹ Thuật Gis"},
		{Platform: "vieclam24h", Title: "[ Hồ Chí Minh - Hà Nội ] Nhân Viên Phân Tích Kỹ Thuật Mảng Hàng Hóa Phái Sinh - Đi Làm Ngay"},
		// NFD Vietnamese test (decomposed diacritics)
		{Platform: "vieclam24h", Title: "Full Stack Engineer (Kỹ Sư Vận Hành Hệ Thống - Mạng) - Đi Làm Ngay"},
		{Platform: "vieclam24h", Title: "Nhân Viên Bảo Trì Viễn Thông - Không Yêu Cầu Kinh Nghiệm"},
		{Platform: "vieclam24h", Title: "Kỹ Thuật Viên Lắp Đặt - Bảo Trì Tại Bà Rịa Vũng Tàu"},
		{Platform: "itviec", Title: "Senior Product Manager (m/f/d) AI Products"},
		{Platform: "itviec", Title: "AI Quantitative Researcher Intern"},
	}

	for _, job := range rejected {
		if IsITSoftwareJob(job) {
			t.Errorf("expected IsITSoftwareJob=false for %q (%s), got true", job.Title, job.Platform)
		}
	}
}

func TestIsITSoftwareJob_AcceptsGenuineITSoftware(t *testing.T) {
	accepted := []models.Job{
		{Platform: "linkedin", Title: "Senior Golang Developer (Backend, AWS, MySQL)"},
		{Platform: "linkedin", Title: "Senior Backend Engineer (Nodejs/Typescript - JTL Shop 6.0)"},
		{Platform: "linkedin", Title: "AI-Native Software Engineer (Back-end, Go)"},
		{Platform: "linkedin", Title: "Director, Engineering – Software Engineering and AI Inferencing Platforms"},
		{Platform: "linkedin", Title: "Cloud App Engineer"},
		{Platform: "linkedin", Title: "Founding Software Engineer"},
		{Platform: "itviec", Title: "Expert Backend Engineer (Golang, Microservices)"},
		{Platform: "itviec", Title: "Product Engineer", Skills: []string{"Golang"}},
		{Platform: "itviec", Title: "Bridge Software Engineer (N2 JLPT)"},
		{Platform: "topdev", Title: "AI Engineer"},
		{Platform: "topdev", Title: "DevOps Engineer (Middle/Senior)"},
		{Platform: "topdev", Title: "Android Developer (Kotlin / Jetpack Compose)"},
		{Platform: "topdev", Title: "Data Engineer at DATATYK CO., LTD"},
		{Platform: "topdev", Title: "Associate Quality Engineer (Automation)"},
		{Platform: "vieclam24h", Title: "Nhân Viên IT Lập Trình Web"},
		{Platform: "vieclam24h", Title: "Fullstack Software Engineer"},
		{Platform: "vieclam24h", Title: "Senior Full - Stack Developer"},
		{Platform: "vieclam24h", Title: "Lập Trình Viên Backend (PHP, Node.Js)"},
		{Platform: "vieclam24h", Title: "Salesforce Developer (Từ 3 Năm Kn)"},
		{Platform: "vieclam24h", Title: "Chuyên Viên Kỹ Thuật Trí Tuệ Nhân Tạo (Ai Engineer)"},
		{Platform: "vieclam24h", Title: "Robotics Software Engineer"},
		{Platform: "vieclam24h", Title: "Embedded Software Engineer"},
		{Platform: "vieclam24h", Title: "Senior IT Infrastructure, Security & Ai Engineer"},
		{Platform: "topcv", Title: "AI & Automation Engineer"},
		{Platform: "topcv", Title: "System Engineer - Upto 45M"},
		{Platform: "topcv", Title: "Trưởng Nhóm Java"},
	}

	for _, job := range accepted {
		if !IsITSoftwareJob(job) {
			t.Errorf("expected IsITSoftwareJob=true for %q (%s), got false", job.Title, job.Platform)
		}
	}
}

func TestEvaluateJob_VietnameseAIAndNodeMatching(t *testing.T) {
	prof := models.DefaultLeoProfile()

	// Vietnamese pronoun "ai" ("không ai", "ai cũng") must NOT match Tier2 skill "AI"
	jNonAI := models.Job{
		Title:       "Backend Developer",
		Location:    "Hồ Chí Minh",
		Description: "Môi trường cởi mở, không ai bị bỏ lại phía sau và ai cũng được lắng nghe.",
	}
	EvaluateJob(&jNonAI, prof)
	for _, ms := range jNonAI.MatchedSkills {
		if ms == "AI" {
			t.Fatalf("unexpected false-positive AI match on Vietnamese pronoun 'ai': %v", jNonAI.MatchedSkills)
		}
	}

	// Shorthand "Node/React" and "FULLSTACK NODE & C# .NET" must match Node.js
	jNode := models.Job{
		Title:    "Senior Full Stack Engineer (Node/React) - Remote",
		Location: "Ho Chi Minh City, Vietnam",
	}
	EvaluateJob(&jNode, prof)
	hasNode := false
	for _, ms := range jNode.MatchedSkills {
		if ms == "Node.js" {
			hasNode = true
		}
	}
	if !hasNode {
		t.Fatalf("expected Node.js to match title %q, got %v", jNode.Title, jNode.MatchedSkills)
	}
}

func TestIsHCMOrRemote(t *testing.T) {
	if IsHCMOrRemote(models.Job{Location: "A18 đường Tân Đô Hải Sơn, Xã Đức Hòa, Tỉnh Tây Ninh, Việt Nam, Hồ Chí Minh"}) {
		t.Error("expected Tay Ninh address not to pass IsHCMOrRemote")
	}
	if !IsHCMOrRemote(models.Job{Location: "Hồ Chí Minh"}) { // NFD
		t.Error("expected NFD Ho Chi Minh to pass IsHCMOrRemote")
	}
	if !IsHCMOrRemote(models.Job{Title: "Senior Backend - Fully Remote", Location: "Hanoi, Vietnam"}) {
		t.Error("expected Fully Remote job to pass IsHCMOrRemote")
	}
}

func TestIsInternOrFresher(t *testing.T) {
	mustReject := []models.Job{
		{Platform: "itviec", Title: "Software Engineer Intern (Infrastructure & Platform)"},
		{Platform: "itviec", Title: "AI Engineer Intern"},
		{Platform: "itviec", Title: "Fresher Software Developer (Japanese N3+)"},
		{Platform: "topdev", Title: "Fresher/Junior PHP Developer", Description: "Level: Nhân viên, Mới tốt nghiệp | Kinh nghiệm: 2 years"},
		{Platform: "topdev", Title: "Android Developer (Kotlin / Jetpack Compose)", Description: "Level: Mới tốt nghiệp | Kinh nghiệm: Not required\n\nMô tả công việc:"},
		{Platform: "vieclam24h", Title: "Thực Tập Sinh Lập Trình Nhúng - Ai", Skills: []string{"Lập trình & phát triển phần mềm", "Thực tập"}},
		{Platform: "vieclam24h", Title: "Thực Tập Sinh Kỹ Sư Phần Mềm PHP Laravel - Nhận Việc Ngay"},
		{Platform: "vieclam24h", Title: "Intern Ai - Erp - Software Developer"},
		{Platform: "topcv", Title: "Thực Tập Sinh .Net Developer ( ASP.NET , C#)"},
		{Platform: "vieclam24h", Title: "Thực Tập Sinh Backend Golang"}, // NFD Vietnamese
		{Platform: "linkedin", Title: "Backend Software Engineer Trainee"},
		{Platform: "linkedin", Title: "Software Developer (Fresh Graduate)"},
		{Platform: "vieclam24h", Title: "TTS Backend NodeJS"},
	}
	for _, j := range mustReject {
		if !IsInternOrFresher(j) {
			t.Errorf("expected IsInternOrFresher=true for %q (%s), got false", j.Title, j.Platform)
		}
	}

	mustKeep := []models.Job{
		{Platform: "itviec", Title: "Junior Web Developer (Ruby on Rails, ReactJS, VueJS)"},
		{Platform: "topdev", Title: "Junior/Senior Software Backend (.NET, dotnet, netcore)", Description: "Level: Nhân viên, Chuyên viên | Kinh nghiệm: 1 year, 2 years"},
		{Platform: "vieclam24h", Title: "Junior Fullstack Developer"},
		{Platform: "linkedin", Title: "Senior Golang Developer (Backend, AWS, MySQL)"},
		{Platform: "itviec", Title: "Fullstack Software Engineer–All Levels (Cloud & CI/CD)"},
		{Platform: "linkedin", Title: "Internal Tools Software Engineer"},
		{Platform: "linkedin", Title: "International Backend Software Engineer"},
		{Platform: "vieclam24h", Title: "Chuyên Viên Kỹ Thuật Trí Tuệ Nhân Tạo (Ai Engineer)", Description: "Yêu cầu ứng viên:\n- Có ít nhất 1 năm kinh nghiệm làm việc với AI/ML (có thể qua công việc chính thức, dự án cá nhân, hoặc thực tập dài hạn)."},
	}
	for _, j := range mustKeep {
		if IsInternOrFresher(j) {
			t.Errorf("expected IsInternOrFresher=false for %q (%s), got true", j.Title, j.Platform)
		}
	}
}

func TestIsExpiredJob(t *testing.T) {
	now := time.Date(2026, 12, 2, 14, 0, 0, 0, time.UTC)

	expired := []models.Job{
		{Title: "Past deadline", ExpiresAt: "2026-12-01", FetchedAt: now},
		{Title: "LinkedIn 2 years", PostedAt: "2 years ago", FetchedAt: now},
		{Title: "LinkedIn 5 months", PostedAt: "5 months ago", FetchedAt: now},
		{Title: "LinkedIn 1 month", PostedAt: "1 month ago", FetchedAt: now},
		{Title: "ITviec 34 days", PostedAt: "Posted 34 days ago", FetchedAt: now},
		{Title: "Stale 3-week job fetched 12 days ago", PostedAt: "3 weeks ago", FetchedAt: now.AddDate(0, 0, -12)},
		{Title: "Explicit expired marker", PostedAt: "Đã hết hạn", FetchedAt: now},
		{Title: "Old absolute date without expiresAt", PostedAt: "20/10/2026", FetchedAt: now},
		{Title: "Stale TopCV snapshot > 30d", PostedAt: "Vừa nhập (01/11 10:00)", FetchedAt: now.AddDate(0, 0, -32)},
	}
	for _, j := range expired {
		if !IsExpiredJob(j, now) {
			t.Errorf("expected IsExpiredJob=true for %q (expires=%q, posted=%q)", j.Title, j.ExpiresAt, j.PostedAt)
		}
	}

	active := []models.Job{
		{Title: "Deadline today", ExpiresAt: "2026-12-02", FetchedAt: now},
		{Title: "Future deadline overrides old postedAt", ExpiresAt: "2026-12-20", PostedAt: "01/11/2026", FetchedAt: now},
		{Title: "LinkedIn 2 weeks ago", PostedAt: "2 weeks ago", FetchedAt: now},
		{Title: "ITviec 14 days ago", PostedAt: "Posted 14 days ago", FetchedAt: now},
		{Title: "ViecLam24h recent", PostedAt: "20/11/2026", FetchedAt: now},
		{Title: "TopCV fetched 15 days ago", PostedAt: "Vừa nhập (17/11 18:20)", FetchedAt: now.AddDate(0, 0, -15)},
	}
	for _, j := range active {
		if IsExpiredJob(j, now) {
			t.Errorf("expected IsExpiredJob=false for %q (expires=%q, posted=%q)", j.Title, j.ExpiresAt, j.PostedAt)
		}
	}
}
