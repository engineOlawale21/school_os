# SchoolOS Intelligence — Frontend UI/UX Design Specification

**Version:** 1.0  
**Status:** Proposed design specification; requires product/design approval  
**Frontend:** React + TypeScript  
**Related documents:** `docs/PRD.md`, `frontend/DEVELOPMENT.md`, `AGENTS.md`  
**Audience:** Product designers, frontend engineers, QA, school stakeholders

## 1. Purpose and design objectives

SchoolOS serves nursery, primary and secondary schools. Its interfaces must be polished, coherent, accessible, age-appropriate and dependable—not merely visually impressive. High-impact activities (student entry/exit, exams, payments, safeguarding and publication of results) must emphasize accurate state, accountability and recovery from failure.

This specification defines **what the interface should look like and how it should behave**. React architecture, API clients, state management and code-level security belong in `frontend/DEVELOPMENT.md`. Business authorization and data rules remain in the PRD and backend.

Design tenets:
1. Clarity before decoration; accuracy before apparent speed.
2. A calm, modern enterprise SaaS appearance for staff, with friendly age-appropriate student experiences.
3. Role-specific navigation with consistent shared patterns.
4. Visible system state, confirmation and error recovery.
5. Privacy-by-design for children and family data.
6. Low-bandwidth resilience and responsive usability.
7. WCAG 2.2 AA as the accessibility target.

## 2. Users and experience contexts

| User | Primary jobs | UX priorities |
|---|---|---|
| Platform operator | Provision schools, monitor service | Tenant separation, oversight, audit |
| School owner / principal | Review operations, approvals | Decision clarity, drill-down, trustworthy metrics |
| School admin / admissions | Enrol students, manage schedules | Efficient forms, deduplication, bulk workflows |
| Teacher | Attendance, CBT creation, gradebook, video classes, Q&A | Fast repeated actions, safe drafts, clear class scope |
| Gate officer | Scan cards, verify arrival/departure | Large controls, immediate feedback, duplicate/error handling |
| Bursar | Fees, payments, reconciliation | Exact amounts, reconciliation status, audit trails |
| Guardian | Arrival/departure events, results, fees | Trust, concise notifications, clear timestamps |
| Secondary student | Exams, learning videos, moderated chat | Clear task flow, reduced distraction, safeguarding |
| Primary/nursery learner | Limited school-approved content | Simple age-appropriate UI, guardian/teacher supervision |

## 3. Information architecture

Navigation varies by permissions, not merely client-selected roles. Suggested grouping:

- **School staff:** Overview; Admissions; Students; Guardians; Classes & Subjects; Attendance; Gate Check-in; Exams & Results; Learning Videos; Messages; Billing; Reports; Settings.
- **Teacher:** My Classes; Attendance; Assessments; Question Bank; Tests; Gradebook; Live Classes; Q&A; Messages.
- **Guardian:** My Children; Today's School Status; Attendance; Results; Fees & Receipts; Announcements; Settings.
- **Student:** My Learning; Tests; Timetable; Class Discussions; Ask a Teacher; Results (when published).
- **Gate officer:** Check In; Check Out; Recent Scans; Exceptions; Device Status.

Do not expose inaccessible pages as functional choices. For denied access, show a clear explanation without revealing protected data.

## 4. Visual direction and design tokens

**Visual style:** modern, premium-but-practical school SaaS. Prefer clean surfaces, disciplined spacing, readable typography and restrained color. Do not mimic other products pixel-for-pixel.

### 4.1 Proposed token foundations (approval required)

- **Spacing:** 4px base grid; primary intervals 4, 8, 12, 16, 24, 32, 48px.
- **Typography:** accessible sans-serif with clear display, heading, body, label and caption scales. Financial and timer values use tabular numerals.
- **Radius:** consistent compact-to-medium radii, avoiding arbitrary rounding.
- **Elevation:** minimal shadows; use borders and surface contrast for most structure.
- **Color:** approve primary brand palette later; maintain semantic tokens for `surface`, `text`, `border`, `focus`, `success`, `warning`, `danger`, `info`, `pending`, `disabled`.
- **Contrast:** meet WCAG targets in both normal and high-contrast states.
- **Themes:** light-first; dark mode only when all critical status and chart states are correctly supported.
- **Icons:** consistent line icon family, always paired with text for safety-critical statuses.

Never encode student safety, payment or examination outcomes by color alone.

## 5. Layout and responsive behavior

- **Desktop:** collapsible sidebar, clear page header, primary task, optional contextual panel.
- **Tablet:** adaptive navigation, preserved data hierarchy, scrollable tables where necessary.
- **Mobile:** prioritized tasks, bottom navigation or compact menu when appropriate; no desktop-only essential action.
- Define responsive breakpoints during implementation and test representative widths (e.g., 360px, 768px, 1280px, 1440px).
- Use readable table alternatives or horizontal scrolling with visible cues; do not hide key money, exam or attendance data without an accessible way to retrieve it.
- Each page needs loading, empty, error, unauthorized and success states.

## 6. Component design requirements

Document reusable components with anatomy, variants, accessibility, usage rules and Figma/design examples:

- Buttons: primary, secondary, subtle, destructive; pending, disabled and focus states.
- Forms: labeled inputs, selects, date controls, validation messages, help text and error summaries.
- Dialogs: destructive confirmations, irreversible submissions, focus trapping and escape behavior.
- Tables: search, filter, sort, pagination, row actions, column alignment, bulk selection when justified.
- Cards: student identity, guardian relationships, attendance, fees, exams, lesson progress.
- Status displays: icon + label + timestamp + reason/source where relevant.
- Feedback: toasts for low-risk transient feedback; persistent notices for safety-critical outcomes.
- Skeletons, empty states, retry panels and progress indicators.
- Charts: clearly labeled, accessible tables or descriptions as alternatives.

Avoid oversized decorative dashboards that push critical tasks below the fold.

## 7. Key screen specifications

### 7.1 School administration dashboard

Show meaningful authorized metrics: enrolment, attendance, pending result approvals, unresolved billing exceptions and upcoming events. Provide date/term filters and clear data freshness indicators. Never show invented placeholder metrics as real data.

### 7.2 Admissions and student profiles

Use guided enrolment steps, duplicate checks, guardian linkage and explicit save status. Student profile should clearly distinguish identity, active enrolment, attendance, assessments and authorized documents. Restricted information must not appear in generic directory cards.

### 7.3 Gate scanning and clocking

This is a high-priority operational surface. Large scan field, reader connectivity indicator, direction toggle/check-in station configuration, student confirmation (minimal necessary identity), last event, duplicate scan warning and escalation path.

Distinct UI states:
1. **Scan received** — system has read a credential; not proof of presence.
2. **Verification pending** — identity/enrolment/staff checks running.
3. **Verified entered** — arrival event recorded.
4. **Verified departed** — departure event recorded.
5. **Rejected / duplicate / ambiguous** — no new effective event recorded; show reason and next action.
6. **Notification queued / provider accepted / delivered when confirmed / failed** — separate from attendance status.

Never display “Parent notified” solely because a notification was queued. Always show event time, school timezone and verification method. Provide audited correction workflow; never silently overwrite the original scan.

### 7.4 Guardian arrival/departure timeline

For each authorized child, show latest **verified** status with time and location context if supported, a chronological timeline, notification delivery state, and clear school contact/escalation action. Do not imply real-time tracking or physical safety guarantees from card scans alone. Guardian settings allow approved email/SMS/WhatsApp channel preferences when supported.

### 7.5 Teacher CBT builder

Wizard or progressive sections: test details → eligible classes/students → question bank → marks/time settings → review → publish/schedule. Show autosave, question version, marks totals, date/timezone, preview, and explicit publication confirmation. Make invalid questions actionable. Do not allow silent edits that change active student attempts.

### 7.6 Student examination player

Distraction-minimized layout with exam title, number of questions, progress, authoritative time remaining, connection state, autosave state (`Saving`, `Saved`, `Retrying`, `Not saved`) and an always-visible submit action. Support keyboard navigation and readable question/answer structures. Warn about unanswered items and obtain submission confirmation. On reconnect, reconcile with server state rather than assuming client answers were saved. Submission success requires server confirmation.

### 7.7 Results and gradebook

Teachers see assigned students/subjects, draft vs submitted vs approved vs published status, error flags and audit context. Guardians see only published authorized results. Support different nursery observational reports and primary/secondary numerical grade formats without forcing one template on all ages.

### 7.8 Class messaging and teacher Q&A

Class channels display class/subject scope, membership rules, teacher moderators, reporting, blocking and accessible message controls. No public student profile discovery. Nursery/primary direct messaging is disabled. Secondary private messaging only if approved through safeguarding policy and moderation is in place. Provide clear moderation notices and appeal/escalation routes.

### 7.9 Video library and live classes

Video library: subject/topic filters, lesson descriptions, playback progress, captions, access-denied and processing states. Live class: scheduled room status, participant roles, microphone/camera controls, teacher moderation, waiting room, screen sharing, connection quality and prominent recording indication when enabled. Do not automatically enable child cameras or recording.

### 7.10 School finance

Show exact currency, invoice state, allocations, outstanding balance, reconciliation status and receipt history. Distinguish `Payment initiated`, `Awaiting verification`, `Verified`, `Failed`, `Reversed`. Never show “Paid” before backend verification. Give finance staff clear exception-resolution flows.

## 8. Interaction patterns and microcopy

- Use direct, human language: “Check-in recorded” rather than vague “Successful”.
- For high-risk actions, explain the effect before the user confirms.
- Preserve entered form data after recoverable errors.
- Avoid optimistic success for clocking, results publication, exam submission, financial verification and moderation decisions.
- Provide actionable recovery: retry, reconnect, contact school, request correction.
- Use subtle motion (150–250ms as a proposed range) where helpful, and respect reduced-motion preferences.

## 9. Accessibility and inclusive design

Target WCAG 2.2 AA. Check keyboard-only flows, logical focus order, visible focus, contrast, status announcements, semantic input labels, screen-reader reading order, zoom to 200%, reduced motion, meaningful error explanations, caption access, and alternatives to color-only charts. Ensure younger students and guardians with varying digital literacy can complete core tasks.

## 10. Privacy, safeguarding and trust

- Show only data permitted for current user and school context.
- Never reveal children's full profiles in public or unauthorized search.
- Avoid exposing sensitive details in email preview or push-notification text.
- Include reporting and moderation mechanisms for student communications.
- Recording indicator and consent/policy status must be clear for live classes.
- Provide guardian access explanations and school contact paths.
- Design for shared devices, logout and sensitive-state clearing.
- Distinguish system events from verified real-world outcomes.

UI safeguards complement, never replace, backend access control and privacy policies.

## 11. Performance and low-connectivity design

Prioritize fast primary tasks on mid-range devices and constrained networks. Use skeletons, progressive loading, paginated tables, optimized media, efficient image assets and clear offline/reconnection feedback. Only claim offline support for workflows that have actual synchronization and conflict-handling implementations. Never suggest an unsaved exam answer or gate event was safely committed.

## 12. Required design deliverables

Before implementation of each major feature, provide:

1. User flow and success/failure states.
2. Desktop and mobile wireframes.
3. High-fidelity screens aligned with tokens.
4. Component specifications and interaction states.
5. Role and permission variants.
6. Empty/loading/error/offline states.
7. Accessibility checklist.
8. Content/microcopy guidelines.
9. Prototype for critical flows.
10. Design acceptance checklist and review outcome.

Priority prototypes: gate scan → verified event → guardian notice; CBT creation → student attempt → submission; moderated class chat; live class join; school billing reconciliation.

## 13. Visual quality acceptance checklist

- [ ] Approved design tokens used consistently.
- [ ] No arbitrary colors, typography or spacing variants.
- [ ] Every meaningful status is labeled and accessible.
- [ ] Responsive desktop/tablet/mobile views reviewed.
- [ ] Keyboard and screen-reader critical flows checked.
- [ ] Sensitive student data minimized per role.
- [ ] Empty, loading, failure and permission states designed.
- [ ] Gate event and notification delivery states are distinct.
- [ ] CBT save/submission/connection states are trustworthy.
- [ ] Chat moderation and child-safety controls are visible.
- [ ] Video recording and access states are explicit.
- [ ] Financial states reflect backend verification.
- [ ] Designs reviewed against PRD and OpenAPI contracts.

## 14. Coordination with engineering

This file governs visual and interaction design. `frontend/DEVELOPMENT.md` governs React implementation practices; `docs/PRD.md` governs product requirements; `AGENTS.md` requires coding agents to consult all three. Design deliverables should not invent unavailable APIs or mark unimplemented workflows as functional. Changes affecting backend contracts must be reviewed before implementation.

## 15. Mandatory frontend design and experience instructions

The following rules apply to every SchoolOS frontend design or implementation task. They supplement the school-specific requirements in Sections 1–14. Existing approved design conventions take precedence where they conflict with an illustrative default; deviations from mandatory accessibility or safety requirements require explicit review.

### 15.1 Build with empathy and domain context

- Study any existing application, approved mockups and design framework before creating new patterns. Preserve established conventions and components.
- Design for the real user: school administrators need efficient operational tools, teachers need fast repeated classroom actions, gate officers need unmistakable verification states, guardians need clear trusted information, and students need age-appropriate learning experiences.
- Make each experience useful, coherent and sophisticated. Prioritize practical tasks, relevant information hierarchy, predictable navigation and ergonomic journeys through linked screens.
- Staff dashboards and administrative tools must feel quiet, utilitarian and work-focused. Use dense but organized information, restrained styling and interfaces designed for scanning, comparison and repeated action. Do not turn internal app screens into editorial marketing pages with oversized heroes or decorative card grids.
- Student-oriented learning experiences may be warmer and more expressive, but must remain legible, age-appropriate and free from distracting decoration during examinations.
- Design all natural states and controls required to complete an actual workflow, not merely a visually attractive static screen.

### 15.2 Choose recognizable controls and icons

- Use icons in tool buttons, swatches for color selection, segmented controls for mutually exclusive modes, toggles or checkboxes for binary settings, sliders/steppers/number inputs for numeric values, menus for option sets, tabs for switching views, and text or icon-and-text buttons for explicit commands unless a documented pattern requires otherwise.
- Use **Lucide icons** for actions when available, or the icon library already established in the application. Do not draw replacement SVGs for common symbols.
- Prefer familiar icon-only actions (such as undo, redo, bold, italic, save, download and zoom) instead of rounded rectangular text chips; provide accessible names and hover/focus tooltips for unfamiliar icons.
- Never rely solely on icon shape to communicate critical states such as student entry/exit, a pending exam answer or payment verification. Provide an explicit text label as well.
- Default cards and framed tools to **8px border radius or less**, unless an approved existing design system defines otherwise.
- Controls must actually work: support intended clicks, keyboard interaction, focus, validation, disabled/pending states, error recovery and the expected destination or outcome. Never include decorative controls that appear interactive but do nothing.

### 15.3 Build the actual app, not an explanatory landing page

- For an application build request, make the first experience an actual usable application screen appropriate to the user's role, or authentication when necessary. **Do not build a marketing landing page unless explicitly requested or required by the product scope.**
- Do not place visible instructional or self-congratulatory text explaining the app's visual styling, its list of features, keyboard shortcuts or how the interface was designed. Show meaningful task-specific information and natural labels instead. Accessibility instructions and genuinely necessary onboarding are permitted when useful.
- Avoid page sections styled as floating cards. Use full-width or unframed sections with constrained inner content. Do not nest cards inside cards. Reserve cards for repeated distinct items, modals and genuinely framed tools.
- Keep application headers, sidebars, tables, dialogs and forms compact and suitable for frequent work. Use hero-scale typography only for genuine marketing/editorial heroes.

### 15.4 Rules for explicitly requested public or marketing pages

These rules apply **only** when a landing page, branded promotional website or genuine hero section is required; they do not justify putting heroes on staff dashboards.

- Use a relevant real or generated **bitmap image** or an immersive full-bleed interactive scene behind hero text, without putting hero text into a card. Do not use split hero layouts that place a text card on one side and media on the other.
- Do not use decorative gradient or SVG hero artwork when a real or generated image better represents the subject.
- The first viewport must clearly establish the school/product/brand, not merely show a tiny navigation label; allow a visible hint of the next section at standard mobile and desktop heights.
- The primary H1 should name the brand, product, place or literal offer/category. Put descriptive value propositions in supporting copy.
- Websites requiring visual assets must use subject-relevant imagery that actually reveals the school, learning environment, product or experience. Avoid dark, blurred, cropped, stock-like or purely atmospheric images that obscure what the user needs to inspect.
- Avoid discrete gradient orbs, bokeh blobs, decorative floating spheres and other gratuitous backgrounds.

### 15.5 Layout, sizing and typography precision

- No text, labels, icons, overlays or controls may overlap incoherently at any tested mobile, tablet or desktop viewport.
- All text must fit its container. Wrap when appropriate; use sensible width constraints and overflow strategies. If exceptionally long words still do not fit, adjust the local layout or sizing without making content unreadably small.
- Match typography to context: compact panels, forms, sidebars and dashboards use appropriately small and restrained headings; hero-scale typography is reserved for true heroes.
- Do not scale font size directly in proportion to viewport width. Use deliberate responsive type steps instead.
- **Letter spacing defaults to `0`**, not negative tracking; deviations require an approved typography specification.
- Define stable dimensions using responsive constraints such as `minmax()`, `min-width`, `max-width`, aspect ratios and fixed toolbar/control heights where appropriate. Dynamic values, hover states, timers, labels, icons or loading messages must not cause disruptive layout shifts.
- Avoid unnecessary fixed heights for variable text content; preserve accessible zoom and localization.
- Check actual content, including long names, admission numbers, large currency amounts, exam timers, untranslated strings and validation messages.

### 15.6 Color discipline and visual quality

- Use a balanced palette with intentional semantic accents, contrast and neutrals. Avoid a one-note interface dominated by slight variations of one hue.
- In particular, avoid dominant purple/purple-blue gradients, beige/cream/sand/tan palettes, dark-blue/slate-only palettes and brown/orange/espresso palettes unless subsequently approved as explicit brand requirements.
- Scan the actual CSS tokens and screen composition before sign-off; revise if the design reads as a monotonous color theme.
- Avoid excessive gradients, shadows, oversized radii and decoration. Prefer clear type hierarchy, spacing, separators and affordances.
- Always meet the accessibility contrast requirements stated earlier in this guide; color must never be the sole signal of system or safety status.

### 15.7 Proven engines and specialized interactive media

- If a game-like learning activity, diagramming tool, code editor, collaborative whiteboard or other complex interactive tool is requested, evaluate established libraries for its underlying rules, rendering, parsing or collaboration model instead of hand-writing a fragile engine.
- For an explicitly approved 3D interactive feature, use **Three.js**. Present the primary 3D scene as a full-bleed or unframed experience instead of inside a decorative preview card.
- Do not introduce games or 3D merely for decoration; the default SchoolOS interface is an operational SaaS and learning platform.
- Before accepting a 3D experience, verify via browser-based screenshots and canvas-pixel checks that the scene is visible, correctly framed, active where expected, interactive and free from overlapping controls across desktop/mobile viewports. Confirm referenced assets render.
- Use established media infrastructure for video conferencing and lesson streaming, consistent with the backend architecture and privacy requirements.

### 15.8 Functional completeness and cross-screen flows

- Build the complete expected experience around the requested feature: navigation, primary actions, filtering/search, validation, loading, empty, success, failure, retry, unauthorized and session-expiry states.
- Make common journeys ergonomic both into and out of the feature. A user must be able to return to their class, learner profile, payment detail, exam dashboard or guardian timeline without losing context unnecessarily.
- Never invent API results or present fake data as if it were live school data. Use clearly distinguished sample data only in deliberate prototypes.
- Preserve special trust boundaries: a card scanned is not an independently verified physical arrival; notification queued is not notification delivered; an answer typed is not necessarily saved; a payment initiated is not a payment verified.

### 15.9 Development server and real-browser review

- After implementing an app that needs a development server, **start the local development server** using the repository's documented command and provide a usable local URL and port when the execution environment supports the server and the user can access it. If the default port is occupied, choose another available port and report it accurately.
- Do not claim a server is running or a URL is reachable unless verified. If the environment cannot expose or keep a server running, state the limitation and provide the exact local start command instead.
- For a truly static standalone HTML artifact that works without a server, provide the verified HTML file path/link instead of starting a server unnecessarily.
- Use Playwright or equivalent real-browser checks for completed frontend screens, capturing representative mobile and desktop viewport screenshots. Inspect for overflow, clipping, non-functional controls, missing assets, hydration errors, layout shifts and overlap.
- Where visual regressions are identified, correct them and rerun the relevant check before marking the feature complete.
- For canvas/3D scenes, additionally verify visible, nonblank pixel output and correct interaction.

### 15.10 Mandatory visual implementation checklist

- [ ] Existing design conventions were inspected and respected.
- [ ] Screen is designed for its specific school role and workflow.
- [ ] An actual usable app experience is shown rather than a generic landing page.
- [ ] Controls use appropriate interaction types and recognizable icons.
- [ ] Tooltips/accessible names exist for unfamiliar icon-only actions.
- [ ] No inert or misleading controls remain.
- [ ] Cards are not nested; full page sections are not floated as decorative cards.
- [ ] Cards and framed tools follow the approved radius (8px maximum by default).
- [ ] Content hierarchy is compact and appropriate for dashboards and forms.
- [ ] All text fits at tested sizes; no controls or text overlap.
- [ ] Stable sizing prevents disruptive changes on hover, loading or dynamic updates.
- [ ] Typography avoids viewport-proportional font sizing and negative letter spacing.
- [ ] Palette is balanced and avoids monotonous hues and decorative orbs.
- [ ] Safety-critical statuses are explicit and not color-only.
- [ ] All workflow states, navigation, errors and recovery paths are present.
- [ ] Mobile and desktop screenshots were reviewed for clipping, overflow and responsiveness.
- [ ] Any complex 3D/canvas feature was validated for visibility, interaction and assets.
- [ ] A usable verified local URL or correct start instructions were provided, when applicable.

**Authority and scope:** This section governs frontend presentation and interaction quality. `frontend/DEVELOPMENT.md` governs React/TypeScript implementation and security, and `docs/PRD.md` governs business requirements. Apply these instructions without overriding child-safety protections, accessibility standards, backend authorization or real product requirements.
