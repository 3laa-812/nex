// Command seed loads the development and pilot catalog: tracks, skills, job
// roles with their skills, one published roadmap per software track, published
// rubrics (backend design §16, M3-T4), one simulation (M5-T4) and the pilot
// mission set with its rubrics and deliverables (M6-T6).
//
// Every statement is idempotent: a second run changes nothing. The command
// refuses to run when NEX_ENV=production, unless NEX_SEED_ALLOW_PRODUCTION=true.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/3laa-812/nex/backend/internal/modules/catalog/domain"
	"github.com/3laa-812/nex/backend/internal/platform/config"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/obs"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
}

// seedID builds a stable id, so a re-run conflicts instead of duplicating.
func seedID(n int) uuid.UUID {
	return uuid.MustParse(fmt.Sprintf("01930000-0000-7000-8000-%012d", n))
}

const (
	mentorID = 99
)

type skillSeed struct {
	id          int
	track       int
	slug        string
	name        domain.LocalizedText
	description domain.LocalizedText
}

type roleSkillSeed struct {
	skill  int
	level  int
	weight int
}

type roleSeed struct {
	id     int
	track  int
	slug   string
	name   domain.LocalizedText
	level  string
	skills []roleSkillSeed
}

type topicSeed struct {
	skill    int
	slug     string
	title    domain.LocalizedText
	outcome  domain.LocalizedText
	minutes  int
	resource string
}

type stageSeed struct {
	title  domain.LocalizedText
	topics []topicSeed
}

type roadmapSeed struct {
	id      int
	track   int
	slug    string
	title   domain.LocalizedText
	summary domain.LocalizedText
	stages  []stageSeed
}

func en(s string) domain.LocalizedText { return domain.LocalizedText{EN: s} }
func both(a, e string) domain.LocalizedText {
	return domain.LocalizedText{AR: a, EN: e}
}

// tracks are the seeded tracks. Software tracks get a roadmap; the others do
// not yet.
var tracks = []struct {
	id       int
	slug     string
	name     domain.LocalizedText
	family   string
	position int
}{
	{1, "backend", both("الباك إند", "Backend"), "software", 1},
	{2, "frontend", both("الفرونت إند", "Frontend"), "software", 2},
	{3, "mobile", both("الموبايل", "Mobile"), "software", 3},
	{4, "data-ai", both("البيانات والذكاء الاصطناعي", "Data and AI"), "software", 4},
	{5, "devops", both("الديف أوبس", "DevOps"), "software", 5},
	{6, "embedded", both("الأنظمة المدمجة", "Embedded systems"), "engineering_other", 6},
}

var skills = []skillSeed{
	{11, 1, "http-basics", both("أساسيات HTTP", "HTTP basics"), en("Requests, responses, methods and status codes.")},
	{12, 1, "sql-basics", both("أساسيات SQL", "SQL basics"), en("Select, join, index and a simple schema.")},
	{13, 1, "git-basics", both("أساسيات Git", "Git basics"), en("Commits, branches, merges and pull requests.")},
	{21, 2, "html-css", both("HTML و CSS", "HTML and CSS"), en("Semantic markup and layout with flexbox and grid.")},
	{22, 2, "javascript-basics", both("أساسيات جافاسكريبت", "JavaScript basics"), en("Values, functions, the DOM and events.")},
	{23, 2, "accessibility", both("إتاحة الوصول", "Accessibility"), en("Keyboard use, labels and contrast.")},
	{31, 3, "mobile-layout", both("تخطيط الواجهات", "Mobile layouts"), en("Screens, lists and safe areas on a phone.")},
	{32, 3, "mobile-state", both("حالة التطبيق", "App state"), en("Local state, loading and error states.")},
	{41, 4, "python-basics", both("أساسيات بايثون", "Python basics"), en("Types, functions and modules.")},
	{42, 4, "data-cleaning", both("تنظيف البيانات", "Data cleaning"), en("Missing values, types and duplicates.")},
	{51, 5, "linux-basics", both("أساسيات لينكس", "Linux basics"), en("Files, processes and permissions.")},
	{52, 5, "containers", both("الحاويات", "Containers"), en("Images, containers and ports.")},
	{61, 6, "embedded-c", both("لغة C للأنظمة المدمجة", "C for embedded"), en("Pointers, memory and registers.")},
}

var roles = []roleSeed{
	{71, 1, "junior-backend-developer", both("مطوّر باك إند مبتدئ", "Junior backend developer"), "junior", []roleSkillSeed{{11, 2, 3}, {12, 2, 3}, {13, 1, 1}}},
	{72, 2, "junior-frontend-developer", both("مطوّر فرونت إند مبتدئ", "Junior frontend developer"), "junior", []roleSkillSeed{{21, 3, 3}, {22, 2, 3}, {23, 1, 1}}},
	{73, 3, "junior-mobile-developer", both("مطوّر موبايل مبتدئ", "Junior mobile developer"), "junior", []roleSkillSeed{{31, 2, 3}, {32, 2, 3}}},
	{74, 4, "junior-data-analyst", both("محلّل بيانات مبتدئ", "Junior data analyst"), "junior", []roleSkillSeed{{41, 2, 3}, {42, 2, 3}}},
}

var roadmaps = []roadmapSeed{
	{
		id: 101, track: 1, slug: "backend-basics",
		title:   both("أساسيات الباك إند", "Backend basics"),
		summary: both("ابدأ من طلب HTTP حتى قاعدة بيانات صغيرة.", "From an HTTP request to a small database."),
		stages: []stageSeed{
			{title: both("الأساسيات", "The basics"), topics: []topicSeed{
				{11, "http", both("طلبات HTTP", "HTTP requests"), en("Read a request and send the right status code."), 90, "https://developer.mozilla.org/en-US/docs/Web/HTTP"},
				{13, "git", both("الفروع", "Branches"), en("Work on a branch and open a pull request."), 60, "https://git-scm.com/book/en/v2"},
			}},
			{title: both("البيانات", "Data"), topics: []topicSeed{
				{12, "sql-select", both("استعلام SELECT", "SELECT queries"), en("Filter, sort and join two tables."), 120, "https://www.postgresql.org/docs/current/tutorial-select.html"},
			}},
		},
	},
	{
		id: 102, track: 2, slug: "frontend-basics",
		title:   both("أساسيات الفرونت إند", "Frontend basics"),
		summary: both("ابنِ صفحة واضحة وتفاعلية.", "Build a clear, interactive page."),
		stages: []stageSeed{
			{title: both("الصفحة", "The page"), topics: []topicSeed{
				{21, "layout", both("التخطيط", "Layout"), en("Lay out a page with flexbox and grid."), 90, "https://developer.mozilla.org/en-US/docs/Learn/CSS/CSS_layout"},
			}},
			{title: both("التفاعل", "Interaction"), topics: []topicSeed{
				{22, "dom-events", both("أحداث الـ DOM", "DOM events"), en("React to a click and update the page."), 90, "https://developer.mozilla.org/en-US/docs/Web/API/Document_Object_Model"},
				{23, "a11y", both("إتاحة الوصول", "Accessibility"), en("Make the page usable with a keyboard."), 60, "https://www.w3.org/WAI/fundamentals/accessibility-intro/"},
			}},
		},
	},
	{
		id: 103, track: 3, slug: "mobile-basics",
		title:   both("أساسيات الموبايل", "Mobile basics"),
		summary: both("شاشة واحدة بحالاتها الثلاث.", "One screen with its three states."),
		stages: []stageSeed{
			{title: both("الشاشات", "Screens"), topics: []topicSeed{
				{31, "screens", both("الشاشة والقوائم", "Screens and lists"), en("Build a screen with a scrollable list."), 120, "https://reactnative.dev/docs/tutorial"},
				{32, "states", both("حالات التحميل والخطأ", "Loading and error states"), en("Show loading, empty and error states."), 90, "https://reactnative.dev/docs/state"},
			}},
		},
	},
}

// rubricSeed is one published rubric with its criteria.
type rubricSeed struct {
	id       int
	slug     string
	title    domain.LocalizedText
	criteria []domain.Criterion
}

// rubricID is the seeded published rubric; criteria score 0..3.
func rubricSeedData() rubricSeed {
	levels := func(descriptions [4]string) []domain.Level {
		out := make([]domain.Level, 0, len(descriptions))
		for score, text := range descriptions {
			out = append(out, domain.Level{Score: score, Description: both("", text)})
		}
		return out
	}
	return rubricSeed{
		id:    201,
		slug:  "backend-api-design",
		title: both("تصميم واجهة برمجية", "API design"),
		criteria: []domain.Criterion{
			{
				Key:     "endpoints",
				Label:   both("تصميم المسارات", "Endpoint design"),
				SkillID: seedID(11),
				Weight:  3,
				Levels: levels([4]string{
					"Missing the required endpoints.",
					"Some endpoints exist but the shapes are unclear.",
					"Every endpoint is present with a sensible shape.",
					"Every endpoint is present, consistent and documented.",
				}),
			},
			{
				Key:     "errors",
				Label:   both("معالجة الأخطاء", "Error handling"),
				SkillID: seedID(12),
				Weight:  2,
				Levels: levels([4]string{
					"Errors are ignored.",
					"Some errors return a generic failure.",
					"Errors return a clear status and message.",
					"Every error has a stable code and a helpful message.",
				}),
			},
		},
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := obs.NewLogger(cfg.LogLevel, "seed")
	if cfg.Env == "production" && os.Getenv("NEX_SEED_ALLOW_PRODUCTION") != "true" {
		return fmt.Errorf("refusing to seed NEX_ENV=production (set NEX_SEED_ALLOW_PRODUCTION=true to override)")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, db.Options{
		URL:         cfg.DatabaseURL,
		MaxConns:    2,
		LockTimeout: cfg.DBLockTO,
		AppName:     "nex-seed",
	})
	if err != nil {
		return err
	}
	defer pool.Close()

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := seedTracks(ctx, tx); err != nil {
		return err
	}
	if err := seedSkills(ctx, tx); err != nil {
		return err
	}
	if err := seedRoles(ctx, tx); err != nil {
		return err
	}
	if err := seedRoadmaps(ctx, tx); err != nil {
		return err
	}
	if err := seedRubric(ctx, tx); err != nil {
		return err
	}
	if err := seedSimulations(ctx, tx); err != nil {
		return err
	}
	if err := seedMissionRubrics(ctx, tx); err != nil {
		return err
	}
	if err := seedMissions(ctx, tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	log.Info("catalog seed applied", "tracks", len(tracks), "skills", len(skills), "roles", len(roles),
		"roadmaps", len(roadmaps), "rubrics", 1+len(missions), "missions", len(missions))
	return nil
}

func seedTracks(ctx context.Context, tx pgx.Tx) error {
	for _, t := range tracks {
		_, err := tx.Exec(ctx, `
INSERT INTO catalog.tracks (id, slug, name, family, status, position)
VALUES ($1, $2, $3::jsonb, $4, 'published', $5)
ON CONFLICT DO NOTHING`,
			seedID(t.id), t.slug, mustJSON(t.name), t.family, t.position)
		if err != nil {
			return fmt.Errorf("track %s: %w", t.slug, err)
		}
	}
	return nil
}

func seedSkills(ctx context.Context, tx pgx.Tx) error {
	for _, s := range skills {
		_, err := tx.Exec(ctx, `
INSERT INTO catalog.skills (id, track_id, slug, name, description)
VALUES ($1, $2, $3, $4::jsonb, $5::jsonb)
ON CONFLICT DO NOTHING`,
			seedID(s.id), seedID(s.track), s.slug, mustJSON(s.name), mustJSON(s.description))
		if err != nil {
			return fmt.Errorf("skill %s: %w", s.slug, err)
		}
	}
	return nil
}

func seedRoles(ctx context.Context, tx pgx.Tx) error {
	for _, r := range roles {
		_, err := tx.Exec(ctx, `
INSERT INTO catalog.job_roles (id, track_id, slug, name, level)
VALUES ($1, $2, $3, $4::jsonb, $5)
ON CONFLICT DO NOTHING`,
			seedID(r.id), seedID(r.track), r.slug, mustJSON(r.name), r.level)
		if err != nil {
			return fmt.Errorf("role %s: %w", r.slug, err)
		}
		for _, s := range r.skills {
			_, err := tx.Exec(ctx, `
INSERT INTO catalog.role_skills (role_id, skill_id, required_level, weight)
VALUES ($1, $2, $3, $4)
ON CONFLICT DO NOTHING`,
				seedID(r.id), seedID(s.skill), s.level, s.weight)
			if err != nil {
				return fmt.Errorf("role %s skill %d: %w", r.slug, s.skill, err)
			}
		}
	}
	return nil
}

func seedRoadmaps(ctx context.Context, tx pgx.Tx) error {
	now := time.Now().UTC()
	publishedAt := now.Add(-24 * time.Hour)
	expires := domain.ReviewExpiry(publishedAt)
	mentor := seedID(mentorID)
	for _, rm := range roadmaps {
		stages, snapshot := buildStages(rm)
		_, err := tx.Exec(ctx, `
INSERT INTO catalog.roadmaps (
  id, track_id, slug, title, summary, status, current_version,
  reviewed_by, reviewed_at, review_expires_at, advisor_meta, version
) VALUES (
  $1, $2, $3, $4::jsonb, $5::jsonb, 'published', 1,
  $6, $7, $8, '{}'::jsonb, 1
)
ON CONFLICT DO NOTHING`,
			seedID(rm.id), seedID(rm.track), rm.slug, mustJSON(rm.title), mustJSON(rm.summary),
			mentor, publishedAt, expires)
		if err != nil {
			return fmt.Errorf("roadmap %s: %w", rm.slug, err)
		}
		if err := seedStages(ctx, tx, seedID(rm.id), stages); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
INSERT INTO catalog.roadmap_versions (roadmap_id, version, snapshot, published_at, published_by)
VALUES ($1, 1, $2::jsonb, $3, $4)
ON CONFLICT DO NOTHING`,
			seedID(rm.id), mustJSON(snapshot), publishedAt, mentor)
		if err != nil {
			return fmt.Errorf("roadmap %s snapshot: %w", rm.slug, err)
		}
	}
	return nil
}

// buildStages renders the seeded stages with their stable topic and stage ids.
func buildStages(rm roadmapSeed) ([]domain.Stage, domain.Snapshot) {
	stages := make([]domain.Stage, 0, len(rm.stages))
	for si, stage := range rm.stages {
		out := domain.Stage{
			ID:       seedID(rm.id*10 + si + 1),
			Position: si + 1,
			Title:    stage.title,
			Topics:   make([]domain.Topic, 0, len(stage.topics)),
		}
		for ti, topic := range stage.topics {
			minutes := topic.minutes
			out.Topics = append(out.Topics, domain.Topic{
				ID:         seedID(rm.id*100 + (si+1)*10 + ti + 1),
				Position:   ti + 1,
				Title:      topic.title,
				Outcome:    topic.outcome,
				EstMinutes: &minutes,
				SkillIDs:   []uuid.UUID{seedID(topic.skill)},
				Resources: []domain.Resource{{
					Title: both("مرجع", "Reference"),
					URL:   topic.resource,
				}},
			})
		}
		stages = append(stages, out)
	}
	return stages, domain.Snapshot{Title: rm.title, Summary: rm.summary, Stages: stages}
}

func seedStages(ctx context.Context, tx pgx.Tx, roadmapID uuid.UUID, stages []domain.Stage) error {
	for _, stage := range stages {
		_, err := tx.Exec(ctx, `
INSERT INTO catalog.roadmap_stages (id, roadmap_id, position, title)
VALUES ($1, $2, $3, $4::jsonb)
ON CONFLICT DO NOTHING`,
			stage.ID, roadmapID, stage.Position, mustJSON(stage.Title))
		if err != nil {
			return fmt.Errorf("stage %s: %w", stage.ID, err)
		}
		for _, topic := range stage.Topics {
			var minutes *int
			if topic.EstMinutes != nil {
				minutes = topic.EstMinutes
			}
			_, err := tx.Exec(ctx, `
INSERT INTO catalog.roadmap_topics (
  id, stage_id, position, title, description, resources, outcome, est_minutes, skill_ids
) VALUES ($1, $2, $3, $4::jsonb, $5::jsonb, $6::jsonb, $7::jsonb, $8, $9)
ON CONFLICT DO NOTHING`,
				topic.ID, stage.ID, topic.Position, mustJSON(topic.Title), mustJSON(topic.Description),
				mustJSON(topic.Resources), mustJSON(topic.Outcome), minutes, topic.SkillIDs)
			if err != nil {
				return fmt.Errorf("topic %s: %w", topic.ID, err)
			}
		}
	}
	return nil
}

func seedRubric(ctx context.Context, tx pgx.Tx) error {
	rubric := rubricSeedData()
	_, err := tx.Exec(ctx, `
INSERT INTO catalog.rubrics (id, slug, version, title, criteria, status)
VALUES ($1, $2, 1, $3::jsonb, $4::jsonb, 'published')
ON CONFLICT DO NOTHING`,
		seedID(rubric.id), rubric.slug, mustJSON(rubric.title), mustJSON(rubric.criteria))
	if err != nil {
		return fmt.Errorf("rubric %s: %w", rubric.slug, err)
	}
	return nil
}

func mustJSON(v any) string {
	raw, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(raw)
}

func seedSimulations(ctx context.Context, tx pgx.Tx) error {
	type seedSimStep = struct {
		id       int
		position int
		prompt   domain.LocalizedText
		options  []map[string]any
		terminal bool
		next     map[string]int
	}
	type simSeed struct {
		id          int
		slug        string
		track       int
		situation   string
		difficulty  int
		durationMin int
		title       domain.LocalizedText
		summary     domain.LocalizedText
		steps       []seedSimStep
	}
	skills := []int{11, 12, 13}
	seeds := []simSeed{
		{
			200, "backend-incident", 1, "incident", 2, 30,
			both("Backend incident", "Backend incident"),
			both("Handle a small production incident.", "Handle a small production incident."),
			[]seedSimStep{
				{201, 1, both("The API returns 500. What do you check first?", "The API returns 500. What do you check first?"), []map[string]any{
					{"id": "logs", "label": both("Check logs", "Check logs")},
					{"id": "restart", "label": both("Restart service", "Restart service")},
				}, false, map[string]int{"logs": 202, "restart": 203}},
				{202, 2, both("Logs show a DB timeout. Next step?", "Logs show a DB timeout. Next step?"), []map[string]any{
					{"id": "pool", "label": both("Inspect connection pool", "Inspect connection pool")},
					{"id": "scale", "label": both("Scale DB", "Scale DB")},
				}, true, nil},
				{203, 3, both("Restart hides the error. What now?", "Restart hides the error. What now?"), []map[string]any{
					{"id": "logs", "label": both("Check logs before restarting", "Check logs before restarting")},
				}, true, nil},
			},
		},
		{
			210, "sql-debugging", 2, "debugging", 1, 20,
			both("SQL debugging", "SQL debugging"),
			both("Track down a slow query step by step.", "Track down a slow query step by step."),
			[]seedSimStep{
				{211, 1, both("A query is slow in production. First step?", "A query is slow in production. First step?"), []map[string]any{
					{"id": "plan", "label": both("Read the query plan", "Read the query plan")},
					{"id": "index", "label": both("Add an index blindly", "Add an index blindly")},
				}, false, map[string]int{"plan": 212, "index": 213}},
				{212, 2, both("The plan shows a sequential scan. What do you do?", "The plan shows a sequential scan. What do you do?"), []map[string]any{
					{"id": "measure", "label": both("Measure before indexing", "Measure before indexing")},
					{"id": "index", "label": both("Index the filter column", "Index the filter column")},
				}, true, nil},
				{213, 3, both("The index did not help. What now?", "The index did not help. What now?"), []map[string]any{
					{"id": "plan", "label": both("Read the query plan", "Read the query plan")},
				}, true, nil},
			},
		},
		{
			220, "api-code-review", 3, "code_review", 2, 25,
			both("API code review", "API code review"),
			both("Review a pull request for correctness and safety.", "Review a pull request for correctness and safety."),
			[]seedSimStep{
				{221, 1, both("The PR changes authentication middleware. Where do you start?", "The PR changes authentication middleware. Where do you start?"), []map[string]any{
					{"id": "tests", "label": both("Read the tests first", "Read the tests first")},
					{"id": "style", "label": both("Comment on formatting", "Comment on formatting")},
				}, false, map[string]int{"tests": 222, "style": 223}},
				{222, 2, both("A test is skipped with no reason. What do you do?", "A test is skipped with no reason. What do you do?"), []map[string]any{
					{"id": "ask", "label": both("Ask for the reason in the review", "Ask for the reason in the review")},
					{"id": "merge", "label": both("Merge and follow up later", "Merge and follow up later")},
				}, true, nil},
				{223, 3, both("Formatting is fixed. What is left to review?", "Formatting is fixed. What is left to review?"), []map[string]any{
					{"id": "logic", "label": both("Review the auth logic", "Review the auth logic")},
				}, true, nil},
			},
		},
	}
	for i, sd := range seeds {
		simID := seedID(sd.id)
		skillID := seedID(skills[i])
		skillIDs := []uuid.UUID{seedID(skills[(i+1)%len(skills)]), seedID(skills[(i+2)%len(skills)])}
		_, err := tx.Exec(ctx, `
INSERT INTO sim.simulations (id, slug, track_id, title, summary, status, version, situation, difficulty, duration_min, skill_ids)
VALUES ($1, $2, $3, $4::jsonb, $5::jsonb, 'published', 1, $6, $7, $8, $9)
ON CONFLICT DO NOTHING`,
			simID, sd.slug, seedID(sd.track), mustJSON(sd.title), mustJSON(sd.summary),
			sd.situation, sd.difficulty, sd.durationMin, skillIDs)
		if err != nil {
			return fmt.Errorf("simulation %s: %w", sd.slug, err)
		}
		weights := map[string]float64{skillID.String(): 1.0}
		for _, st := range sd.steps {
			nextIDs := map[string]string{}
			for choice, nextSeedID := range st.next {
				nextIDs[choice] = seedID(nextSeedID).String()
			}
			_, err := tx.Exec(ctx, `
INSERT INTO sim.simulation_steps (id, simulation_id, position, prompt, options, skill_weights, terminal, next)
VALUES ($1, $2, $3, $4::jsonb, $5::jsonb, $6::jsonb, $7, $8::jsonb)
ON CONFLICT DO NOTHING`,
				seedID(st.id), simID, st.position, mustJSON(st.prompt), mustJSON(st.options),
				mustJSON(weights), st.terminal, mustJSON(nextIDs))
			if err != nil {
				return fmt.Errorf("step %d: %w", st.id, err)
			}
		}
	}
	return nil
}
