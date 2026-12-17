package main

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	catalogdomain "github.com/3laa-812/nex/backend/internal/modules/catalog/domain"
	missiondomain "github.com/3laa-812/nex/backend/internal/modules/mission/domain"
)

// missionSeed is one pilot mission. The rubric id refers to a rubric seeded
// alongside it (mission rubrics live in the mission set, the shared rubric
// 201 stays the catalog default).
type missionSeed struct {
	id           int
	track        int
	slug         string
	title        catalogdomain.LocalizedText
	brief        catalogdomain.LocalizedText
	kind         missiondomain.Kind
	teamMin      int
	teamMax      int
	difficulty   int
	estHours     int
	skillIDs     []int
	rubric       rubricSeed
	deliverables []missiondomain.Deliverable
}

// uuidArray converts seeded skill ids to the uuid array the missions column
// takes.
func uuidArray(ids []int) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		out = append(out, seedID(id))
	}
	return out
}

// pilotRubrics are the rubrics the mission set ships with, scored 0..3 like
// the catalog rubric.
func pilotRubrics() []rubricSeed {
	levels := func(descriptions [4]string) []catalogdomain.Level {
		out := make([]catalogdomain.Level, 0, len(descriptions))
		for score, text := range descriptions {
			out = append(out, catalogdomain.Level{Score: score, Description: both("", text)})
		}
		return out
	}
	return []rubricSeed{
		{
			id: 210, slug: "rest-endpoint-quality",
			title: both("جودة نقطة النهاية", "Endpoint quality"),
			criteria: []catalogdomain.Criterion{
				{
					Key: "shape", Label: both("شكل الاستجابة", "Response shape"), SkillID: seedID(11), Weight: 3,
					Levels: levels([4]string{
						"The endpoint does not answer the request.",
						"The endpoint answers with an unclear shape.",
						"The endpoint answers with the required fields.",
						"The shape is consistent, documented and edge cases are covered.",
					}),
				},
				{
					Key: "data", Label: both("البيانات", "Data handling"), SkillID: seedID(12), Weight: 2,
					Levels: levels([4]string{
						"No storage is involved.",
						"Data is stored with no queries.",
						"Queries read and write the required data.",
						"Queries are indexed, paginated and never select more than needed.",
					}),
				},
			},
		},
		{
			id: 211, slug: "ui-clarity",
			title: both("وضوح الواجهة", "UI clarity"),
			criteria: []catalogdomain.Criterion{
				{
					Key: "layout", Label: both("التخطيط", "Layout"), SkillID: seedID(21), Weight: 3,
					Levels: levels([4]string{
						"The layout is broken on a small screen.",
						"The layout works only on one screen size.",
						"The layout is clear on phone and desktop.",
						"The layout is responsive, consistent and matches the design.",
					}),
				},
				{
					Key: "a11y", Label: both("إتاحة الوصول", "Accessibility"), SkillID: seedID(23), Weight: 2,
					Levels: levels([4]string{
						"The page cannot be used with a keyboard.",
						"Some controls are unreachable.",
						"Every control is reachable and labelled.",
						"Contrast, labels and focus order are all correct.",
					}),
				},
			},
		},
		{
			id: 212, slug: "mobile-ux",
			title: both("تجربة الموبايل", "Mobile experience"),
			criteria: []catalogdomain.Criterion{
				{
					Key: "states", Label: both("حالات الشاشة", "Screen states"), SkillID: seedID(32), Weight: 3,
					Levels: levels([4]string{
						"Only the happy path exists.",
						"Loading is shown but errors are silent.",
						"Loading, empty and error states are all shown.",
						"Every state is handled and recovery is one tap away.",
					}),
				},
				{
					Key: "layout", Label: both("التخطيط", "Layout"), SkillID: seedID(31), Weight: 2,
					Levels: levels([4]string{
						"Content is cut off on a phone.",
						"Lists scroll but safe areas are ignored.",
						"Layouts respect safe areas and scroll correctly.",
						"The screen feels native at every size.",
					}),
				},
			},
		},
		{
			id: 213, slug: "data-analysis",
			title: both("تحليل البيانات", "Data analysis"),
			criteria: []catalogdomain.Criterion{
				{
					Key: "cleaning", Label: both("التنظيف", "Cleaning"), SkillID: seedID(42), Weight: 3,
					Levels: levels([4]string{
						"The analysis runs on raw data.",
						"Some values were cleaned, the method is not stated.",
						"Missing values and duplicates are handled and noted.",
						"Every cleaning step is documented and reproducible.",
					}),
				},
				{
					Key: "code", Label: both("الكود", "The script"), SkillID: seedID(41), Weight: 2,
					Levels: levels([4]string{
						"The script does not run.",
						"The script runs but is one long block.",
						"The script is structured in functions.",
						"The script is modular, typed and readable.",
					}),
				},
			},
		},
		{
			id: 214, slug: "deployment-basics",
			title: both("أساسيات النشر", "Deployment basics"),
			criteria: []catalogdomain.Criterion{
				{
					Key: "container", Label: both("الحاوية", "Container"), SkillID: seedID(52), Weight: 3,
					Levels: levels([4]string{
						"There is no container.",
						"The image builds but runs nothing useful.",
						"The image runs the service on the right port.",
						"The image is small, pinned and health-checked.",
					}),
				},
				{
					Key: "ops", Label: both("التشغيل", "Operations"), SkillID: seedID(51), Weight: 2,
					Levels: levels([4]string{
						"The service cannot start.",
						"The service starts with manual steps.",
						"The service starts and logs its failures.",
						"Permissions, processes and logs are all correct.",
					}),
				},
			},
		},
	}
}

// missions are the pilot mission set (M6-T6): five published missions across
// the software tracks, a mix of individual and team, repo and file
// deliverables, each with its own published rubric.
var missions = []missionSeed{
	{
		id: 301, track: 1, slug: "small-rest-api", kind: missiondomain.KindIndividual,
		title:   both("واجهة برمجية صغيرة", "A small REST API"),
		brief:   both("ابنِ واجهة برمجية صغيرة بقراءة وكتابة بيانات.", "Build a small API that reads and writes data."),
		teamMin: 1, teamMax: 1, difficulty: 1, estHours: 8,
		skillIDs: []int{11, 12}, rubric: pilotRubrics()[0],
		deliverables: []missiondomain.Deliverable{
			{Key: "repo", Type: missiondomain.DeliverableRepo, Required: true},
			{Key: "notes", Type: missiondomain.DeliverableFile, Required: false},
		},
	},
	{
		id: 302, track: 1, slug: "team-schedule-board", kind: missiondomain.KindTeam,
		title:   both("لوحة جدولة جماعية", "Team schedule board"),
		brief:   both("افرقوا العمل: واجهة، واجهة برمجية وقاعدة بيانات.", "Split the work: UI, API and database."),
		teamMin: 2, teamMax: 4, difficulty: 2, estHours: 16,
		skillIDs: []int{11, 12, 22}, rubric: pilotRubrics()[0],
		deliverables: []missiondomain.Deliverable{
			{Key: "repo", Type: missiondomain.DeliverableRepo, Required: true},
			{Key: "demo", Type: missiondomain.DeliverableDemo, Required: true},
		},
	},
	{
		id: 303, track: 2, slug: "landing-page", kind: missiondomain.KindIndividual,
		title:   both("صفحة هبوط واضحة", "A clear landing page"),
		brief:   both("صفحة واحدة تشرح المنتج وتعمل على الموبايل.", "One page that explains the product and works on a phone."),
		teamMin: 1, teamMax: 1, difficulty: 1, estHours: 6,
		skillIDs: []int{21, 23}, rubric: pilotRubrics()[1],
		deliverables: []missiondomain.Deliverable{
			{Key: "repo", Type: missiondomain.DeliverableRepo, Required: true},
		},
	},
	{
		id: 304, track: 3, slug: "todo-app-states", kind: missiondomain.KindIndividual,
		title:   both("تطبيق مهام بحالاته", "A todo app with its states"),
		brief:   both("شاشة مهام مع حالات التحميل والفراغ والخطأ.", "A todo screen with loading, empty and error states."),
		teamMin: 1, teamMax: 1, difficulty: 1, estHours: 8,
		skillIDs: []int{31, 32}, rubric: pilotRubrics()[2],
		deliverables: []missiondomain.Deliverable{
			{Key: "repo", Type: missiondomain.DeliverableRepo, Required: true},
			{Key: "demo", Type: missiondomain.DeliverableDemo, Required: true},
		},
	},
	{
		id: 305, track: 4, slug: "clean-a-dataset", kind: missiondomain.KindIndividual,
		title:   both("نظّف مجموعة بيانات", "Clean a dataset"),
		brief:   both("نظّف بيانات حقيقية واستخرج ثلاثة ملاحظات.", "Clean a real dataset and report three findings."),
		teamMin: 1, teamMax: 1, difficulty: 2, estHours: 10,
		skillIDs: []int{41, 42}, rubric: pilotRubrics()[3],
		deliverables: []missiondomain.Deliverable{
			{Key: "notebook", Type: missiondomain.DeliverableFile, Required: true},
			{Key: "report", Type: missiondomain.DeliverableDocument, Required: true},
		},
	},
	{
		id: 306, track: 5, slug: "dockerize-a-service", kind: missiondomain.KindTeam,
		title:   both("احوِوا خدمة", "Dockerize a service"),
		brief:   both("غلّفوا خدمة موجودة في حاوية صغيرة وصحّحوها.", "Wrap an existing service in a small, correct container."),
		teamMin: 2, teamMax: 3, difficulty: 2, estHours: 12,
		skillIDs: []int{51, 52}, rubric: pilotRubrics()[4],
		deliverables: []missiondomain.Deliverable{
			{Key: "repo", Type: missiondomain.DeliverableRepo, Required: true},
		},
	},
}

func seedMissionRubrics(ctx context.Context, tx pgx.Tx) error {
	for _, r := range pilotRubrics() {
		_, err := tx.Exec(ctx, `
INSERT INTO catalog.rubrics (id, slug, version, title, criteria, status)
VALUES ($1, $2, 1, $3::jsonb, $4::jsonb, 'published')
ON CONFLICT DO NOTHING`,
			seedID(r.id), r.slug, mustJSON(r.title), mustJSON(r.criteria))
		if err != nil {
			return fmt.Errorf("mission rubric %s: %w", r.slug, err)
		}
	}
	return nil
}

func seedMissions(ctx context.Context, tx pgx.Tx) error {
	for _, m := range missions {
		_, err := tx.Exec(ctx, `
INSERT INTO mission.missions (
  id, slug, track_id, title, brief, kind, team_min, team_max, difficulty,
  est_hours, skill_ids, rubric_id, deliverables, source, status, version
) VALUES (
  $1, $2, $3, $4::jsonb, $5::jsonb, $6, $7, $8, $9, $10, $11, $12, $13::jsonb,
  'internal', 'published', 1
)
ON CONFLICT (slug) DO NOTHING`,
			seedID(m.id), m.slug, seedID(m.track), mustJSON(m.title), mustJSON(m.brief),
			string(m.kind), m.teamMin, m.teamMax, m.difficulty, m.estHours,
			uuidArray(m.skillIDs), seedID(m.rubric.id), mustJSON(m.deliverables))
		if err != nil {
			return fmt.Errorf("mission %s: %w", m.slug, err)
		}
	}
	return nil
}
