# Admin Workflow — Phase 2 Status

## Completed (PM Availability Command Center)

- [x] Availability package: per-space conflicts, 7-day occupancy grid, CheckSpaceFree
- [x] Enriched `GET /api/dashboard` with occupancy, conflicts, rich upcoming events, action counts
- [x] Dashboard.vue rewired as PM command center
- [x] Confirm & Assign persists `space_id`, checks conflicts, reserves assets
- [x] Room view filters by space via occupancy API, shows slot labels
- [x] Kanban cards show ref, space, slot, quote, submission type
- [x] `event_assets` table + reservation APIs
- [x] Event Detail asset block wired to APIs

## Phase 3 backlog

- [ ] Server-side status transition validation
- [ ] Transactional email on stage change
- [ ] Operational Plan PDF/Excel export wiring
- [ ] `application_data JSONB` column cleanup
- [ ] Date-aware public `AvailableSpaces` endpoint fix
- [ ] WebSocket broadcasts for conflicts and inventory updates
