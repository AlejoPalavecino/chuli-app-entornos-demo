# Feature: Demo de entornos

- **Spec:** docs/specs/demo.md
- **Design:** docs/specs/demo.md
- **Approval:** approved
- **Trace mode:** requirements-v1

## Especificación

- **REQ-001:** Servicio básico responde ok y soporta hotfix urgente
- **REQ-002:** Suite de pruebas verifica el estado básico
- **REQ-003:** Cambio en curso hacia entorno inicial

## Tasks

### TASK-001 — Servicio básico operativo
- **State:** DONE
- **Depends on:** none
- **Owner:** chuli_worker
- **Requirements:** REQ-001
- **Verification:** {"unit":{"kind":"test","target":"demo_test.go"}}
- **Acceptance:** Status devuelve ok.
- **Scope:** ["demo.go"]
- **Evidence:** {"runs":{"unit":{"status":"passed","command":"go test ./...","observed_at":"2026-12-11T14:10:00Z","version":"go1.27.1","result":"PASS ok TestStatus"}}}
- **Blocker:** none

### TASK-002 — Pruebas del servicio básico
- **State:** DONE
- **Depends on:** none
- **Owner:** chuli_worker
- **Requirements:** REQ-002
- **Verification:** {"unit":{"kind":"test","target":"demo_test.go"}}
- **Acceptance:** TestStatus pasa con go test.
- **Scope:** ["demo_test.go"]
- **Evidence:** {"runs":{"unit":{"status":"passed","command":"go test ./...","observed_at":"2026-12-11T14:10:00Z","version":"go1.27.1","result":"PASS TestStatus en demo_test.go"}}}
- **Blocker:** none

### TASK-003 — Cambio pendiente de evidencia
- **State:** IN_PROGRESS
- **Depends on:** none
- **Owner:** chuli_worker
- **Requirements:** REQ-003
- **Verification:** {"spec":{"kind":"doc","target":"docs/specs/demo.md"}}
- **Acceptance:** Especificación revisada para entorno inicial.
- **Scope:** ["docs/specs/demo.md"]
- **Evidence:** none
- **Blocker:** none

### TASK-004 — Base para hotfix de producción
- **State:** DONE
- **Depends on:** none
- **Owner:** chuli_worker
- **Requirements:** REQ-001
- **Verification:** {"unit":{"kind":"test","target":"hotfix_test.go"}}
- **Acceptance:** Base de versión disponible para hotfix.
- **Scope:** ["hotfix_base.go"]
- **Evidence:** {"runs":{"unit":{"status":"passed","command":"go test ./...","observed_at":"2026-12-11T14:10:00Z","version":"go1.27.1","result":"Base hotfix_base.go verificada junto a go test ./..."}}}
- **Blocker:** none