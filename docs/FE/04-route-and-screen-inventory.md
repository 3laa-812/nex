# 04 — Route and screen inventory

This is the page-level coverage checklist. Paths below are proposed localized paths unless marked current. Use the repository's route conventions and locale-aware navigation.

## Public

| Route | Screen | State |
|---|---|---|
| `/[locale]` | Landing | Existing page; refine only if product scope requires |
| `/[locale]/design-system` | Design-system reference | Existing reference route |
| `/[locale]/sign-in` | Sign in | Existing shell; form/provider flow missing |
| `/[locale]/privacy` | Privacy and data use | Planned |
| `/[locale]/terms` | Terms | Planned |

## Shared authenticated

| Route | Screen |
|---|---|
| `/[locale]/onboarding` | Role/profile/track/target-role setup |
| `/[locale]/settings/profile` | Personal and academic profile |
| `/[locale]/settings/account` | Account/security/session settings |
| `/[locale]/notifications` | In-app notifications (requires notification contract) |

## Student

| Route | Screen |
|---|---|
| `/[locale]/home` | Student dashboard |
| `/[locale]/learn` | Roadmap list / selected roadmap |
| `/[locale]/learn/[roadmapId]` | Roadmap detail and stage/topic progression |
| `/[locale]/learn/[roadmapId]/topics/[topicId]` | Topic detail/resource and progress |
| `/[locale]/simulations` | Simulation catalogue |
| `/[locale]/simulations/[simulationId]` | Simulation introduction |
| `/[locale]/simulations/[simulationId]/run` | Interactive run |
| `/[locale]/simulations/runs/[runId]/result` | Results and reflection |
| `/[locale]/career-fit` | Career fit / skill gap |
| `/[locale]/missions` | Mission catalogue |
| `/[locale]/missions/[missionId]` | Mission detail |
| `/[locale]/missions/[missionId]/workspace` | Enrollment/team/workspace |
| `/[locale]/submissions/[submissionId]` | Submission status, artifacts, process log and feedback |
| `/[locale]/evidence` | Private evidence profile |
| `/[locale]/mentors` | Mentor discovery |
| `/[locale]/mentors/[mentorId]` | Mentor profile and availability |
| `/[locale]/bookings` | My bookings |
| `/[locale]/bookings/[bookingId]` | Booking brief, notes, actions, feedback |
| `/[locale]/rooms` | Room directory |
| `/[locale]/rooms/[roomId]` | Study/focus room |

## Mentor / reviewer

| Route | Screen |
|---|---|
| `/[locale]/mentor` | Mentor dashboard |
| `/[locale]/mentor/availability` | Weekly availability and time off |
| `/[locale]/mentor/bookings` | Booking calendar/list |
| `/[locale]/mentor/bookings/[bookingId]` | Session workspace |
| `/[locale]/reviewer/queue` | Assigned review queue |
| `/[locale]/reviewer/submissions/[submissionId]` | Rubric review workspace |
| `/[locale]/reviewer/settings` | Reviewer capacity/settings |

## Admin

| Route | Screen |
|---|---|
| `/[locale]/admin` | Operations overview |
| `/[locale]/admin/mentor-applications` | Mentor application queue |
| `/[locale]/admin/tracks` | Track catalogue |
| `/[locale]/admin/skills` | Skills catalogue |
| `/[locale]/admin/roles` | Job roles and skill requirements |
| `/[locale]/admin/roadmaps` | Roadmap list |
| `/[locale]/admin/roadmaps/new` | Roadmap builder |
| `/[locale]/admin/roadmaps/[id]` | Roadmap editor/review/publish |
| `/[locale]/admin/rubrics` | Rubric list |
| `/[locale]/admin/rubrics/[id]` | Rubric editor |
| `/[locale]/admin/missions` | Mission operations |
| `/[locale]/admin/missions/[id]` | Mission editor and rubric binding |
| `/[locale]/admin/reviews` | Verification operations |
| `/[locale]/admin/flags` | Roadmap feedback/quality flags |

## Screen implementation template

Every page must specify:
1. User goal and permission.
2. Entry points and exit/navigation.
3. Data dependencies and query keys.
4. Main layout and responsive behavior.
5. Primary and secondary actions.
6. Loading, empty, error, forbidden, stale and success states.
7. Validation and destructive-action confirmation.
8. Analytics events (privacy-safe).
9. Arabic/English copy and RTL details.
10. Unit/integration/E2E acceptance tests.

Do not build all listed routes as static shells. Build complete vertical slices and expose routes only when their workflow can be completed.
