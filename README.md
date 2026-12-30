# WSSG

Willie's Static Site Generator

# Warum?

Darum. Ich finde jeder Programmierer sollte so ein paar Sachen mal programmiert haben. Hello World, Sortieralgorithmus, Datenbank, Website Generator. Letzterer fehlte mir noch.

Und da ich gerade eine einfache Seite für einen Freund bauen sollte, die er später auch selber pflegen kann, kam ich auf diese Idee. Natürlich habe ich erst andere Generatoren ausprobiert. Ganz viele waren vor allem für ein Thema Blogs, Blogs und nochmal Blogs. Aber ich wollte keinen Blog, ich wollte einfach ein paar einfache Seiten am besten als Markdown mit ein paar Bildern, mehr nicht. Ich wollte keine neue Verzeichnisstruktur lernen, einfach ein Verzeichnis erzeugen, Dateien reinlegen, oder noch besser nur editieren, weil die Dateien schon da sind. Evtl. noch das Layout anpassen und schon hat man seine statische Seite.

# Basis

wssg ist ein kleiner Websitegenerator mit folgenden Features:

- Basis sind Markdown-Dateien, dazu HTML-Dateien
- automatische Navigation aus Seiten und Bereichen
- eingebauter Webserver zum Testen der Site, mit automatischem Neuladen im Browser
- austauschbares HTML-Layout (`layout.html`) auf Basis von Go-Templates
- Prozessoren für Markdown, HTML, Galerie und Blog

# Installation

wssg ist ein typisches Copy/Run-Programm und deshalb in Go geschrieben. Es kann auch mit Go installiert werden.

## Copy/Run

Lade die passende [Release-Version](https://github.com/willie68/wssg/releases) und kopiere das Binary in ein Verzeichnis, das bereits im Pfad liegt. Alternativ kopierst du das Binary ins Root der neuen Site.

Unter Windows heißt die Datei `wssg.exe`. Unter Linux und macOS muss das Binary ausführbar sein (`chmod +x wssg`).

Zum Testen, ob alles funktioniert, gib einfach `wssg version` ein. Die Ausgabe enthält Version, einen Kurztext und den Hinweis `License: MIT (see LICENSE)`.

## via Go

Außerhalb des Projektverzeichnisses:

```bash
go install github.com/willie68/wssg@latest
```

Im ausgecheckten Repository reicht:

```bash
go install .
```

# Quickstart

Für den schnellen Start mit `wssg` wird zunächst eine [Installation](#installation) vorausgesetzt.

Als erstes erzeugen wir eine neue Site:

```bash
wssg init ./<sitename>
```

Jetzt wird automatisch ein Verzeichnis mit dem Namen `<sitename>` erzeugt und dort die Konfiguration angelegt. Auch die erste Seite (`index.md`) entsteht dabei. Das Zielverzeichnis muss leer sein, sonst bricht `init` ab. Mit `-f` / `--force` darf das Verzeichnis schon Dateien enthalten; vorhandene Konfiguration kann dabei überschrieben werden.

Wechsle in das neu erzeugte Verzeichnis:

```bash
cd <sitename>
wssg generate
```

`wssg generate` erzeugt die Website. Das Ergebnis landet im Ordner `.wssg/output`.

Mit `wssg serve` startest du den internen Webserver. Dieser generiert zuerst die Seite und öffnet dann den Browser. Die Site liegt unter:

http://localhost:8080/

Der Port ist fest auf 8080 eingestellt. Bei gesetztem `basepath` öffnet der Server die Site unter diesem Prefix, zum Beispiel `http://localhost:8080/demo/index.html`.

Während der Webserver läuft, kannst du die Website bearbeiten. Speichern einer beobachteten Datei löst eine neue Generierung aus. Der Browser fragt im Sekundentakt nach und lädt die Seite neu. Änderungen an `siteconfig.yaml` und `generate.yaml` greifen erst nach einem Neustart von `serve`. Änderungen an `layout.html` und an `section.yaml` werden beim nächsten Lauf berücksichtigt. Das Löschen des `output`-Ordners startet ebenfalls eine neue Generierung.

Neue oder gelöschte Quellseiten erkennt `serve` nicht immer zuverlässig. In dem Fall die Datei noch einmal speichern, `output` löschen oder `serve` neu starten.

Befehle erwarten standardmäßig das aktuelle Verzeichnis als Site-Root. Mit `-r` / `--root` kann ein anderer Ordner angegeben werden.

# Aufbau

Das Programm ist für folgende Struktur gedacht. Die erste Ebene (Root) ist der Startpunkt. Dort muss eine `index.md` liegen. Diese wird automatisch bei `wssg init` angelegt. Weitere Seiten können im Root oder in Bereichen liegen.

Zusätzliche Dateien wie Bilder, Stylesheets oder JavaScript können im Root und in Unterordnern liegen. Beim Generieren werden sie in dieselbe relative Struktur nach `.wssg/output` kopiert. Dateien und Ordner, deren Name mit `.` oder `_` beginnt, ignoriert der Generator. Deshalb liegen Hilfsdateien wie `_content.yaml` oder `_index.props` außerhalb der veröffentlichten Seiten.

Ein neuer Bereich (Section) entsteht mit:

```bash
wssg new section <name>
```

Dabei wird ein Unterverzeichnis mit diesem Namen angelegt, darin `.wssg/section.yaml` und eine `index.md`. Weitere Seiten in einem Bereich:

```bash
wssg new page <bereich>/<seitenname>
```

Eine Seite im Root:

```bash
wssg new page about
```

`wssg new page` und `wssg new section` verwenden standardmäßig den Prozessor `markdown`. Mit `-p` / `--processor` kann ein anderer Prozessor gesetzt werden.

Jeder Bereich hat eine eigene `.wssg/section.yaml`:

```yaml
name: gallery
title: Gallerie
processor: markdown
order: 10
```

`name` ist der technische Name, `title` erscheint in der Navigation, `processor` gilt als Default für Seiten in diesem Bereich, `order` steuert die Reihenfolge im Menü. Der angezeigte Bereichsname kommt aus `title` in dieser Datei.

# Programmparameter

Globale Flags, gültig für alle Befehle:

| Flag | Bedeutung |
| --- | --- |
| `-r`, `--root` | Site-Root, Default `./` |
| `-v`, `--verbose` | ausführliche Ausgabe |
| `--skip-update-check` | GitHub-Update-Check beim Start überspringen |
| `-h`, `--help` | Hilfe zum aktuellen Befehl |

## Befehle

| Befehl | Bedeutung |
| --- | --- |
| `wssg init <name>` | neue Site anlegen |
| `wssg generate` | Site nach `.wssg/output` erzeugen |
| `wssg serve` | Site erzeugen, beobachten und auf Port 8080 ausliefern |
| `wssg new section <name>` | neuen Bereich anlegen |
| `wssg new page [name]` | neue Markdown-Seite anlegen |
| `wssg version` | Version, Kurzinfo und Lizenzhinweis anzeigen |
| `wssg help` | Hilfe anzeigen |

## Version

```bash
wssg version
```

Die Ausgabe enthält den Programmpfad, Version, Commit und Build-Datum, den Kurztext `Willie's Static Site Generator`, die Projekt-URL und den Hinweis `License: MIT (see LICENSE)`.

## Update Check

Beim Start prüft wssg auf GitHub, ob eine neuere Release existiert. Ist eine neuere Version da, erscheint ein Hinweis mit Link zur Release-Seite.

Schlägt die Prüfung fehl, läuft der Befehl ohne Meldung weiter. Lokale `dev`-Builds überspringen die Prüfung. Mit `--skip-update-check` lässt sich die Prüfung ebenfalls abschalten:

```bash
wssg --skip-update-check version
wssg generate --skip-update-check
```

## Flags der Befehle

| Befehl | Flag | Bedeutung |
| --- | --- | --- |
| `init` | `-f`, `--force` | vorhandenes Verzeichnis verwenden, Konfiguration kann überschrieben werden |
| `generate`, `serve` | `-f`, `--force` | auch unveränderte Ausgaben neu schreiben, Galerie-Thumbnails neu erzeugen |
| `generate`, `serve` | `-c`, `--clear` | Ausgabeverzeichnis vor dem Lauf löschen |
| `new section`, `new page` | `-f`, `--force` | vorhandene Seite oder vorhandenen Bereich überschreiben |
| `new section`, `new page` | `-p`, `--processor` | Prozessor, Default `markdown` |

Beispiele:

```bash
wssg generate -c
wssg serve -r ./example
wssg new section -p gallery fotos
wssg new page -p markdown fotos/info
```

# Site-Einstellungen

In der Datei `.wssg/siteconfig.yaml` stehen die Einstellungen der gesamten Website.

```yaml
baseurl: design_sauber.com
title: Design Sauber
description: Design Sauber, Advertising for everything and everyone
keywords: tutorial basic static website
language: de
font: Tahoma, Verdana, sans-serif
webcontact:
  url: mailto:info@example.com
  title: info@example.com
socialmedia:
  facebook:
    title: FB
    icon: /images/social_fb.png
    url: https://www.facebook.com/wilfried.klaas/
  youtube:
    title: YT
    icon: /images/social_yt.png
    url: https://www.youtube.com/channel/UCg5ZpZJGuLgz4maETfUc9EA
cookiebanner:
  enabled: true
  text: ''
```

Die festen Felder sind `baseurl`, `title`, `description`, `keywords` und `language`. Alle weiteren Schlüssel landen in den User Properties. Im Template greift man auf die Site-Werte so zu:

- `{{.site.Title}}`, `{{.site.Description}}`, `{{.site.Keywords}}`, `{{.site.Language}}`, `{{.site.BaseURL}}`
- `{{.site.UserProperties.font}}`, `{{.site.UserProperties.webcontact.url}}`, `{{.site.UserProperties.socialmedia}}`

Die User Properties gelten auch als Defaults für Bereiche und Seiten. Eine Seite kann solche Werte im Frontmatter überschreiben, zum Beispiel `font`. Die Werte unter `site` bleiben die ursprünglichen Site-Einstellungen.

`baseurl` steht in der Konfiguration und in den Seitenmakros. Das Standardlayout verwendet dieses Feld derzeit nicht für Links.

## Cookiebanner

Mit `cookiebanner` kann ein Banner aktiviert werden. Im Standard ist er abgeschaltet. Ist er aktiv und `text` leer, setzt wssg einen Standardtext. Der Banner kommt über `{{.cbanner}}` ins Layout und erscheint auf jeder Seite, bis der Besucher ihn bestätigt.

Details stehen in der [FAQ](#gibt-es-cookies-und-einen-cookiebanner).

# Generate-Einstellungen

In `.wssg/generate.yaml` stehen Ausgabeordner und URL-Prefix.

```yaml
output: ./.wssg/output
basepath: /
```

`output` ist der Zielordner relativ zum Site-Root. Fehlt der Wert, gilt `./.wssg/output`.

`basepath` darf fehlen. Dann gilt `/`. Für eine Auslieferung unter `https://example.com/demo/` setzt man `basepath: /demo/`. wssg ergänzt fehlende führende und abschließende Schrägstriche. Die erzeugten Navigationslinks, der lokale Server und `{{sitePath "/index.html"}}` im Layout verwenden diesen Prefix. Relative Links wie Galerie-Bilder bleiben unverändert.

`{{sitePath "/images/logo.png"}}` setzt absolute Site-Pfade auf den Basepath. Externe URLs und `mailto:` bleiben unverändert.

Im Example steht zusätzlich ein Block `procmime`. Der Generator wertet diesen Block derzeit nicht aus. Welcher Prozessor läuft, kommt aus dem Frontmatter der Seite oder aus `processor` in der `section.yaml`. Fehlen beide Angaben, gilt `markdown`.

# Seitenaufbau

## Frontmatter für Markdown

Die Markdown-Dateien sollten vor dem Inhalt mit einem Frontmatter-Bereich starten. Dieser beginnt am Anfang der Datei mit `---` und endet ebenfalls mit `---`. Dazwischen stehen Optionen für die aktuelle Seite im YAML-Format:

```yaml
---
name: 'index'
processor: markdown
title: 'Index'
order: 10
---
```

`name`: technischer Name der Seite. Daraus entsteht der HTML-Dateiname, zum Beispiel `about.md` mit `name: about` zu `about.html`. Üblich sind `a-z`, `0-9`, `-` und `_`. Die Namen in einem Bereich sollten eindeutig sein. Am einfachsten entspricht `name` dem Dateinamen ohne `.md`.

`processor`: der Prozessor für diese Seite. Fehlt die Angabe, gilt der Prozessor der Section, sonst `markdown`.

`title`: Seitentitel für die Anzeige, zum Beispiel in Menüs. Hier sind auch Sonderzeichen erlaubt.

`order`: Sortierung der Seiten eines Bereichs. `{{range .pages}}` liefert die Seiten aufsteigend nach diesem Wert. Der absolute Wert spielt keine Rolle. Mit 10, 20, 30 bleibt Platz, später 15 oder 25 einzufügen.

Weitere Parameter dürfen im Frontmatter stehen. Prozessoren lesen ihre eigenen Schlüssel, das Layout und die Seite können sie als Makros verwenden. `about.md` im Example setzt zum Beispiel ein eigenes `font`.

HTML-Dateien nutzen den Prozessor der Section. Ein Frontmatter-Block in einer HTML-Datei würde beim Prozessor `plain` oder `html` mit im Body erscheinen.

## Variablen/Makros für eine Seite

Die Templates nutzen Go-Templates. Groß- und Kleinschreibung ist verbindlich.

`{{.body}}` ist der vom Prozessor erzeugte Seiteninhalt.

`{{.title}}` und `{{.name}}` sind Titel und Name der aktuellen Seite. Dieselben Werte stehen auch als `{{.page.Title}}` und `{{.page.Name}}`.

`{{.site.Title}}`, `{{.site.Description}}`, `{{.site.Keywords}}`, `{{.site.Language}}` und `{{.site.BaseURL}}` kommen aus `siteconfig.yaml`.

Unter `{{.site.UserProperties}}` stehen alle zusätzlichen Site-Schlüssel. Den Font aus der Site-Konfiguration setzt man mit `{{.site.UserProperties.font}}`. Weitere übliche User Properties sind `socialmedia`, `webcontact` und `cookiebanner`. Auf Seitenebene stehen User Properties auch direkt zur Verfügung, zum Beispiel `{{.font}}`.

Für die aktuelle Seite:

- `{{.page.URLPath}}` URL der Seite inklusive Basepath
- `{{.page.Name}}` Name der Seite
- `{{.page.Path}}` Pfad der Quelldatei
- `{{.page.Title}}` Titel der Seite

Für den aktuellen Bereich:

- `{{.section.name}}`
- `{{.section.title}}`
- `{{.section.processor}}`

`{{range .pages}} ... {{end}}` läuft über alle Seiten des aktuellen Bereichs. Innerhalb der Schleife gelten:

- `{{.URLPath}}`
- `{{.Name}}`
- `{{.Path}}`
- `{{.Title}}`

`{{range $id, $el := .sections}} ... {{end}}` läuft über alle Bereiche. Dort gelten `{{.URLPath}}`, `{{.Name}}` und `{{.Title}}`. Die URL eines Bereichs zeigt auf dessen Ordner, zum Beispiel `/gallery/`.

Weitere Layout-Makros:

- `{{.style}}` CSS vom Prozessor, etwa bei Galerien
- `{{.script}}` optionales Script vom Prozessor
- `{{.cbanner}}` Cookiebanner, falls aktiv
- `{{sitePath "/index.html"}}` Pfad mit Basepath

Das Standardlayout blendet die Seitenliste eines Bereichs nur ein, wenn der Bereich mehr als eine Seite hat.

# Prozessoren

Der Default-Prozessor ist `markdown`. `wssg init`, `wssg new page` und `wssg new section` verwenden ihn, solange `-p` fehlt.

## Markdown

`markdown` wandelt Markdown in HTML um. Makros im Markdown werden ausgewertet, danach landet das Ergebnis als `{{.body}}` im Layout.

## Plain und HTML

`plain` und `html` übernehmen den Dateiinhalt unverändert als HTML. Ein Frontmatter-Block in der Datei landet damit ebenfalls im Body. Die HTML-Seiten im Example haben deshalb kein Frontmatter. Makros im Inhalt wertet das Layout aus. Beide Prozessoren verhalten sich gleich. Im Example nutzt der Bereich `html` den Prozessor `plain`, der Bereich `contact` den Prozessor `html`.

Für HTML-Seiten muss die Section oder die Datei einen dieser beiden Prozessoren setzen. Sonst liefe die `.html`-Datei durch den Markdown-Prozessor.

## Gallery

Mit dem Prozessor `gallery` entsteht eine Bildergalerie. Zusätzliche Frontmatter-Parameter:

```yaml
---
name: 'index'
processor: 'gallery'
title: 'Gallerie'
images: 'images'
thumbswidth: 200
crop: true
fluid: false
imageproperties: [description, tags]
imagecontainer: '{{`{{.images}}`}}'
imageentry: '<div style="display: inline-block;overflow: hidden;width:200px;height:280px;padding: 5px 5px 5px 5px;"><a href="{{`{{.source}}`}}"><img src="{{`{{.thumbnail}}`}}" alt="{{`{{.name}}`}}"><p style="margin-top: 8px;">{{`{{.name}}`}}<br/>Beschreibung: {{`{{.description}}`}}<br/>Größe: {{`{{.size}}`}}</p></a></div><br/>'
style: ''
imagelist: [kumpan-electric, balazs-ketyi, ryan-ancill]
listonly: true
---
```

`images`: Ordner mit den Bildern. Relative Angaben gelten vom Ordner der Galerieseite. Absolute Pfade dürfen irgendwo auf der Festplatte liegen. Es wird genau ein Ordner gelesen, ohne weitere Unterordner. Berücksichtigt werden `*.jpeg`, `*.jpg`, `*.bmp` und `*.png`. Dateien mit führendem `.` oder `_` bleiben außen vor. Die verwendeten Bilder kopiert der Prozessor nach `output/<bereich>/images/<seitenname>/`.

`thumbswidth`: Breite der automatisch erzeugten Thumbnails. Default ist 100.

`crop`: bei `true` entstehen quadratische Thumbnails der Breite `thumbswidth`. Bei `false` bleibt das Seitenverhältnis erhalten.

`fluid`: erzeugt eine Galerie mit 3 Spalten. Unter 700 Pixel Breite wird daraus eine Spalte. Ein passendes `imageentry` für die fluide Galerie:

```yaml
imageentry: '<div style="display: inline-block;overflow: hidden;width:{{`{{.thumbswidth}}`}}px;padding: 5px 5px 5px 5px;"><a href="{{`{{.source}}`}}" target="_blank"><img loading="lazy" src="{{`{{.thumbnail}}`}}" alt="{{`{{.name}}`}}"><span>{{`{{.name}}`}}<br/>Beschreibung: {{`{{.description}}`}}<br/>Größe: {{`{{.size}}`}}</span></a></div>'
```

`imageproperties`: optionale Liste zusätzlicher Bildeigenschaften. Beim ersten Lauf entsteht im Seitenordner die Datei `_<seitenname>.props`. Neue Bilder trägt man dort von Hand nach, solange die Datei schon existiert.

```yaml
balazs-ketyi:
  description: Monitor
  tags: Monitor, Arbeitsplatz
brad-neathery:
  description: Mann übt Schrift
  tags: Schreiben, Kamera, Laptop
```

Die Eigenschaften stehen im `imageentry` als Makros zur Verfügung.

`imagecontainer`: optionaler HTML-Rahmen um die Bilderliste. An die Stelle von `.images` kommt die Liste.

`imageentry`: optionales HTML-Template für ein einzelnes Bild. Fehlt der Wert, zeigt der Default Thumbnail, Dateiname und die konfigurierten Properties.

Für jedes Bild wird dieses Template einmal verarbeitet. `{{.title}}` wäre hier weiter der Seitentitel. Bildfelder brauchen die verzögerte Schreibweise:

```
{{`{{.<keyname>}}`}}
```

`keyname` kann sein:

- `.source`: relativer Pfad der kopierten Bilddatei
- `.thumbnail`: relativer Pfad des Thumbnails
- `.name`: Dateiname ohne Pfad und Endung
- `.size`: lesbare Dateigröße, zum Beispiel `10.0 KiB`
- `.sizebytes`: Dateigröße in Bytes
- `.thumbswidth`: gesetzte Thumbnail-Breite
- dazu die Schlüssel aus `imageproperties`

Die fertige Bilderliste steht in der Markdown-Datei unter `{{.images}}`.

`style`: eigenes CSS. Es ersetzt das CSS des Galerie-Prozessors. Die fluide Galerie bringt ein 3-Spalten-CSS mit. Die einfache Galerie liefert von sich aus kein Extra-CSS.

`imagelist`: Dateinamen ohne Endung. In dieser Reihenfolge erscheinen die Bilder. Weitere Bilder folgen danach, außer `listonly` ist `true`.

`listonly`: nur Bilder aus `imagelist` verwenden.

Eine neue Galerie legt man so an:

```bash
wssg new section -p gallery fotos
```

Die erzeugte `index.md` enthält bereits ein Galerie-Frontmatter. Der Bildordner `images` muss daneben liegen oder im Frontmatter angepasst werden.

## Blog

Für einen Blog wird zuerst ein Bereich mit dem Blog-Prozessor erzeugt:

```bash
wssg new section -p blog MyBlog
```

Die `index.md` in `MyBlog` ist die Übersicht der Einträge. Typisches Frontmatter:

```yaml
name: 'index'
processor: 'blog'
title: 'News'
pagination: 3
order: 'desc'
entrytemplate: '{{`{{.content}}`}}'
```

Beim Blog muss die Einstiegsseite `index` heißen. `name` in der `index.md` bleibt deshalb `index`. Den sichtbaren Bereichsnamen setzt man in `.wssg/section.yaml` über `title`.

`pagination` ist die Zahl der Einträge pro Seite. Fehlt der Wert, gilt 1. `order` sortiert nach Erzeugungsdatum: Default und `desc` zeigen den neuesten Eintrag zuerst, `asc` den ältesten zuerst. Jeder Eintrag ist eine eigene Markdown-Datei.

`entrytemplate` formatiert einen einzelnen Eintrag. Ohne Angabe gilt `{{.content}}`.

Beispiel für einen Wechsel aus Bild und Text:

```yaml
entrytemplate: '<div><table><tr><td>{{`{{if .entryeven}}`}}<img src="{{`{{.image}}`}}" height="300"/></td><td>{{`{{.content}}`}}{{`{{else}}`}}{{`{{.content}}`}}</td><td><img src="{{`{{.image}}`}}" height="300"/>{{`{{end}}`}}</td></tr></table></div>'
```

`.content` ist der HTML-Text des Eintrags. `.image` kommt aus dem Frontmatter der Blog-Datei. `.entryeven` ist `true` beim ersten, dritten, fünften Eintrag, weil der Index bei 0 beginnt und gerade Indizes even sind. `.entrynumber` ist dieser laufende Index.

Die doppelte `{{ }}`-Syntax kommt daher, dass das Template zweimal verarbeitet wird: zuerst mit Site- und Seitenwerten, danach noch einmal pro Blogeintrag.

Die `index.md` selbst steuert die Übersicht. Das Example nutzt dafür:

```markdown
{{if .prevPage}} <a href="{{.prevPage}}">zurück</a>{{end}} {{if .nextPage}} <a href="{{.nextPage}}">nächste Seite</a>{{end}} ({{.entryCount}} Einträge)

{{.blogentries}}

{{.actualPage}}/{{.pageCount}}
```

- `{{.blogentries}}` die Einträge der aktuellen Übersichtsseite
- `{{.prevPage}}` / `{{.nextPage}}` Dateinamen wie `index.html` oder `page2.html`
- `{{.actualPage}}` aktuelle Übersichtsseite, beginnend bei 1
- `{{.pageCount}}` Anzahl der Übersichtsseiten
- `{{.entryCount}}` Anzahl aller Einträge

Einen neuen Eintrag erzeugt man mit:

```bash
wssg new page -p blog MyBlog/Blog1
```

Daraus entsteht `MyBlog/Blog1.md`. Frontmatter eines Eintrags:

```yaml
created: 2024-02-18T11:35:12.5003594+01:00
name: 'Blog1'
processor: 'blog'
title: 'Neuer Kunde'
image: '../images/licht.jpg'
```

`created` im Frontmatter ist nur ein Hinweis. Sortierung und das Makro `.created` kommen aus `_content.yaml`. Diese Datei enthält Name und Erzeugungsdatum jedes Eintrags. Zusätzliche Makros für `entrytemplate` gehören ins Frontmatter der jeweiligen Blog-Datei.

Einzelne Blog-Markdown-Dateien erzeugt der Blog-Prozessor nicht als eigene HTML-Seiten. Sichtbar sind nur `index.html` und die paginierten Übersichtsseiten `page1.html`, `page2.html` usw.

# Beispiel

Ein Beispiel liegt im Verzeichnis `example`. Starten vom Repository-Root:

```bash
wssg serve -r ./example
```

oder:

```bash
cd example
wssg generate
wssg serve
```

Im Example sind Startseite, Über-uns-Seite, Galerie, fluide Galerie, Blog, HTML-Bereich und Kontaktseite enthalten.

# FAQ

## Kann ich die Bereiche im Hauptmenü sortieren?

Ohne `order` sortiert wssg die Bereiche nach Namen. Eine eigene Reihenfolge setzt man in `.wssg/section.yaml` jedes Bereichs mit `order`. Der absolute Wert spielt keine Rolle. Mit 10, 20, 30 bleibt Platz für spätere Bereiche.

## Gibt es Cookies und einen Cookiebanner?

Ohne eigene Skripte oder eigenes HTML setzt die erzeugte Seite keine Cookies. Nur ein aktivierter Cookiebanner hinterlässt einen Cookie. Im Standard ist der Banner eingebaut und abgeschaltet. Aktivieren in `.wssg/siteconfig.yaml`:

```yaml
cookiebanner:
  enabled: true
  text: 'Diese Seite verwendet Cookies.'
```

Der Text erscheint am Ende der Seite. Mehr zum Thema: [Cookies](https://www.conductor.com/de/academy/glossar/cookies/). Für Anzeige und Speichern nutzt wssg [cookie-banner](https://github.com/dobarkod/cookie-banner) (MIT, Copyright (C) 2013-2015 Good Code and Cookie Banner contributors). Der Banner erscheint beim ersten Besuch, bis er bestätigt wird.

In jeder Seite steht dann dieses Template:

```html
<script type="text/javascript" id="cookiebanner"
  src="https://cdn.jsdelivr.net/gh/dobarkod/cookie-banner@1.2.2/dist/cookiebanner.min.js"
  data-message="{{.cookiebanner.text}}"></script>
```

Einen eigenen Banner setzt man in `.wssg/layout.html`, indem `{{.cbanner}}` durch eigenen Code ersetzt wird.

## Kann ich Bilder in den Markdown-Dateien verwenden?

Ja. Statische Dateien kopiert wssg unverändert nach `output`. Markdown-Bildpfade schreibt der Generator nicht um. Der Pfad in der Markdown-Datei muss deshalb zur Lage der erzeugten HTML-Datei passen.

Seite im Root, Bild im Ordner `images` des Site-Roots, wie `about.md` im Example:

```markdown
![licht](images/licht.jpg)
```

Seite in einem Bereich, Bild im Site-Root:

```markdown
![licht](../images/licht.jpg)
```

Galerie-Bilder verwaltet der Galerie-Prozessor getrennt über den Schlüssel `images`.

## Kann ich eigene Seiten mit HTML verwenden?

Ja. Lege eine `.html`-Datei an und setze in der Section `processor: plain` oder `processor: html`. Makros wie `{{.page.URLPath}}` oder `{{.site.Description}}` funktionieren dort ebenfalls. Im Example zeigen das `html/index.html` und `contact/index.html`.

## Gibt es auch eine Kontaktseite?

Im Beispiel gibt es eine Kontaktseite auf Basis von [web3forms.com](https://web3forms.com/). Für den Betrieb muss dort ein eigener Access Key eingetragen werden. Einfache Varianten sind `mailto:`-Links:

```html
<a href="mailto:name@example.com">Sende eine E-Mail</a>
```

`mailto:` öffnet den Mailclient des Besuchers. Formulare brauchen ein Backend, das die Anfrage weiterverarbeitet. Viele Anbieter erzeugen dafür eine fertige HTML-Seite.

## Serve meldet einen Fehler in der Galerie, was kann ich tun?

Beispiel:

```text
Error: generator: error processing site: yaml: line 14: mapping values are not allowed in this context
Error: server: error generate site: yaml: line 14: mapping values are not allowed in this context
```

Oft steckt ein Sonderzeichen in einem Property, hier ein Doppelpunkt in `description`:

```yaml
upl-40:
  description: Größen: 7x10cm, 12x12cm, 13x15cm, 17x17cm, 27x30cm
  title: Stoffbeutelchen
```

Den Wert in Anführungszeichen setzen:

```yaml
upl-40:
  description: "Größen: 7x10cm, 12x12cm, 13x15cm, 17x17cm, 27x30cm"
  title: Stoffbeutelchen
```

## Kann ich den Output-Ordner löschen?

Ja. Vor `wssg generate` den Ordner löschen oder `-c` / `--clear` verwenden. Das Flag gilt für `generate` und `serve` und löscht das Ausgabeverzeichnis (Default `.wssg/output`) vor dem Lauf.

Während `wssg serve` darf `output` ebenfalls gelöscht werden. wssg erzeugt die Site dann neu.

Nach Änderungen an `siteconfig.yaml` oder `generate.yaml` muss `serve` neu gestartet werden.

## Kann ich einen eigenen Prozessor bauen?

Mit Go-Erfahrung ja. Zuerst das Projekt forken: [wssg](https://github.com/willie68/wssg).

Prozessoren liegen unter `processors/`, jeder in einem eigenen Unterordner. Am einfachsten `plain` kopieren und umbenennen. In `init()` des Packages wird der Prozessor registriert (`do.ProvideNamedValue`). Damit `init()` läuft, braucht `main.go` im Root einen anonymen Import auf das neue Package. Danach steht der Prozessor unter dem Namen aus `Name()` bereit. Fertige Prozessoren gerne als Pull Request schicken.

## Wie formatiere ich ein Datum in einem Blogeintrag?

Das Erzeugungsdatum steht als `.created` zur Verfügung. Die Rohform ist für die Anzeige ungeeignet, zum Beispiel `2024-02-18 11:35:06.7435846 +0100 CET`. Der Blog-Prozessor bringt dafür `dtFormat` mit:

```
{{ dtFormat .created "Monday, 2.01.06" "de_DE" }}
```

`dtFormat` erwartet drei Parameter: den Zeitstempel, das Go-Layout und das Gebietsschema. Übliche Schemata sind `"en_US"`, `"en_GB"`, `"de_DE"`, `"fr_FR"`, `"es_ES"`. Eine Hilfe zum Layout steht im Anhang.

`dtFormat` gilt in den Markdown-Dateien der Blogeinträge.

## Kann ich aus dem Output ein Docker-Image mit HTTP-Server bauen?

Ja. Im Ordner `.wssg` eine Datei `Dockerfile` anlegen:

```dockerfile
FROM httpd:2.4
COPY ./output/ /usr/local/apache2/htdocs/
```

Im Ordner `.wssg` bauen und starten:

```shell
docker build -t mein-image-httpd .
docker run --name mein-image -p 9080:80 -d mein-image-httpd
```

Die Site ist danach unter `http://localhost:9080` erreichbar. Bei gesetztem `basepath` müssen Image und Server denselben Prefix bedienen, oder `basepath` bleibt `/`.

# Lizenz

wssg steht unter der MIT-Lizenz, siehe `LICENSE`.

Die Lizenztexte der Go-Abhängigkeiten und von cookie-banner liegen in `THIRD_PARTY_LICENSES`. Apache-NOTICE-Texte stehen in `NOTICE`. Release-Archive enthalten diese Dateien.

Die Beispiel-Galeriebilder stammen von Unsplash. Quellen stehen in `example/images/readme.txt`.

# Release

GoReleaser und GitHub Actions:

- Konfiguration: `.goreleaser.yaml`
- Workflow: `.github/workflows/release.yml`
- Trigger: Tag `v*` pushen, zum Beispiel `v0.1.22`

```bash
git tag v0.1.22
git push origin v0.1.22
```

# Anhang

## Go-Datumsformat

| Go layout | Format | Example  | Description     |
| --------- | ------ | -------- | --------------- |
| 2006      | YYYY   | `"2022"` | Four-digit year |
| 06        | YY     | `"22"`   | Two-digit year  |

| Go layout | Format | Example  | Description                                     |
| --------- | ------ | -------- | ----------------------------------------------- |
| January   | MMMM   | `"July"` | Full month name                                 |
| Jan       | MMM    | `"Jul"`  | Three-letter abbreviation of the month          |
| 01        | MM     | `"07"`   | Two-digit month (with a leading 0 if necessary) |
| 1         | M      | `"7"`    | At most two-digit month (without a leading 0)   |

| Go layout | Format | Example     | Description                                                  |
| --------- | ------ | ----------- | ------------------------------------------------------------ |
| Monday    | DDDD   | `"Tuesday"` | Full weekday name                                            |
| Mon       | DDD    | `"Tue"`     | Three-letter abbreviation of the weekday                     |
| 02        | DD     | `"08"`      | Two-digit month day (with a leading 0 if necessary)          |
| _2        | _D     | `" 8"`      | Two-character month day with a leading space if necessary    |
| 2         | D      | `"8"`       | At most two-digit month day (without a leading 0)            |
| 002       | ddd    | `"074"`     | Three-digit day of the year (with a leading 0 if necessary)  |
| __2       | __d    | `" 74"`     | Three-character day of the year with a leading spaces if necessary |

### Time format

| Go layout | Format | Example | Description                                               |
| --------- | ------ | ------- | --------------------------------------------------------- |
| 15        | hh     | `"17"`  | Two-digit 24h format hour                                 |
| 03        | hh     | `"05"`  | Two digit 12h format hour (with a leading 0 if necessary) |
| 3         | h      | `"5"`   | At most two-digit 12h format hour (without a leading 0)   |
| PM        | am/pm  | `"AM"`  | AM/PM mark (uppercase)                                    |
| pm        | am/pm  | `"am"`  | AM/PM mark (lowercase)                                    |

| Go layout | Format | Example | Description                                      |
| --------- | ------ | ------- | ------------------------------------------------ |
| 04        | mm     | `"07"`  | Two-digit minute (with a leading 0 if necessary) |
| 4         | m      | `"7"`   | At most two-digit minute (without a leading 0)   |

| Go layout              | Format | Example        | Description                                      |
| ---------------------- | ------ | -------------- | ------------------------------------------------ |
| 05                     | ss     | `"09"`         | Two-digit second (with a leading 0 if necessary) |
| 5                      | s      | `"9"`          | At most two-digit second (without a leading 0)   |
| .0, .00, …, .000000000 | .s     | `".126284000"` | A fractional second (trailing zeros included)    |
| .9, .99, …, .999999999 | .s     | `".126284"`    | A fractional second (trailing zeros omitted)     |

### Time zone format

| Go layout | Format         | Example       | Description                                                  |
| --------- | -------------- | ------------- | ------------------------------------------------------------ |
| MST       | TTT            | `"CEST"`      | Abbreviation of the time zone                                |
| -070000   | ±hhmmss        | `"+010000"`   | Numeric time zone offset with hours, minutes, and seconds    |
| -07:00:00 | ±hh:mm:ss      | `"+01:00:00"` | Numeric time zone offset with hours, minutes, and seconds separated by colons |
| -0700     | ±hhmm          | `"+0100"`     | Numeric time zone offset with hours and minutes              |
| -07:00    | ±hh:mm         | `"+01:00"`    | Numeric time zone offset with hours and minutes separated by colons |
| -07       | ±hh            | `"+01"`       | Numeric time zone offset with hours                          |
| Z070000   | Z or ±hhmmss   | `"+010000"`   | Like -070000 but prints `"Z"` instead of `"+000000"` for the UTC zone (ISO 8601 behavior) |
| Z07:00:00 | Z or ±hh:mm:ss | `"+01:00:00"` | Like -07:00:00 but prints `"Z"` instead of `"+00:00:00"` for the UTC zone (ISO 8601 behavior) |
| Z0700     | Z or ±hhmm     | `"+0100"`     | Like -0700 but prints `"Z"` instead of `"+0000"` for the UTC zone (ISO 8601 behavior) |
| Z07:00    | Z or ±hh:mm    | `"+01:00"`    | Like -07:00 but prints `"Z"` instead of `"+00:00"` for the UTC zone (ISO 8601 behavior) |
| Z07       | Z or ±hh       | `"+01"`       | Like -07 but prints `"Z"` instead of `"+00"` for the UTC zone (ISO 8601 behavior) |
