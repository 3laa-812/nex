package app

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/catalog/domain"
	"github.com/3laa-812/nex/backend/internal/platform/cache"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/httpx"
)

// PublicCacheTTL is how long a public read may be served from memory. Publish
// invalidates the roadmap entries in M3-T3; until then the TTL bounds staleness
// to one minute.
const PublicCacheTTL = 60 * time.Second

// cacheJitter spreads expiry so entries loaded together do not all expire
// together.
const cacheJitter = 10 * time.Second

// maxCacheEntries bounds each cache, so a long tail of cursors cannot grow it.
const maxCacheEntries = 1024

// Page is one keyset page of items.
type Page[T any] struct {
	Items []T
	// NextCursor is the slug of the last item when another page exists.
	NextCursor *string
}

// PageQuery is a keyset page request.
type PageQuery struct {
	// Cursor is the opaque cursor from the previous page, or empty.
	Cursor string
	// Limit is the requested page size. Zero uses the API default.
	Limit int
	// TrackID narrows the page to one track when set.
	TrackID *uuid.UUID
}

// cursorKey is the decoded keyset position: the last slug of the page.
type cursorKey struct {
	Slug string `json:"slug"`
}

// Deps is everything New needs. The admin dependencies may be nil when only
// the public reads are mounted.
type Deps struct {
	Tx       db.TxRunner
	Tracks   TracksReader
	Skills   SkillsReader
	Roles    RolesReader
	Roadmaps RoadmapsReader

	// Admin CMS (M3-T3).
	AdminRoadmaps RoadmapsAdmin
	Rubrics       RubricsReader
	RubricWriter  RubricsWriter
	Events        EventAppender
	Reviewers     ReviewerDirectory
	Clock         Clock
	IDs           IDGenerator
}

// Service holds the catalog use cases.
type Service struct {
	advisor  AdvisorRoadmaps
	tx       db.TxRunner
	tracks   TracksReader
	skills   SkillsReader
	roles    RolesReader
	roadmaps RoadmapsReader

	adminRoadmaps RoadmapsAdmin
	rubrics       RubricsReader
	rubricWriter  RubricsWriter
	events        EventAppender
	reviewers     ReviewerDirectory
	clock         Clock
	ids           IDGenerator

	// summariesEpoch advances on publish. The roadmap list key includes it, so
	// a publish makes every cached summary page unreachable at once.
	summariesEpoch atomic.Uint64

	tracksCache    *cache.Cache[[]domain.Track]
	skillsCache    *cache.Cache[[]domain.Skill]
	rolesCache     *cache.Cache[[]domain.JobRole]
	summariesCache *cache.Cache[[]domain.PublishedSummary]
	snapshotCache  *cache.Cache[domain.Published]
}

// New builds the service and its caches.
func New(deps Deps) *Service {
	opts := cache.Options{
		LocalOptions: cache.LocalOptions{
			TTL:        PublicCacheTTL,
			Jitter:     cacheJitter,
			MaxEntries: maxCacheEntries,
			Shards:     16,
		},
		LoadTimeout: 3 * time.Second,
	}
	advisor, _ := deps.Roadmaps.(AdvisorRoadmaps)
	return &Service{
		advisor:        advisor,
		tx:             deps.Tx,
		tracks:         deps.Tracks,
		skills:         deps.Skills,
		roles:          deps.Roles,
		roadmaps:       deps.Roadmaps,
		adminRoadmaps:  deps.AdminRoadmaps,
		rubrics:        deps.Rubrics,
		rubricWriter:   deps.RubricWriter,
		events:         deps.Events,
		reviewers:      deps.Reviewers,
		clock:          deps.Clock,
		ids:            deps.IDs,
		tracksCache:    cache.NewCache[[]domain.Track](opts),
		skillsCache:    cache.NewCache[[]domain.Skill](opts),
		rolesCache:     cache.NewCache[[]domain.JobRole](opts),
		summariesCache: cache.NewCache[[]domain.PublishedSummary](opts),
		snapshotCache:  cache.NewCache[domain.Published](opts),
	}
}

// Tracks returns every published track in author order.
func (s *Service) Tracks(ctx context.Context) ([]domain.Track, error) {
	out, err := s.tracksCache.Get(ctx, "tracks", func(ctx context.Context) ([]domain.Track, error) {
		var rows []domain.Track
		err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
			var err error
			rows, err = s.tracks.ListPublished(ctx, tx)
			return err
		})
		return rows, err
	})
	return out, Translate(err)
}

// Skills returns one page of skills, optionally narrowed to a track.
func (s *Service) Skills(ctx context.Context, q PageQuery) (Page[domain.Skill], error) {
	return readPage(ctx, s.skillsCache, "skills", q, s.tx, s.skills.List, func(it domain.Skill) string { return it.Slug })
}

// JobRoles returns one page of job roles with their role skills.
func (s *Service) JobRoles(ctx context.Context, q PageQuery) (Page[domain.JobRole], error) {
	return readPage(ctx, s.rolesCache, "roles", q, s.tx, s.roles.List, func(it domain.JobRole) string { return it.Slug })
}

// JobRole returns one job role with its skills.
func (s *Service) JobRole(ctx context.Context, id uuid.UUID) (domain.JobRole, error) {
	var out domain.JobRole
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		r, e := s.roles.Get(ctx, tx, id)
		if e != nil {
			return e
		}
		out = r
		return nil
	})
	if err != nil {
		return domain.JobRole{}, err
	}
	return out, nil
}

// Skill returns one skill by id.
func (s *Service) Skill(ctx context.Context, id uuid.UUID) (domain.Skill, error) {
	var out domain.Skill
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		sk, err := s.skills.Get(ctx, tx, id)
		if err != nil {
			return err
		}
		out = sk
		return nil
	})
	if err != nil {
		return domain.Skill{}, err
	}
	return out, nil
}

// Roadmaps returns one page of published roadmap summaries.
func (s *Service) Roadmaps(ctx context.Context, q PageQuery) (Page[domain.PublishedSummary], error) {
	prefix := fmt.Sprintf("roadmaps:%d", s.summariesEpoch.Load())
	return readPage(ctx, s.summariesCache, prefix, q, s.tx, s.roadmaps.ListPublished, func(it domain.PublishedSummary) string { return it.Slug })
}

// snapshotKey is the cache key of one published snapshot.
func snapshotKey(id uuid.UUID) string { return "snapshot:" + id.String() }

// invalidateRoadmap drops the cached snapshot of a roadmap and starts a new
// key space for the summary pages. Called after a publish commits.
func (s *Service) invalidateRoadmap(id uuid.UUID) {
	s.snapshotCache.Local().Delete(snapshotKey(id))
	s.summariesEpoch.Add(1)
}

// Roadmap returns one published snapshot. A new publish changes the version,
// which changes the ETag the handler sends.
func (s *Service) Roadmap(ctx context.Context, id uuid.UUID) (domain.Published, error) {
	out, err := s.snapshotCache.Get(ctx, snapshotKey(id), func(ctx context.Context) (domain.Published, error) {
		var snap domain.Published
		err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
			var err error
			snap, err = s.roadmaps.GetPublished(ctx, tx, id)
			return err
		})
		return snap, err
	})
	return out, Translate(err)
}

// listFunc reads one page from a repository inside the caller's transaction.
type listFunc[T any] func(ctx context.Context, tx db.Tx, trackID *uuid.UUID, afterSlug *string, limit int32) ([]T, error)

// readPage loads one keyset page through the cache, asks for one row more than
// the page size, and returns the cursor of the last item of a full page.
func readPage[T any](
	ctx context.Context,
	c *cache.Cache[[]T],
	prefix string,
	q PageQuery,
	runner db.TxRunner,
	list listFunc[T],
	slugOf func(T) string,
) (Page[T], error) {
	var key cursorKey
	if err := httpx.DecodeCursor(q.Cursor, &key); err != nil {
		return Page[T]{}, err
	}
	limit := httpx.NormalizeLimit(q.Limit)
	cacheKey := fmt.Sprintf("%s:%s:%s:%d", prefix, trackKey(q.TrackID), key.Slug, limit)

	rows, err := c.Get(ctx, cacheKey, func(ctx context.Context) ([]T, error) {
		var out []T
		after := key.Slug
		err := runner.Run(ctx, func(ctx context.Context, tx db.Tx) error {
			var err error
			out, err = list(ctx, tx, q.TrackID, &after, int32(limit+1)) //nolint:gosec // limit is bounded by NormalizeLimit
			return err
		})
		return out, err
	})
	if err != nil {
		return Page[T]{}, Translate(err)
	}
	page := Page[T]{Items: rows}
	if len(rows) > limit {
		page.Items = rows[:limit]
		cursor, err := httpx.EncodeCursor(cursorKey{Slug: slugOf(page.Items[len(page.Items)-1])})
		if err != nil {
			return Page[T]{}, Translate(err)
		}
		page.NextCursor = &cursor
	}
	return page, nil
}

func trackKey(id *uuid.UUID) string {
	if id == nil {
		return "-"
	}
	return id.String()
}

// AdvisorCandidates returns published roadmaps with the metadata the advisor
// needs. It reads through the same repository as the public roadmap endpoints.
func (s *Service) AdvisorCandidates(ctx context.Context) ([]domain.AdvisorCandidate, error) {
	if s.advisor == nil {
		return []domain.AdvisorCandidate{}, nil
	}
	var out []domain.AdvisorCandidate
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		out, err = s.advisor.ListAdvisorRoadmaps(ctx, tx)
		return err
	})
	if err != nil {
		return nil, Translate(err)
	}
	return out, nil
}
