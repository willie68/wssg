# Entwicklung von wssg

Diese Datei beschreibt den Entwicklungsteil von wssg. Die Bedienung als Website-Generator steht im [Handbuch](README.md).

# Voraussetzungen

- Go in der Version aus `go.mod`
- Git

Repository klonen:

```bash
git clone https://github.com/willie68/wssg.git
cd wssg
```

# Bauen und Installieren

Im ausgecheckten Repository:

```bash
go install .
```

Oder nur bauen:

```bash
go build -o wssg .
```

Unter Windows entsteht `wssg.exe`. Die Version kommt aus den Build-Flags in `.goreleaser.yaml`. Ohne diese Flags meldet `wssg version` die Werte `dev`, `none` und `unknown`.

# Tests

```bash
go test ./...
```

# Eigenen Prozessor bauen

Mit Go-Erfahrung lässt sich ein eigener Prozessor ergänzen. Zuerst das Projekt forken: [wssg](https://github.com/willie68/wssg).

Prozessoren liegen unter `processors/`, jeder in einem eigenen Unterordner. Am einfachsten `plain` kopieren und umbenennen. In `init()` des Packages wird der Prozessor registriert (`do.ProvideNamedValue`). Damit `init()` läuft, braucht `main.go` im Root einen anonymen Import auf das neue Package. Danach steht der Prozessor unter dem Namen aus `Name()` bereit.

Fertige Prozessoren gerne als Pull Request schicken.

# Release

GoReleaser und GitHub Actions:

- Konfiguration: `.goreleaser.yaml`
- Workflow: `.github/workflows/release.yml`
- Trigger: Tag `v*` pushen, zum Beispiel `v0.1.22`

```bash
git tag v0.1.22
git push origin v0.1.22
```

Release-Archive enthalten `LICENSE`, `NOTICE`, `THIRD_PARTY_LICENSES` und `README.md`.
