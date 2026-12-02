package matcher

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"job-radar-leo/internal/models"
)

const MaxJobAgeDays = 30

var (
	reEmail       = regexp.MustCompile(`(?i)[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}`)
	rePhone       = regexp.MustCompile(`(?:\+84|0)[35789][0-9.\-\s]{7,11}[0-9]`)
	reZaloLink    = regexp.MustCompile(`(?i)https?://zalo\.me/[a-zA-Z0-9_./\-]+`)
	reSalaryLine  = regexp.MustCompile(`(?i)(?:up[ \t]*to|tới|đến|từ)?[ \t]*(?:\$[ \t]*\d[\d.,]*(?:[ \t]*(?:[-–~]|[ \t]+to[ \t]+)[ \t]*\$?[ \t]*\d[\d.,]*)?|\d[\d.,]*(?:[ \t]*(?:[-–~]|[ \t]+to[ \t]+)[ \t]*\d[\d.,]*)?[ \t]*(?:USD|\$|triệu|tr(?:$|[\s,.;)])|VNĐ|VND|M(?:$|[\s,.;)])))`)
	reGoWord      = regexp.MustCompile(`(?i)(?:^|[^\p{L}\p{N}_])(golang|go)(?:$|[^\p{L}\p{N}_])`)
	reSpacedDash  = regexp.MustCompile(`\s*[-–—]\s*`)
	reSpacedSlash = regexp.MustCompile(`\s*/\s*`)
	reRelAge      = regexp.MustCompile(`(\d+)\+?\s*(years?|nam|months?|thang|weeks?|tuan|days?|ngay)\s*(?:ago|truoc)`)
	reDateDMY     = regexp.MustCompile(`\b(\d{1,2})[/-](\d{1,2})[/-](20\d{2})\b`)
	reDateYMD     = regexp.MustCompile(`\b(20\d{2})-(\d{1,2})-(\d{1,2})\b`)
	reDeadlineDay = regexp.MustCompile(`(?:han nop|deadline|het han)[^\n\d]{0,24}(\d{1,2}[/-]\d{1,2}[/-]20\d{2}|20\d{2}-\d{1,2}-\d{1,2})`)
	reRemainDays  = regexp.MustCompile(`con\s+(\d{1,3})\s+ngay`)
)

// foldVietnamese lowercases text and removes Vietnamese/Unicode diacritics (handles both NFC and NFD).
func foldVietnamese(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range strings.ToLower(s) {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		switch r {
		case 'à', 'á', 'ả', 'ã', 'ạ', 'ă', 'ằ', 'ắ', 'ẳ', 'ẵ', 'ặ', 'â', 'ầ', 'ấ', 'ẩ', 'ẫ', 'ậ':
			b.WriteByte('a')
		case 'è', 'é', 'ẻ', 'ẽ', 'ẹ', 'ê', 'ề', 'ế', 'ể', 'ễ', 'ệ':
			b.WriteByte('e')
		case 'ì', 'í', 'ỉ', 'ĩ', 'ị':
			b.WriteByte('i')
		case 'ò', 'ó', 'ỏ', 'õ', 'ọ', 'ô', 'ồ', 'ố', 'ổ', 'ỗ', 'ộ', 'ơ', 'ờ', 'ớ', 'ở', 'ỡ', 'ợ':
			b.WriteByte('o')
		case 'ù', 'ú', 'ủ', 'ũ', 'ụ', 'ư', 'ừ', 'ứ', 'ử', 'ữ', 'ự':
			b.WriteByte('u')
		case 'ỳ', 'ý', 'ỷ', 'ỹ', 'ỵ':
			b.WriteByte('y')
		case 'đ':
			b.WriteByte('d')
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

// containsUnicodeWord checks whether word appears in text bounded by non-letter/non-digit Unicode runes.
func containsUnicodeWord(text, word string) bool {
	if word == "" || len(word) > len(text) {
		return false
	}
	offset := 0
	for {
		idx := strings.Index(text[offset:], word)
		if idx == -1 {
			return false
		}
		start := offset + idx
		end := start + len(word)

		leftOK := true
		if start > 0 {
			r, _ := utf8.DecodeLastRuneInString(text[:start])
			leftOK = !isWordRune(r)
		}
		rightOK := true
		if end < len(text) {
			r, _ := utf8.DecodeRuneInString(text[end:])
			rightOK = !isWordRune(r)
		}
		if leftOK && rightOK {
			return true
		}
		offset = start + 1
	}
}

// canonicalSkill maps aliases to one canonical display label to avoid double counting.
var canonicalAliases = map[string]string{
	"go":                     "Golang",
	"golang":                 "Golang",
	"node.js":                "Node.js",
	"nodejs":                 "Node.js",
	"express.js":             "Express.js",
	"express":                "Express.js",
	"postgres":               "PostgreSQL",
	"postgresql":             "PostgreSQL",
	"k8s":                    "Kubernetes",
	"kubernetes":             "Kubernetes",
	"reactjs":                "ReactJS",
	"react":                  "ReactJS",
	"react.js":               "ReactJS",
	"flutter web":            "Flutter",
	"flutter":                "Flutter",
	"apache kafka":           "Kafka",
	"kafka":                  "Kafka",
	"rest api":               "RESTful API",
	"restful":                "RESTful API",
	"model context protocol": "MCP",
	"mcp":                    "MCP",
	"ai-native":              "AI-Native",
	"gitlab ci":              "CI/CD",
	"github actions":         "CI/CD",
	"ci/cd":                  "CI/CD",
	"azure event hubs":       "Event Hubs",
	"event hubs":             "Event Hubs",
}

// externalSkillChecks detects common stack skills outside Leo's primary core to highlight gaps.
var externalSkillChecks = []string{
	"Java", "Spring Boot", "Python", "Django", "FastAPI", "C#", ".NET", ".NET Core",
	"PHP", "Laravel", "Ruby", "Ruby on Rails", "Rust", "C++", "Scala", "Kotlin",
	"Swift", "iOS", "Android Native", "Angular", "VueJS", "Vue.js", "GraphQL",
	"Terraform", "Ansible", "GCP", "Snowflake", "Spark", "SAP", "Salesforce",
}

func canonicalName(skill string) string {
	low := strings.ToLower(strings.TrimSpace(skill))
	if c, ok := canonicalAliases[low]; ok {
		return c
	}
	return skill
}

func containsSkill(rawText, textLower string, skill string, skillTagsLower []string) bool {
	sLower := strings.ToLower(strings.TrimSpace(skill))
	if sLower == "" {
		return false
	}
	for _, tag := range skillTagsLower {
		if tag == sLower || canonicalName(tag) == canonicalName(skill) {
			return true
		}
	}

	// Special care for short tokens that match unrelated English or Vietnamese words.
	switch sLower {
	case "go":
		// Only match standalone "Go" if context suggests programming, or exact tag/title match.
		if !containsUnicodeWord(textLower, "go") {
			return false
		}
		// Reject phrases like "go to", "go live", "on the go", "go-to-market"
		cleaned := strings.ReplaceAll(textLower, "go to", " ")
		cleaned = strings.ReplaceAll(cleaned, "go-to", " ")
		cleaned = strings.ReplaceAll(cleaned, "go live", " ")
		cleaned = strings.ReplaceAll(cleaned, "on the go", " ")
		cleaned = strings.ReplaceAll(cleaned, "go-live", " ")
		cleaned = strings.ReplaceAll(cleaned, "go ahead", " ")
		return containsUnicodeWord(cleaned, "go") && (strings.Contains(cleaned, "golang") ||
			strings.Contains(cleaned, "go/") ||
			strings.Contains(cleaned, "/go") ||
			strings.Contains(cleaned, "go,") ||
			strings.Contains(cleaned, ", go") ||
			strings.Contains(cleaned, "go developer") ||
			strings.Contains(cleaned, "go engineer") ||
			strings.Contains(cleaned, "go backend") ||
			strings.Contains(cleaned, "(go)") ||
			strings.Contains(cleaned, "(go,") ||
			strings.Contains(cleaned, ", go)"))
	case "node.js", "nodejs":
		if strings.Contains(textLower, "node.js") || strings.Contains(textLower, "nodejs") {
			return true
		}
		// Also match shorthand "Node" in programming titles/stacks like "Node/React" or "Node & C#"
		if containsUnicodeWord(textLower, "node") {
			for _, pat := range []string{
				"node/", "/node", "node,", ", node", "node &", "& node", "node +", "+ node",
				"(node)", "(node,", ", node)", "node developer", "node engineer", "node backend",
				"fullstack node", "full-stack node", "full stack node", "backend node",
			} {
				if strings.Contains(textLower, pat) {
					return true
				}
			}
		}
		return false
	case "ai":
		// Lowercase "ai" is a common Vietnamese pronoun ("who/anyone"), so require uppercase "AI"
		// with Unicode word boundaries or explicit AI engineering phrases.
		if containsUnicodeWord(rawText, "AI") {
			return true
		}
		for _, phrase := range []string{
			"ai engineer", "ai-native", "ai/ml", "genai", "generative ai",
			"agentic ai", "trí tuệ nhân tạo", "ai agent", "ai platform",
			"ai product", "ai automation", "ai application", "ai solutions",
		} {
			if strings.Contains(textLower, phrase) {
				return true
			}
		}
		return false
	case "s3", "ec2", "sqs", "aks", "iot", "mcp", "rag", "llm", "jwt", "gin", "pm2", "zod", "2fa":
		return containsUnicodeWord(textLower, sLower)
	case ".net", "c#", "c++":
		return strings.Contains(textLower, sLower)
	default:
		if len(sLower) <= 4 {
			return containsUnicodeWord(textLower, sLower)
		}
		return strings.Contains(textLower, sLower)
	}
}

func containsWordBoundary(textLower, word string) bool {
	return containsUnicodeWord(textLower, word)
}

// EvaluateJob scores a job against Leo's CV profile and fills matched skills, track, and project suggestions.
func EvaluateJob(job *models.Job, profile models.CVProfile) {
	titleLower := strings.ToLower(job.Title)
	titleNorm := reSpacedDash.ReplaceAllString(titleLower, "-")
	fullText := strings.TrimSpace(job.Title + " " + job.Description + " " + strings.Join(job.Skills, " "))
	textLower := strings.ToLower(fullText)

	var skillTagsLower []string
	for _, s := range job.Skills {
		skillTagsLower = append(skillTagsLower, strings.ToLower(strings.TrimSpace(s)))
	}

	seenMatched := make(map[string]bool)
	var matched []string

	addMatched := func(raw string, points *int, capPts int, perSkill int) {
		canon := canonicalName(raw)
		if seenMatched[canon] {
			return
		}
		seenMatched[canon] = true
		matched = append(matched, canon)
		if *points < capPts {
			*points += perSkill
			if *points > capPts {
				*points = capPts
			}
		}
	}

	tier1Pts, tier2Pts, tier3Pts, tier4Pts := 0, 0, 0, 0
	for _, s := range profile.Tier1Skills {
		if containsSkill(fullText, textLower, s, skillTagsLower) {
			addMatched(s, &tier1Pts, 42, 12)
		}
	}
	for _, s := range profile.Tier2Skills {
		if containsSkill(fullText, textLower, s, skillTagsLower) {
			addMatched(s, &tier2Pts, 25, 10)
		}
	}
	for _, s := range profile.Tier3Skills {
		if containsSkill(fullText, textLower, s, skillTagsLower) {
			addMatched(s, &tier3Pts, 20, 4)
		}
	}
	for _, s := range profile.Tier4Skills {
		if containsSkill(fullText, textLower, s, skillTagsLower) {
			addMatched(s, &tier4Pts, 10, 5)
		}
	}

	score := 0
	var reasons []string

	// 1. Role alignment (+25)
	roleSignals := []string{"backend", "back-end", "back end", "fullstack", "full-stack", "full stack", "golang", "node", "nestjs", "software engineer", "ai engineer", "agentic", "platform engineer", "distributed", "microservices"}
	roleMatched := false
	for _, sig := range roleSignals {
		if strings.Contains(titleNorm, sig) || strings.Contains(titleLower, sig) {
			roleMatched = true
			break
		}
	}
	if roleMatched {
		score += 25
		reasons = append(reasons, "Đúng vị trí mục tiêu (Backend / Fullstack / AI-Native)")
	} else if strings.Contains(titleLower, "developer") || strings.Contains(titleLower, "engineer") || strings.Contains(foldVietnamese(job.Title), "lap trinh") {
		score += 12
	}

	// 2. Seniority alignment (+10 or -25)
	seniorSignals := []string{"senior", "sr.", "lead", "staff", "middle", "mid-senior", "principal", "architect", "chuyên viên cao cấp"}
	juniorSignals := []string{"intern", "fresher", "thực tập", "junior only"}
	hasSenior := false
	for _, sig := range seniorSignals {
		if strings.Contains(titleLower, sig) || strings.Contains(textLower, "3+ years") || strings.Contains(textLower, "4+ years") || strings.Contains(textLower, "5+ years") || strings.Contains(textLower, "3 năm") || strings.Contains(textLower, "5 năm") {
			hasSenior = true
			break
		}
	}
	hasJunior := false
	for _, sig := range juniorSignals {
		if strings.Contains(titleLower, sig) {
			hasJunior = true
			break
		}
	}
	if hasJunior && !hasSenior {
		score -= 25
		reasons = append(reasons, "Cấp bậc Intern/Fresher thấp hơn kinh nghiệm 5+ năm")
	} else if hasSenior {
		score += 10
		reasons = append(reasons, "Khớp cấp bậc Middle/Senior (5+ năm kinh nghiệm)")
	}

	// 3. Skill tier points
	score += tier1Pts + tier2Pts + tier3Pts + tier4Pts
	if tier1Pts >= 12 {
		reasons = append(reasons, "Trùng khớp Core Backend (Golang / Node.js / NestJS / TypeScript)")
	}
	if tier2Pts >= 10 {
		reasons = append(reasons, "Lợi thế mạnh về AI/LLM/RAG/Agentic")
	}

	// 4. Location / WorkMode bonus (+8)
	locLower := foldVietnamese(job.Location + " " + job.WorkMode + " " + fullText)
	if strings.Contains(locLower, "ho chi minh") || strings.Contains(locLower, "hcm") || strings.Contains(locLower, "remote") || strings.Contains(locLower, "hybrid") {
		score += 8
		reasons = append(reasons, "Phù hợp địa điểm làm việc (TP.HCM / Remote / Hybrid)")
	}

	// 5. Off-stack penalty (-30)
	offStackMarkers := []string{".net", "c#", "laravel", "wordpress", "cobol", "swift", "unity", "ruby on rails", "sap ", "abap", "magento", "drupal"}
	hasCoreLeo := seenMatched["Golang"] || seenMatched["Node.js"] || seenMatched["NestJS"] || seenMatched["TypeScript"] || seenMatched["AI"] || seenMatched["LLM"] || seenMatched["RAG"] || seenMatched["ReactJS"] || seenMatched["Flutter"]
	if !hasCoreLeo {
		for _, off := range offStackMarkers {
			if strings.Contains(titleLower, off) || containsSkill(fullText, textLower, off, skillTagsLower) {
				score -= 30
				reasons = append(reasons, "Công nghệ chính không phải Go/Node.js/AI trong CV")
				break
			}
		}
	}

	// 6. Missing skills detection
	var missing []string
	for _, ext := range externalSkillChecks {
		if containsSkill(fullText, textLower, ext, skillTagsLower) {
			canon := canonicalName(ext)
			if !seenMatched[canon] {
				missing = append(missing, canon)
			}
		}
	}

	if score < 5 {
		score = 5
	}
	if score > 99 {
		score = 99
	}

	job.MatchScore = score
	if score >= 75 {
		job.MatchLevel = "high"
	} else if score >= 50 {
		job.MatchLevel = "medium"
	} else {
		job.MatchLevel = "low"
	}

	sort.Strings(matched)
	job.MatchedSkills = matched
	job.MissingSkills = missing
	job.MatchReasons = reasons

	// Determine RecommendedTrack
	hasGo := seenMatched["Golang"] || reGoWord.MatchString(titleLower)
	hasNode := seenMatched["Node.js"] || seenMatched["NestJS"] || seenMatched["Express.js"] || seenMatched["TypeScript"]
	titleHasAI := containsUnicodeWord(job.Title, "AI") || strings.Contains(titleLower, "ai ") || strings.Contains(titleLower, "ai-") || strings.Contains(titleLower, "ai/")
	hasAI := tier2Pts >= 10 || titleHasAI || strings.Contains(titleLower, "llm") || strings.Contains(titleLower, "agent") || strings.Contains(titleLower, "rag")
	hasFE := seenMatched["ReactJS"] || seenMatched["Flutter"] || strings.Contains(titleNorm, "fullstack") || strings.Contains(titleNorm, "full-stack") || strings.Contains(titleLower, "full stack")

	switch {
	case hasAI && (hasGo || hasNode || titleHasAI):
		job.RecommendedTrack = "AI-Native (LLM / RAG / Agents)"
	case hasFE && (hasGo || hasNode):
		job.RecommendedTrack = "Fullstack (Go/Node + React/Flutter)"
	case hasGo:
		job.RecommendedTrack = "Backend Golang & Microservices"
	case hasNode:
		job.RecommendedTrack = "Node.js / NestJS Backend"
	case tier3Pts >= 8:
		job.RecommendedTrack = "Cloud / DevOps & Distributed Systems"
	default:
		job.RecommendedTrack = "Software Engineering (Tham khảo)"
	}

	// Pick top 2 Flagship Projects from CV
	type projScore struct {
		name  string
		score int
	}
	var pScores []projScore
	for _, p := range profile.Projects {
		ps := 0
		for _, kw := range p.Keywords {
			if strings.Contains(textLower, strings.ToLower(kw)) {
				ps++
			}
		}
		pScores = append(pScores, projScore{name: p.Name, score: ps})
	}
	sort.Slice(pScores, func(i, j int) bool {
		return pScores[i].score > pScores[j].score
	})
	var recProjs []string
	for i := 0; i < len(pScores) && i < 2; i++ {
		if pScores[i].score > 0 || i == 0 {
			recProjs = append(recProjs, pScores[i].name)
		}
	}
	job.RecommendedProjects = recProjs

	// Infer WorkMode if unknown
	if job.WorkMode == "" || job.WorkMode == "Unknown" {
		switch {
		case strings.Contains(locLower, "remote"):
			job.WorkMode = "Remote"
		case strings.Contains(locLower, "hybrid"):
			job.WorkMode = "Hybrid"
		case strings.Contains(locLower, "on-site") || strings.Contains(locLower, "onsite") || strings.Contains(locLower, "at office") || strings.Contains(locLower, "truc tiep"):
			job.WorkMode = "On-site"
		default:
			job.WorkMode = "Unknown"
		}
	}
}

// ParseRawJobPost converts pasted text from Zalo, Facebook, Threads, or TopCV into a scored Job.
func ParseRawJobPost(req models.ImportJobRequest, profile models.CVProfile) models.Job {
	raw := strings.TrimSpace(req.RawText)
	urlLower := strings.ToLower(req.URL)
	rawLower := strings.ToLower(raw)

	platform := strings.ToLower(strings.TrimSpace(req.Platform))
	if platform == "" || platform == "auto" {
		switch {
		case strings.Contains(urlLower, "threads.net") || strings.Contains(urlLower, "threads.com"):
			platform = "threads"
		case strings.Contains(urlLower, "facebook.com") || strings.Contains(urlLower, "fb.com"):
			platform = "facebook"
		case strings.Contains(urlLower, "zalo.me") || strings.Contains(rawLower, "zalo"):
			platform = "zalo"
		case strings.Contains(urlLower, "topcv.vn"):
			platform = "topcv"
		case strings.Contains(urlLower, "linkedin.com"):
			platform = "linkedin"
		case strings.Contains(urlLower, "itviec.com"):
			platform = "itviec"
		case strings.Contains(urlLower, "topdev.vn") || strings.Contains(urlLower, "saramin.vn"):
			platform = "topdev"
		case strings.Contains(urlLower, "vieclam24h.vn") || strings.Contains(urlLower, "timviec24h"):
			platform = "vieclam24h"
		case strings.Contains(rawLower, "threads"):
			platform = "threads"
		case strings.Contains(rawLower, "facebook") || strings.Contains(rawLower, "group"):
			platform = "facebook"
		case strings.Contains(rawLower, "topcv"):
			platform = "topcv"
		case strings.Contains(rawLower, "saramin"):
			platform = "topdev"
		case strings.Contains(rawLower, "vieclam24h") || strings.Contains(rawLower, "timviec24h"):
			platform = "vieclam24h"
		default:
			platform = "zalo"
		}
	}

	title := strings.TrimSpace(req.Title)
	if title == "" && raw != "" {
		lines := strings.Split(raw, "\n")
		for _, line := range lines {
			clean := strings.TrimSpace(line)
			if clean == "" || strings.HasPrefix(strings.ToLower(clean), "http") {
				continue
			}
			// Clean decorative hashtags/brackets at start if short
			if len([]rune(clean)) > 90 {
				runes := []rune(clean)
				clean = string(runes[:87]) + "..."
			}
			title = clean
			break
		}
	}
	if title == "" {
		title = "IT Job Opportunity (" + strings.ToUpper(platform) + ")"
	}

	company := strings.TrimSpace(req.Company)
	if company == "" {
		company = extractCompanyHint(raw)
	}
	if company == "" {
		company = "HR / Nguồn " + strings.ToUpper(platform)
	}

	salary := strings.TrimSpace(req.Salary)
	if salary == "" {
		salary = extractSalaryHint(raw)
	}

	contact := strings.TrimSpace(req.ContactInfo)
	if contact == "" {
		var parts []string
		if m := reZaloLink.FindString(raw); m != "" {
			parts = append(parts, m)
		}
		if m := rePhone.FindString(raw); m != "" {
			parts = append(parts, "SĐT/Zalo: "+strings.TrimSpace(m))
		}
		if m := reEmail.FindString(raw); m != "" {
			parts = append(parts, "Email: "+strings.TrimSpace(m))
		}
		contact = strings.Join(parts, " | ")
	}

	location := strings.TrimSpace(req.Location)
	if location == "" {
		switch {
		case strings.Contains(rawLower, "hồ chí minh") || strings.Contains(rawLower, "ho chi minh") || strings.Contains(rawLower, "hcm") || strings.Contains(rawLower, "sài gòn"):
			location = "Ho Chi Minh City"
		case strings.Contains(rawLower, "hà nội") || strings.Contains(rawLower, "ha noi"):
			location = "Ha Noi"
		case strings.Contains(rawLower, "đà nẵng") || strings.Contains(rawLower, "da nang"):
			location = "Da Nang"
		case strings.Contains(rawLower, "remote"):
			location = "Remote"
		default:
			location = "Vietnam"
		}
	}

	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "saved"
	}

	idSeed := req.URL
	if idSeed == "" {
		idSeed = platform + "|" + title + "|" + raw
	}
	sum := sha1.Sum([]byte(idSeed))
	id := platform + "-" + hex.EncodeToString(sum[:6])

	now := time.Now()
	expiresAt := extractDeadlineHint(raw, now)

	job := models.Job{
		ID:          id,
		Platform:    platform,
		Title:       title,
		Company:     company,
		Location:    location,
		WorkMode:    req.WorkMode,
		Salary:      salary,
		PostedAt:    "Vừa nhập (" + now.Format("02/01 15:04") + ")",
		ExpiresAt:   expiresAt,
		URL:         strings.TrimSpace(req.URL),
		Description: raw,
		ContactInfo: contact,
		Status:      status,
		FetchedAt:   now,
	}

	EvaluateJob(&job, profile)
	return job
}

func extractSalaryHint(raw string) string {
	lines := strings.Split(raw, "\n")
	// Pass 1: prioritize lines explicitly mentioning salary/income keywords
	for _, line := range lines {
		low := strings.ToLower(line)
		if strings.Contains(low, "lương") || strings.Contains(low, "salary") || strings.Contains(low, "thu nhập") || strings.Contains(low, "offer") || strings.Contains(low, "package") || strings.Contains(low, "upto") || strings.Contains(low, "up to") {
			if m := reSalaryLine.FindString(line); m != "" {
				return strings.TrimSpace(m)
			}
		}
	}
	// Pass 2: fallback scan per line without crossing newlines
	for _, line := range lines {
		if m := reSalaryLine.FindString(line); m != "" {
			return strings.TrimSpace(m)
		}
	}
	return ""
}

func extractCompanyHint(raw string) string {
	lines := strings.Split(raw, "\n")
	for _, line := range lines {
		low := strings.ToLower(strings.TrimSpace(line))
		for _, prefix := range []string{"công ty:", "company:", "tại công ty", "team "} {
			if strings.HasPrefix(low, prefix) {
				val := strings.TrimSpace(line[len(prefix):])
				if len(val) > 2 && len(val) < 80 {
					return val
				}
			}
		}
	}
	return ""
}

// GeneratePitch crafts tailored Vietnamese & English application messages for a job.
func GeneratePitch(job models.Job, profile models.CVProfile) models.PitchResponse {
	skillsStr := "Golang, Node.js (NestJS), TypeScript, Microservices, PostgreSQL/Kafka và AI-Native (LLM/RAG)"
	if len(job.MatchedSkills) > 0 {
		limit := len(job.MatchedSkills)
		if limit > 6 {
			limit = 6
		}
		skillsStr = strings.Join(job.MatchedSkills[:limit], ", ")
	}

	projSummary := ""
	if len(job.RecommendedProjects) > 0 {
		for _, p := range profile.Projects {
			if p.Name == job.RecommendedProjects[0] {
				projSummary = p.Summary
				break
			}
		}
	}
	if projSummary == "" && len(profile.Projects) > 0 {
		projSummary = profile.Projects[0].Summary
	}

	vi := fmt.Sprintf(
		"Chào anh/chị HR bên %s,\n\n"+
			"Mình là Trương Tăng Quang (Leo), Senior Backend & Fullstack Engineer (5+ năm kinh nghiệm). "+
			"Mình vừa đọc tin tuyển dụng vị trí %s và thấy rất khớp với kinh nghiệm thực chiến của mình (%s).\n\n"+
			"Điểm nổi bật gần đây: %s\n\n"+
			"Anh/chị xem thêm hồ sơ & 13 dự án production của mình tại:\n"+
			"- Portfolio & Web CV: %s\n"+
			"- LinkedIn: %s\n"+
			"- SĐT / Zalo: %s | Email: %s\n\n"+
			"Rất mong được trao đổi thêm với team!",
		job.Company, job.Title, skillsStr, projSummary, profile.Portfolio, profile.LinkedIn, profile.Phone, profile.Email,
	)

	en := fmt.Sprintf(
		"Hi %s Hiring Team,\n\n"+
			"I am Truong Tang Quang (Leo), a Senior Backend & Fullstack Software Engineer with 5+ years of production experience building distributed systems in Golang, Node.js (NestJS/TypeScript), React/Flutter, and AI-Native LLM/RAG pipelines.\n\n"+
			"I am very interested in the %s role, especially given my direct hands-on alignment with %s. Most recently, I architected production microservices, multi-LLM/RAG orchestration, Kafka event-driven pipelines, and Kubernetes/ArgoCD GitOps deployments.\n\n"+
			"You can review my full architecture archive (13 production projects) and CV here:\n"+
			"- Portfolio: %s\n"+
			"- GitHub: %s\n"+
			"- LinkedIn: %s\n"+
			"- Contact: %s | %s\n\n"+
			"Best regards,\nTruong Tang Quang (Leo)",
		job.Company, job.Title, skillsStr, profile.Portfolio, profile.GitHub, profile.LinkedIn, profile.Email, profile.Phone,
	)

	return models.PitchResponse{
		VietnameseShort: vi,
		EnglishPro:      en,
	}
}

var (
	nonSoftwareTitlePhrases = []string{
		// Industrial / Hardware / Mechanical / Civil / Repair / Manufacturing
		"phay", "mai cnc", "gia cong", "khuon duc", "scada", "hvac", "cap thoat nuoc",
		"co khi", "mechanical", "hardware engineer", "phan cung", "sua chua iphone",
		"sua chua dien thoai", "sua chua may", "lap dat", "bao tri vien thong", "camera",
		"site engineer", "mang xay dung", "ky su xay dung", "cong trinh", "construction",
		"manufacturing", "production engineer", "analytical instruments", "service engineer",
		"ky thuat gis", "trac dia", "dien lanh", "dien cong nghiep", "dien tu cong nghiep",
		// Sales / Marketing / PR / E-commerce / Business Development
		"kinh doanh", "ban hang", "pre-sale", "presale", "tu van ban hang",
		"phat trien doi tac", "marketing", "chief marketing", "influencer", "livestream",
		"truyen thong", "san tmdt", "thuong mai dien tu", "telesale", "account executive",
		"business development", "commercial operation", "growth executive",
		// HR / Admin / Assistant / Finance / Accounting / Legal / Education / CSKH / Moderation
		"nhan su", "hr specialist", "talent acquisition", "tuyen dung", "hanh chinh",
		"van phong", "tro ly", "assistant", "secretary", "management trainee",
		"ke toan", "accounting", "finance manager", "tai chinh", "kiem toan",
		"chung khoan", "hang hoa phai sinh", "phien dich", "bien dich", "phap ly",
		"gan nhan du lieu", "giao vien", "giang vien", "teacher", "tutor",
		"cham soc khach hang", "customer service", "customer support", "kiem duyet",
		"content moderator", "tong dai", "call center",
		// Non-software IT Support / Helpdesk / SysAdmin / Network / Implementation / PM / BA / Design / InfoSec
		"helpdesk", "help desk", "it support", "platform support", "technical support",
		"systems administrator", "system administrator", "quan tri he thong", "quan tri mang",
		"he thong mang", "van hanh he thong-mang", "van hanh he thong mang",
		"it infrastructure specialist", "nhan vien it infrastructure", "ha tang cong nghe", "ha tang cntt",
		"nha may", "ky thuat it", "ky thuat vien it", "it senior staff",
		"nhan vien cong nghe thong tin", "chuyen vien cong nghe thong tin",
		"trien khai phan mem", "trien khai giai phap", "trien khai ky thuat",
		"tu van phan mem", "tu van giai phap phan mem", "tu van trien khai",
		"bao hanh phan mem", "erp administration",
		"business analyst", "phan tich nghiep vu", "phan tich he thong",
		"phan tich so lieu", "phan tich du lieu", "data analyst", "data services",
		"product manager", "project manager", "quan ly du an", "operations manager",
		"executive officer", "creative designer", "graphic designer", "motion designer",
		"ui/ux", "ux/ui", "thiet ke do hoa", "thiet ke website", "quantitative researcher",
		"an ninh mang", "an toan thong tin", "red team", "pentest",
	}

	nonSoftwareTitleWords = []string{
		"sales", "sale", "mep", "cmo", "gis", "plc", "cnc", "cskh", "seo", "hr",
	}

	nonSoftwareDescTraps = []string{
		"mastercam", "phay cnc", "tien cnc", "lap trinh cnc", "lap trinh plc",
		"co khi che tao may", "sua chua iphone", "gan nhan du lieu hinh anh",
	}

	positiveSoftwarePhrases = []string{
		"software engineer", "software developer", "software development", "software backend",
		"ky su phan mem", "phat trien phan mem", "phat trien app", "lap trinh",
		"developer", "backend", "back-end", "back end", "fullstack", "full-stack", "full stack",
		"frontend", "front-end", "front end", "web dev", "mobile dev", "app dev",
		"devops", "devsecops", "site reliability", "platform engineer", "cloud engineer", "cloud app",
		"data engineer", "ai engineer", "ml engineer", "machine learning", "ai/ml", "ky su ai",
		"tri tue nhan tao", "genai", "generative ai", "llm", "agentic", "ai-native",
		"ai engineering", "ai automation", "ai & automation", "ai application engineer", "ai quality engineer",
		"technical architect", "solution architect", "solutions architect",
		"tech lead", "technical lead", "engineering lead", "engineering team lead",
		"director, engineering", "director of engineering", "vp of engineering",
		"forward deployed engineer", "embedded software", "firmware", "robotics software",
		"automation test", "qa automation", "qc automation", "sdet", "quality engineer",
		"verification engineer", "bridge software", "bridge system engineer", "brse",
		"truong nhom java", "truong nhom golang", "truong nhom backend", "truong nhom lap trinh",
		"golang", "nodejs", "node.js", "nestjs", "typescript", "javascript", "reactjs", "react.js",
		"nextjs", "next.js", "vuejs", "vue.js", "angular", "flutter", "android", "kotlin",
		"python", "laravel", ".net", "c#", "c++", "ruby on rails", "cobol", "odoo", "salesforce",
	}

	positiveSoftwareWords = []string{
		"dev", "sre", "java", "php", "rust", "scala", "ios", "swift",
	}

	borderlineTechTitles = []string{
		"product engineer", "system engineer", "chuyen vien phat trien ai",
	}

	softwareStackEvidence = []string{
		"golang", "node.js", "nodejs", "python", "java", "typescript", "javascript",
		"react", "kubernetes", "docker", "microservices", "machine learning", "llm",
		"restful", "graphql", "postgresql", "mongodb", "redis", "kafka",
	}

	internFresherTitlePhrases = []string{
		"thuc tap", "sinh vien", "moi ra truong", "moi tot nghiep",
		"fresh grad", "fresh graduate", "new grad", "new graduate",
		"recent graduate", "graduate program", "entry-level", "entry level",
		"early career", "campus hire", "co-op",
	}

	internFresherTitleWords = []string{
		"intern", "internship", "fresher", "fresh", "trainee", "tts",
	}

	internFresherTagSet = map[string]bool{
		"thuc tap":       true,
		"thuc tap sinh":  true,
		"intern":         true,
		"internship":     true,
		"fresher":        true,
		"sinh vien":      true,
		"moi tot nghiep": true,
		"moi ra truong":  true,
		"trainee":        true,
	}

	midSeniorOverrideWords = []string{
		"middle", "senior", "lead", "staff", "principal", "architect", "manager",
	}
)

// IsInternOrFresher returns true when a job targets Intern, Fresher, Student, or Fresh Graduate roles
// (we only keep Junior level and above).
func IsInternOrFresher(job models.Job) bool {
	titleFolded := foldVietnamese(strings.TrimSpace(job.Title))
	if titleFolded != "" {
		titleNorm := reSpacedDash.ReplaceAllString(titleFolded, "-")
		titleNorm = reSpacedSlash.ReplaceAllString(titleNorm, "/")
		titleNorm = strings.Join(strings.Fields(titleNorm), " ")

		hasInternOrFresherTitle := false
		for _, p := range internFresherTitlePhrases {
			if strings.Contains(titleNorm, p) || strings.Contains(titleFolded, p) {
				hasInternOrFresherTitle = true
				break
			}
		}
		if !hasInternOrFresherTitle {
			for _, w := range internFresherTitleWords {
				if containsUnicodeWord(titleNorm, w) {
					hasInternOrFresherTitle = true
					break
				}
			}
		}
		if hasInternOrFresherTitle {
			// Only keep if title explicitly spans into Middle/Senior+ (e.g. "Fresher/Middle/Senior"),
			// NOT "Fresher/Junior" or pure Intern/Fresher postings.
			for _, up := range midSeniorOverrideWords {
				if containsUnicodeWord(titleNorm, up) {
					return false
				}
			}
			return true
		}
	}

	// Check explicit platform skill/level tags (e.g. ViecLam24h smart_tags "Thực tập")
	for _, sk := range job.Skills {
		tag := strings.Join(strings.Fields(foldVietnamese(sk)), " ")
		if internFresherTagSet[tag] {
			return true
		}
	}

	// Check Saramin structured "Level: ..." header line (first line of Description)
	descTrim := strings.TrimSpace(job.Description)
	if strings.HasPrefix(strings.ToLower(descTrim), "level:") {
		firstLine := descTrim
		if idx := strings.IndexByte(firstLine, '\n'); idx != -1 {
			firstLine = firstLine[:idx]
		}
		levelPart := firstLine
		if pipeIdx := strings.IndexByte(levelPart, '|'); pipeIdx != -1 {
			levelPart = levelPart[:pipeIdx]
		}
		levelFolded := foldVietnamese(levelPart)
		hasEntryLevel := strings.Contains(levelFolded, "moi tot nghiep") ||
			strings.Contains(levelFolded, "thuc tap") ||
			containsUnicodeWord(levelFolded, "intern") ||
			containsUnicodeWord(levelFolded, "fresher") ||
			strings.Contains(levelFolded, "sinh vien")
		hasExperiencedLevel := strings.Contains(levelFolded, "nhan vien") ||
			strings.Contains(levelFolded, "chuyen vien") ||
			strings.Contains(levelFolded, "truong nhom") ||
			strings.Contains(levelFolded, "quan ly") ||
			containsUnicodeWord(levelFolded, "junior") ||
			containsUnicodeWord(levelFolded, "middle") ||
			containsUnicodeWord(levelFolded, "senior")
		if hasEntryLevel && !hasExperiencedLevel {
			return true
		}
	}

	return false
}

// IsITSoftwareJob returns true only when a job is a genuine IT Software Engineering role
// (excluding Sales, Marketing, HR, Admin, Finance, CSKH, Mechanical/CNC/PLC, IT Helpdesk/Hardware, PM/BA/Design).
func IsITSoftwareJob(job models.Job) bool {
	titleFolded := foldVietnamese(strings.TrimSpace(job.Title))
	if titleFolded == "" {
		return false
	}
	titleNorm := reSpacedDash.ReplaceAllString(titleFolded, "-")
	titleNorm = reSpacedSlash.ReplaceAllString(titleNorm, "/")
	titleNorm = strings.Join(strings.Fields(titleNorm), " ")

	// Allow explicit software developer titles that happen to start with "nhan vien it" (e.g. "Nhan Vien IT Lap Trinh Web")
	isExplicitDev := strings.Contains(titleNorm, "lap trinh") ||
		strings.Contains(titleNorm, "developer") ||
		strings.Contains(titleNorm, "software")

	// 1. Hard-exclude non-IT-software roles by title phrase
	for _, ex := range nonSoftwareTitlePhrases {
		if strings.Contains(titleNorm, ex) || strings.Contains(titleFolded, ex) {
			return false
		}
	}
	if !isExplicitDev {
		for _, genericIT := range []string{"nhan vien it", "chuyen vien it"} {
			if strings.Contains(titleNorm, genericIT) {
				return false
			}
		}
	}
	// 2. Hard-exclude non-IT-software standalone words (word-bounded so "sales" does not block "salesforce")
	for _, w := range nonSoftwareTitleWords {
		if containsUnicodeWord(titleNorm, w) {
			return false
		}
	}

	// 3. Reject disguised industrial/hardware/data-labeling jobs caught in description
	descFolded := foldVietnamese(job.Description)
	for _, trap := range nonSoftwareDescTraps {
		if strings.Contains(descFolded, trap) {
			return false
		}
	}

	// 4. Positive IT Software role signal required in title
	for _, pos := range positiveSoftwarePhrases {
		if strings.Contains(titleNorm, pos) || strings.Contains(titleFolded, pos) {
			return true
		}
	}
	for _, w := range positiveSoftwareWords {
		if containsUnicodeWord(titleNorm, w) {
			return true
		}
	}

	// 5. Borderline tech-adjacent titles (e.g. Product Engineer, System Engineer) require dev stack proof or IT-only board
	for _, bt := range borderlineTechTitles {
		if strings.Contains(titleNorm, bt) {
			if job.Platform == "itviec" || job.Platform == "topcv" {
				return true
			}
			hay := foldVietnamese(strings.Join(job.Skills, " ") + " " + job.Description)
			for _, tk := range softwareStackEvidence {
				if strings.Contains(hay, tk) {
					return true
				}
			}
		}
	}

	return false
}

// JobDedupKey builds a canonical per-platform key to collapse duplicate postings of the same role & company.
func JobDedupKey(job models.Job) string {
	plat := strings.ToLower(strings.TrimSpace(job.Platform))
	title := strings.Join(strings.Fields(foldVietnamese(job.Title)), " ")
	company := strings.Join(strings.Fields(foldVietnamese(job.Company)), " ")
	if title == "" || company == "" {
		return job.ID
	}
	return plat + "|" + title + "|" + company
}

// IsHCMOrRemote returns true when a job is located in Ho Chi Minh City or supports Remote work.
func IsHCMOrRemote(job models.Job) bool {
	hay := foldVietnamese(job.Location + " " + job.WorkMode + " " + job.Title)
	// Remote jobs are always allowed regardless of office location
	for _, rm := range []string{"remote", "work from home", "wfh", "tu xa"} {
		if strings.Contains(hay, rm) {
			return true
		}
	}

	locFolded := foldVietnamese(job.Location)
	// Reject jobs whose explicit street address is in an outside province (e.g. Tay Ninh) even if tagged HCM
	for _, outside := range []string{"tinh tay ninh", "xa duc hoa", "tinh long an", "tinh dong nai"} {
		if strings.Contains(locFolded, outside) {
			return false
		}
	}

	markers := []string{
		"ho chi minh", "hcm", "tphcm", "tp.hcm",
		"sai gon", "saigon", "thu duc",
		"tan binh", "binh thanh", "phu nhuan",
		"quan 1", "quan 2", "quan 3", "quan 4", "quan 5", "quan 7", "quan 10",
		"district 1", "district 3", "district 7",
	}
	for _, m := range markers {
		if strings.Contains(hay, m) {
			return true
		}
	}
	return false
}

// ParseFlexibleDate parses YYYY-MM-DD, DD/MM/YYYY, DD-MM-YYYY, or RFC3339 into a calendar date.
func ParseFlexibleDate(raw string, loc *time.Location) (time.Time, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Time{}, false
	}
	if loc == nil {
		loc = time.Local
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		t = t.In(loc)
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc), true
	}
	if m := reDateYMD.FindStringSubmatch(s); len(m) == 4 {
		y, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		d, _ := strconv.Atoi(m[3])
		if mo >= 1 && mo <= 12 && d >= 1 && d <= 31 {
			return time.Date(y, time.Month(mo), d, 0, 0, 0, 0, loc), true
		}
	}
	if m := reDateDMY.FindStringSubmatch(s); len(m) == 4 {
		d, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		y, _ := strconv.Atoi(m[3])
		if mo >= 1 && mo <= 12 && d >= 1 && d <= 31 {
			return time.Date(y, time.Month(mo), d, 0, 0, 0, 0, loc), true
		}
	}
	return time.Time{}, false
}

func extractDeadlineHint(raw string, now time.Time) string {
	folded := foldVietnamese(raw)
	if m := reDeadlineDay.FindStringSubmatch(folded); len(m) >= 2 {
		if dt, ok := ParseFlexibleDate(m[1], now.Location()); ok {
			return dt.Format("2006-01-02")
		}
	}
	if m := reRemainDays.FindStringSubmatch(folded); len(m) >= 2 {
		if days, err := strconv.Atoi(m[1]); err == nil && days >= 0 && days <= 180 {
			return now.AddDate(0, 0, days).Format("2006-01-02")
		}
	}
	return ""
}

// IsExpiredJob returns true if a job has passed its explicit deadline, is explicitly marked closed/expired,
// or was posted/fetched more than MaxJobAgeDays (30 days) ago.
func IsExpiredJob(job models.Job, now time.Time) bool {
	loc := now.Location()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)

	// 1. Explicit deadline (authoritative when present: Saramin expires.date, ViecLam24h resume_apply_expired, or parsed JD deadline)
	if strings.TrimSpace(job.ExpiresAt) != "" {
		if expDate, ok := ParseFlexibleDate(job.ExpiresAt, loc); ok {
			return expDate.Before(todayStart)
		}
	}

	// 2. Explicit closed/expired markers in PostedAt
	postedFolded := foldVietnamese(strings.TrimSpace(job.PostedAt))
	for _, marker := range []string{"het han", "expired", "closed", "da dong", "ngung tuyen"} {
		if strings.Contains(postedFolded, marker) {
			return true
		}
	}

	// 3. Relative age in PostedAt (e.g. LinkedIn "2 years ago", "1 month ago"; ITviec "Posted 34 days ago")
	if m := reRelAge.FindStringSubmatch(postedFolded); len(m) == 3 {
		n, _ := strconv.Atoi(m[1])
		unit := m[2]
		ageDays := 0
		switch {
		case strings.HasPrefix(unit, "year") || unit == "nam":
			ageDays = n * 365
		case strings.HasPrefix(unit, "month") || unit == "thang":
			ageDays = n * 31
		case strings.HasPrefix(unit, "week") || unit == "tuan":
			ageDays = n * 7
		case strings.HasPrefix(unit, "day") || unit == "ngay":
			ageDays = n
		}
		elapsed := 0
		if !job.FetchedAt.IsZero() && now.After(job.FetchedAt) {
			elapsed = int(now.Sub(job.FetchedAt).Hours() / 24)
		}
		if ageDays+elapsed > MaxJobAgeDays {
			return true
		}
	}

	// 4. Absolute date in PostedAt (e.g. ViecLam24h "05/11/2026" when ExpiresAt is absent)
	if postedDate, ok := ParseFlexibleDate(job.PostedAt, loc); ok {
		if int(todayStart.Sub(postedDate).Hours()/24) > MaxJobAgeDays {
			return true
		}
	}

	// 5. Fallback staleness check on FetchedAt when no explicit ExpiresAt exists
	if !job.FetchedAt.IsZero() && now.Sub(job.FetchedAt) > time.Duration(MaxJobAgeDays)*24*time.Hour {
		return true
	}

	return false
}
