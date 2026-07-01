# SIN-DoDone

> Automated AI Quality Enforcer — das unbestechliche Definition-of-Done Gate.

SIN-DoDone scannt Code-Repositories auf KI-Faulheit: verbotene Platzhalter
(TODO, FIXME, panic), fehlende Dateien und fehlschlagende Tests. Es liefert
deterministische Exit-Codes für CI/CD-Pipelines und Agent-Loops.

## Exit-Codes

| Code | Bedeutung |
|------|-----------|
| 0 | Alles bestanden — Task ist echt fertig |
| 1 | Konfigurations- oder Systemfehler |
| 2 | Code unvollständig — verbotene Patterns gefunden |
| 3 | Funktionale Tests fehlgeschlagen |

## Installation

```bash
go build -o dodone ./cmd/dodone
```

## Verwendung

```bash
./dodone
```

SIN-DoDone liest `config.yaml` aus dem aktuellen Verzeichnis und wertet alle
Definition-of-Done-Kriterien deterministisch aus.

## Konfiguration

Siehe [`config.yaml`](config.yaml) für alle Optionen:

- `forbidden_patterns` — Patterns, die im Code nicht vorkommen dürfen
- `required_files` — Dateien, die zwingend existieren müssen
- `require_tests` — Ob die Test-Suite ausgeführt wird

## Integration

SIN-DoDone ist als Verify-Gate für SIN-Code und andere AI-Agent-Loops gedacht.
Der Agent-Loop wertet den Exit-Code aus und verweigert die Task-Vollendung,
sobald der Code ungleich 0 ist.

## License

MIT
