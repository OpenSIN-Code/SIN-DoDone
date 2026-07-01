# SIN-DoDone

> Automated AI Quality Enforcer — das unbestechliche Definition-of-Done Gate gegen KI-Faulheit.

SIN-DoDone erzeugt maschinenprüfbare DoD-Verträge aus Task-Beschreibungen,
injiziert System-Prompts in AI-Agenten, und validiert deterministisch ob
eine Aufgabe WIRKLICH fertig ist — mit 11 Säulen und Ecosystem-Integration.

## Exit-Codes

| Code | Bedeutung | Agent-Aktion |
|------|-----------|-------------|
| 0 | WIRKLICH FERTIG | Task abschließen |
| 1 | Config/System-Fehler | Config prüfen |
| 2 | Code unvollständig | Findings beheben |
| 3 | Tests/Build rot | Tests/Build fixen |

## Installation

```bash
go build -o dodone ./cmd/dodone
```

## Subcommands

### `dodone init`
Erstellt `config.yaml` und `dod-contract.yaml` im aktuellen Verzeichnis.

```bash
dodone init --name "Mein-Projekt"
```

### `dodone generate`
Generiert einen DoD-Vertrag aus einer Task-Beschreibung. Extrahiert automatisch
Anforderungen mit 10 Regex-Patterns (implementiere, add, fix, test, etc.).

```bash
dodone generate --task "Implementiere User-Login mit JWT und schreibe Tests"
```

### `dodone check`
Führt alle 11 Säulen deterministisch aus:

| Säule | Was geprüft wird | Tool |
|---|---|---|
| P1: no_placeholders | TODO/FIXME/panic/NotImplemented | grep (builtin) |
| P2: error_handling | `_ = err`, `except: pass`, leerer catch | grep+regex (builtin) |
| P3: tests_pass | go test / pytest / npm test / cargo test | language-auto-detect |
| P4: build_lint | go build+vet / ruff / eslint | language-auto-detect |
| P5: required_artifacts | README.md etc. | os.Stat (builtin) |
| P6: requirements_coverage | Anforderungen im Code nachvollziehbar | keyword search (builtin) |
| P7: no_dead_code | ungenutzte Symbole | go vet (builtin) |
| P8: poc_invariants | Invariant-Verletzungen | `poc verify` (ecosystem) |
| P9: architectural_debt | Complexity, Dead Code, Duplicates | `adw scan` (ecosystem) |
| P10: security_scan | kritische Security-Issues | `sin-security scan` (ecosystem) |
| P11: sckg_dead_code | Knowledge Graph Dead Code | `sckg dead-code` (ecosystem) |

Jede Ecosystem-Säule degradiert graceful (SKIP) wenn das Tool nicht installiert ist.

```bash
dodone check                          # text output
dodone check --format json            # JSON output
dodone check --format markdown        # Markdown output
dodone check --strict                 # SKIP = FAIL
dodone check --output report.md       # in Datei schreiben
dodone check --contract custom.yaml   # custom contract
```

### `dodone status`
Zeigt den aktuellen DoD-Status: Progress %, was bestanden, was fehlt, was übersprungen.

```bash
dodone status
```

Ausgabe:
```
SIN-DoDone Status
=================

Progress: 7/11 Säulen bestanden (64%)

OFFEN:
  [FAIL] no_placeholders — 3 Findings
         verbotenes Pattern 'TODO' gefunden
         -> Fix: entferne den Platzhalter oder implementiere die Logik

STATUS: NICHT FERTIG — siehe OFFEN oben
```

### `dodone report`
Generiert einen persistierbaren DoD-Report (Markdown/JSON/Text).

```bash
dodone report --format markdown --output dodone-report.md
```

### `dodone prompt`
Gibt den System-Prompt für die Agenten-Injektion aus.

```bash
dodone prompt --project "Mein-Projekt"
```

### `dodone ecosystem`
Zeigt verfügbare Ecosystem-Tools an.

```bash
dodone ecosystem
```

## Konfiguration

`config.yaml` (projekt-level):

```yaml
version: "1.0"
project_name: "Mein-Projekt"
definition_of_done:
  require_tests: true
  require_linting: true
  forbidden_patterns:
    - "TODO"
    - "FIXME"
    - "panic("
  required_files:
    - "README.md"
```

`dod-contract.yaml` (per-task, generiert von `dodone generate`):

Siehe `dodone generate --task "..."` — extrahiert Anforderungen automatisch.

## Integration

### SIN-Code Agent Loop (M3 Verify Gate)
1. Agent sagt "done" → Verify-Gate wird aktiv
2. `dodone check` läuft als Teil des Verify-Gates
3. Exit 0 → Task darf als "verified" markiert werden
4. Exit 2|3 → Findings werden als User-Turn re-injiziert

### OpenCode CLI
```bash
/dodone Implementiere Feature X
→ Generiert DoD-Vertrag
→ Injiziert System-Prompt
→ Nach "fertig": dodone check
→ Blockiert Abschluss bis Exit 0
```

### CI/CD
```bash
dodone check --format json --output dodone-report.json
# Exit 0 = deploy, Exit 2|3 = block
```

## Ecosystem-Integration

SIN-DoDone integriert 10 OpenSIN-Code Repos:

| Tool | Repo | DoD-Säule |
|---|---|---|
| PoC | SIN-Code-PoC-Tool | P8: Invarianten |
| ADW | SIN-Code-ADW-Tool | P9: Architektur |
| sin-security | SIN-Code-Security-Bundle | P10: Sicherheit |
| SCKG | SIN-Code-SCKG-Tool | P11: Toter Code |

Siehe `context/ecosystem-integration.md` im Skill für die vollständige Mapping-Tabelle.

## License

MIT
