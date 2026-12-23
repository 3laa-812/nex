# 01 — Product scope and decisions

## 1. Product definition

NEX is a Career Proof Network for university students and early-career engineers. It helps a learner move through:

**Potential → Practice → Proof → Opportunity**

The primary loop is:

1. Choose a career track and target role.
2. Explore a role-specific roadmap and baseline skill state.
3. Complete a career simulation that reveals decision-making and skill signals.
4. Review a skill-gap report and recommended next steps.
5. Enroll in an individual or team mission.
6. Submit work plus process evidence.
7. Receive a mentor/peer/company review against a published rubric.
8. Build a transparent evidence profile that can be shared with mentors and, later, employers.

Mentoring and study rooms support the loop; they are not substitutes for verified work.

## 2. Audiences and roles

| Audience | Main jobs | Primary workspace |
|---|---|---|
| Student | Learn, simulate, complete missions, submit proof, book mentors, join rooms | Student |
| Mentor | Publish availability, meet students, review submissions, give actionable feedback | Mentor |
| Reviewer | Work assigned review queue and submit rubric-based verdicts | Reviewer |
| Admin/content operator | Approve mentors, curate tracks/roadmaps/rubrics/missions, operate verification | Admin |
| Employer/partner | Consume evidence and later publish requirements/opportunities | Later phase; do not imply a finished employer portal |

A person may hold multiple roles. Route access must be based on server-validated roles/permissions, not on a client-selected role.

## 3. MVP boundary

### Core MVP
- Authentication and profile setup.
- Student dashboard and learning roadmap.
- Skill state and gap report.
- Career simulation and result/reflection.
- Mission discovery, details, enrollment, teams, submission and resubmission.
- Reviewer queue and rubric-based review.
- Evidence profile and share visibility.
- Mentor discovery, availability, booking, session brief, notes, action items, feedback.
- Study/focus rooms with membership and messages.
- Admin content operations and mentor application review.

### Explicitly later / do not silently expand
- Employer hiring marketplace and job applications.
- Paid subscriptions, paid trials, or payment-gated learning.
- Native mobile apps.
- AI-generated clinical/psychometric claims or opaque automated scoring.
- Paid AI APIs or services unless separately approved.
- Unverified “verified” badges, invented endorsements, fabricated skill confidence.

## 4. Product rules

1. **Evidence before claims:** every confidence or verification label must be derived from stored evidence and published rules.
2. **Human review:** mission verification is rubric-based and human-led. Automation may assist operations but cannot invent a verdict.
3. **No shaming:** missed deadlines and failed attempts produce a clear next step.
4. **Process matters:** preserve decisions, attempts, blockers, trade-offs, and reflections where the workflow asks for them.
5. **Arabic-first, bilingual:** Arabic is the default locale, not a later translation.
6. **Privacy by default:** profile visibility is explicit; private student data must never leak into a public profile.
7. **Free MVP:** no paywall or paid integration may be introduced as an implicit dependency.
8. **Role-safe:** a student cannot call reviewer/admin operations by guessing URLs.

## 5. Important product decisions to resolve before implementation

- Whether the student can change target role after starting a roadmap, and how old gap reports are retained.
- Whether simulation completion is mandatory before first mission enrollment or simply recommended.
- Whether peer review is enabled for all missions or only selected rubrics.
- Which profile fields are public by default. Recommendation: private until the student explicitly enables sharing.
- Whether mentor booking holds expire and the exact duration; backend currently models held bookings and expiration.
- Whether room chat is persisted only or also supports presence/typing; MVP should ship persisted chat + presence only if the websocket service is ready.
- Whether a public profile handle is user-chosen or generated; enforce uniqueness and safe reserved names.

## 6. Success measures

Measure product outcomes, not vanity activity:
- onboarding completion;
- baseline simulation completion;
- roadmap progress and meaningful topic completion;
- mission enrollment → submission conversion;
- submission review turnaround;
- revision → verified conversion;
- evidence profile share opt-in;
- mentor booking attendance and action-item completion;
- room session completion and repeat participation.

Every metric needs a clear event definition and privacy policy.
