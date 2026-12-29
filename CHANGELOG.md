# Änderungen

## Unveröffentlicht

- Hochkant aufgenommene Handyfotos werden beim Verkleinern richtig gedreht, statt in voller Größe ausgeliefert zu werden.

## 0.2.0

- Verwaltung mit dem Designsystem aus dem Baukasten 0.14.1. Zustände sind normaler Text mit einem kleinen Zeichen davor, ohne farbige Schrift und Blasen. Die Website selbst sieht aus wie bisher.
- Im Editor stehen Veröffentlichen, Eigenschaften, Menü und Medien rechts in eigenen Karten, Veröffentlichen zuerst.
- Medien, Weiterleitungen, Personen, Versionen und Einstellungen neu geordnet, mit beschrifteten Feldern.
- Vor dem Löschen fragt ein Dialog der Seite statt des Browsers.

## 0.1.0

- Aussehen wie Nexora: warmes Hellgrau, helle Seitenleiste, runde Ecken. Schwarz bleibt der Akzent, die Linien-Symbole bleiben. Grauweiß, Reinweiß und Dunkel sind wieder wählbar.
- Anmeldung, eigene Konten und die Sperre der Verwaltung kommen aus dem gemeinsamen Baustein github.com/Dschonas04/baukasten (sso), nicht mehr als eigene Kopie.
- Aussehen und Bedienung wie Nexora: Seitenleiste links (einklappen mit Strg+\, Breite ziehen), Grundton grau, weiß oder dunkel und Akzentfarbe im Kontomenü.
- Sicherheit: Die SSO-Einstellung hat einen Leser für Prüfung und Speichern und lehnt Unlesbares ab.
- Doppelte id im Seitengerüst behoben.
- Rollen Autor und Redaktion, Zeitplan, Weiterleitungen, Sprachen, drei Designs, RSS, statischer Export.
- Editor mit Bausteinen und Vorschau, Bildbreiten, Versionsvergleich.
- Eine alte Version zu holen ändert die Website erst mit dem Speichern, der Verfasser bleibt erhalten.
- Sicherheit: Die Sperre der Verwaltung wartet weder auf den Browser noch auf den Anbieter und hat eine Zeitgrenze.
- Sicherheit: Änderungen an Konten, Rollen und Anmeldung laufen nacheinander, Prüfung und Schreiben unter einer Sperre.
- Sicherheit: Mit einem Konto enden seine Rechte; geprüft wird erst, wenn die Anfrage vollständig da ist.
- Sicherheit: Admin wird man nur mit dem Einrichtungscode oder über `PAGR_ADMIN`, nicht durch die erste Anmeldung. Kennungen von eigenen Konten und SSO sind getrennt.
- Oberfläche überarbeitet: Kopfzeile, Tabellen und Felder am Handy, Anmeldeseite in den Farben der App.
- Logo auf der Anmeldeseite wird wieder ausgeliefert, der Hinweis zur Ersteinrichtung stimmt.
- Sicherheit: Anmeldung, Konten und Verwaltung nur noch für Admins.
- Seiten und Beiträge in Markdown (GFM, ohne rohes HTML), Pfade aus dem Titel, Entwurf und Veröffentlichen, Vorschau für Entwürfe.
- Versionen: jede gespeicherte Fassung, die letzten 50 je Seite, mit Zurückholen.
- Medienbibliothek: Bilder, PDF, Video, Audio, ZIP bis 64 MB; SVG und HTML werden abgelehnt. Einfügen per Klick im Editor.
- Menü aus Seiten, Beitragsliste unter `/beitraege` oder per `[beitraege]`, Sitemap, robots.txt, Beschreibung und Open Graph.
- Redaktion unter `/admin` hinter der Anmeldung (Keycloak oder eigene Konten), Website öffentlich.
- Grundgerüst: Server mit Startseite, /healthz und /api/version, Schemaentwurf, Docker, Prüfung in GitHub Actions.
