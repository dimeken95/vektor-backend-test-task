# Plan: Shipment gRPC microservice (Vektor)

**Source:** backend take-home — shipment tracking over gRPC.  
**Time budget:** ~8 hours.  
**Goal:** work in stages, track progress, avoid one huge chunk of work.

---

## Stage 0 — Prep and decisions

- [ ] Init Git if needed: **first commit before real implementation** can be scaffold only.
- [ ] Write down **assumptions** (draft or README):
  - status lifecycle and allowed transitions;
  - money representation (`decimal` / minor units / `string`);
  - IDs (UUID vs auto-increment);
  - what counts as a duplicate event (e.g. same status twice in a row).
- [ ] Pick default storage (e.g. SQLite or Postgres) behind a **repository interface** so domain stays unaware.

**Done when:** repo exists and assumptions are written so you are not constantly redoing design.

---

## Stage 1 — Project skeleton

- [ ] `go mod init`, folder layout for **layers**, e.g.:
  - `domain` — entities, transition rules, domain errors;
  - `application` (or `usecase`) — create shipment, add event, get details/history;
  - `infrastructure` — gRPC adapter, DB, DTO mapping;
  - `cmd/server` — entrypoint, wiring.
- [ ] Proto generation (`buf` or `protoc` + go-grpc), Makefile/script target if useful.
- [ ] Commit: `chore: project setup` (or similar).

**Done when:** `go build ./...` passes; layout reflects domain / app / infra.

---

## Stage 2 — API contract (protobuf)

- [ ] Define service and messages in `.proto`:
  - create shipment (fields per spec; document idempotency on reference if you add it);
  - get by id (and/or by reference — your call);
  - add status event;
  - list event history (pagination optional).
- [ ] Align status **enum** in proto with domain (new values = enum + domain rules).
- [ ] Generate Go, fix imports/packages.
- [ ] Commit: `feat: protobuf definitions` (or `proto: ...`).

**Done when:** contract is stable enough to implement the server; ambiguities documented in README.

---

## Stage 3 — Domain model and lifecycle

- [ ] **Shipment** entity: reference, origin, destination, current status, driver/unit, amounts + link to event history (in memory vs repo — your call; rules stay in domain).
- [ ] Initial status **`pending`** (per spec).
- [ ] **Event** model (status change / log): time, status, optional metadata.
- [ ] **State machine** or explicit transition graph:
  - allowed transitions per status;
  - reject bad transitions with clear domain errors;
  - update current status only after a valid event;
  - duplicate / nonsense rules — document for a TMS-like flow.
- [ ] Domain unit tests (no gRPC/DB): **create**, **valid transitions**, **invalid transitions** (per spec §7).
- [ ] Commit: `feat: domain model and shipment lifecycle`.

**Done when:** domain tests green; core imports neither gRPC nor DB drivers.

---

## Stage 4 — Ports and application layer

- [ ] Repository interface: save/find shipment, append event, read history.
- [ ] Use cases:
  - CreateShipment;
  - GetShipment;
  - Add status event (validation delegated to domain);
  - List events / history.
- [ ] Not-found and reference conflict (if unique) at use-case level with domain errors.
- [ ] Commit: `feat: application use cases`.

**Done when:** use cases testable with a mock/in-memory repo (this stage or next).

---

## Stage 5 — Infra: storage and gRPC server

- [ ] Repository on chosen DB (tables `shipments`, `shipment_events`; migrations if needed).
- [ ] Map domain ↔ rows; transactions when appending event + updating current status.
- [ ] gRPC handlers calling use cases; map domain errors to `InvalidArgument` / `NotFound` / `FailedPrecondition`, etc.
- [ ] Entrypoint: DB config, graceful shutdown.
- [ ] Commits: `feat: storage`, `feat: grpc server` (or combined if tiny — keep history readable).

**Done when:** manual or `grpcurl` check: create, read, events, history.

---

## Stage 6 — Testing and polish

- [ ] Emphasis on **domain tests** (from stage 3); add service tests with in-memory repo if useful.
- [ ] Optional within ~8h: integration test for repo or server on SQLite.
- [ ] Run `go test ./...`, fix races/context leaks.
- [ ] Commit: `test: ...`.

**Done when:** spec §7 covered; status transitions guarded by tests.

---

## Stage 7 — README and handoff

- [ ] **README** (required by spec): run service, run tests, architecture overview, design choices and **all assumptions**, sample RPC (`grpcurl` or client notes).
- [ ] All `.proto` files in repo.
- [ ] Git history: incremental commits, not one giant dump.
- [ ] Final commit: `docs: readme` if needed.

**Done when:** someone else can run and test from README alone.

---

## Stage 8 — Optional (spec §10)

Not required:

- [ ] Docker / compose (app + DB).
- [ ] Extra unit tests.
- [ ] Structured logging.
- [ ] Config via env / file.

---

## Incremental workflow

1. Open `plan.md`, note current stage.
2. Implement **one stage** (or sub-step) at a time.
3. After each stage: commit + tick checkboxes.

Keeps context small and progress visible.

---

## Spec checklist (quick reference)

| Area | Requirement |
|------|-------------|
| Transport | gRPC, own `.proto`, server |
| Architecture | Domain / application / infrastructure; core independent of gRPC, concrete DB, transport DTOs |
| Features | Create shipment, details, add status event, event history |
| Data | Reference, origin, destination, status, driver/unit, amounts; start `pending` |
| Logic | Valid transitions only; reject invalid; current status = latest valid event |
| Tests | Create, valid/invalid transitions; focus on domain |
| Deliverable | Code in Git, README, sensible commit history |
