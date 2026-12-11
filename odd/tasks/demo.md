# Feature: Demo de entornos

- **Spec:** docs/specs/demo.md
- **Design:** docs/specs/demo.md
- **Approval:** approved
- **Trace mode:** requirements-v1
- **Evidence mode:** candidate-v1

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
- **Evidence:** {"command":"go test ./...","candidate":"sha256:b4a954b455b44b7a1401d88ff76af79d328a2d0bc9293e76dffea22bc90ba1ae","result":"ok demo PASS (TestStatus) con candidate-v1"}
- **Blocker:** none
- **Reopen reason:** Activar candidate-v1 en repo demo

### TASK-002 — Pruebas del servicio básico
- **State:** DONE
- **Depends on:** none
- **Owner:** chuli_worker
- **Requirements:** REQ-002
- **Verification:** {"unit":{"kind":"test","target":"demo_test.go"}}
- **Acceptance:** TestStatus pasa con go test.
- **Scope:** ["demo_test.go"]
- **Evidence:** {"command":"go test ./...","candidate":"sha256:9733f88bcf5e28007163a973c306e444b3377071bdeb884423fe6bb9278489b7","result":"TestStatus PASS en demo_test.go con candidate-v1"}
- **Blocker:** none
- **Reopen reason:** Activar candidate-v1 en repo demo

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
- **Evidence:** {"command":"go test ./...","candidate":"sha256:4c41cf5933d15216d97f9f8b4d4a4790a6ca9fa25da9ab85e1e48c47bc6be2b4","result":"hotfix_base.go verificado junto a go test ./..."}
- **Blocker:** none
- **Reopen reason:** Activar candidate-v1 en repo demo

