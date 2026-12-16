# Orbithek-Benutzerhandbuch

Dieses Handbuch erklärt die Arbeit mit Orbithek: Seiten lesen und schreiben, Aufgaben verfolgen, zusammenarbeiten und Informationen finden. Es beschreibt die Funktionen so, wie die Oberfläche sie zeigt. Einige Funktionen stehen nur zur Verfügung, wenn die Administration sie eingeschaltet hat; dies ist jeweils vermerkt.

> [!NOTE]
> Man öffnet dieses Handbuch jederzeit über das Menü des Profilbilds oben rechts: **Handbuch**. Die Sprachlinks über dem Text wechseln zwischen Deutsch und Englisch.

## Grundbegriffe

### Räume, Einträge und Typen

Alles, was in Orbithek geschrieben wird, ist ein **Eintrag**: eine Wiki-Seite, eine Aufgabe, eine Entscheidung, ein Sitzungsprotokoll. Woraus ein Eintrag besteht, legt sein **Typ** fest. Ein Typ bestimmt die Felder des Eintrags (zum Beispiel *assignee*, *due* oder *priority*), ob er einen Text hat und ob er einen **Workflow** mit Status wie *open* und *done* durchläuft. Seiten und Aufgaben sind deshalb keine getrennten Systeme, sondern Einträge unterschiedlicher Typen. Ein Typ gehört der ganzen Installation oder einem Raum: Die eigenen Typen eines Raums werden nur für Einträge in diesem Raum verwendet.

Einträge liegen in **Räumen**. Ein Raum enthält die Arbeit eines Teams, eines Projekts oder eines Themas. Jeder Raum hat einen kurzen **Schlüssel** in Grossbuchstaben, etwa `PLAT`; jeder Eintrag darin hat einen Schlüssel aus dem Raumschlüssel und einer Nummer, etwa `PLAT-12`. Seiten bilden einen Baum: Jeder Eintrag hat höchstens eine übergeordnete Seite.

### Rollen und Zugriff

Was man in einem Raum tun darf, hängt von der dortigen **Rolle** ab:

| Rolle | Was sie erlaubt |
| --- | --- |
| Leserecht | Einträge des Raums lesen, kommentieren, persönliche Notizen anlegen. |
| Bearbeitungsrecht | Zusätzlich Einträge erstellen, bearbeiten, verschieben und löschen. |
| Raumadministration | Zusätzlich Rollen im Raum vergeben und seine Einstellungen ändern. |

Die Administration der Installation hat in jedem Raum die Rechte der Raumadministration und verwaltet zudem Typen, Benutzer und die Servereinstellungen. Für einzelne Seiten lässt sich der Zugriff weiter einschränken (siehe *Inhalte schützen*); über die Raumrolle hinaus wird er nie erweitert. Was man nicht lesen darf, erscheint nirgends, weder in Suchergebnissen noch in Listen oder Zählungen.

## Erste Schritte

### Anmelden

Die Anmeldung erfolgt mit Benutzername und Passwort oder per Single Sign-on, sofern die Organisation es eingerichtet hat. Sind Selbstregistrierungen erlaubt, sendet **Konto beantragen** auf der Anmeldeseite einen Antrag, den die Administration bewilligt. Die Seite antwortet gleich, ob der Benutzername frei oder bereits vergeben ist, damit sie niemandem verrät, wer ein Konto hat; ein Antrag für einen vergebenen Benutzernamen wird nicht aufbewahrt, bei ausbleibender Antwort fragt man bei der Administration nach. Wird eine Anmeldung per Single Sign-on abgewiesen, weil sie mit keinem Konto hier verknüpft ist, meldet man sich mit dem Passwort an.

Um sich mit einem Konto bei einem von der Organisation eingerichteten Anbieter anzumelden, verknüpft man es einmal: unter **Konto** im Abschnitt **Anmeldung mit anderen Konten** das Passwort eingeben und **Verknüpfen** wählen; der Anbieter verlangt die Anmeldung dort und leitet zurück. Danach meldet jenes Konto einen am bestehenden Konto an. Sind Kalender anderer Dienste erlaubt, bietet ein verknüpftes Google-Konto **Kalender dieses Kontos anzeigen** an: Google schlägt dasselbe Konto vor und fragt, ob seine Kalender gelesen werden dürfen; danach wählt man, welche Kalender im Kalender des Wikis erscheinen. Kalender von Apple verbindet man im Kalender unter **Andere Kalender**, mit einem app-spezifischen Passwort. **Verknüpfung lösen** beendet die Verknüpfung; ein Konto ohne Passwort behält seinen einzigen Anmeldeweg. Ein Konto beim Anbieter ist mit nur einem Konto hier verknüpft; hat es bereits ein eigenes Konto, entfernt die Administration diese Verknüpfung zuerst in der Benutzerliste unter **Administration**. Bei vergessenem Passwort fordert man einen Link zum Zurücksetzen per E-Mail an; damit wählt man ein neues Passwort, und die übrigen Sitzungen werden beendet.

### Die obere Leiste {#top-bar}

Die Leiste oben auf jeder Seite enthält von links nach rechts:

![Die Module hinter den neun Punkten](img/de/modules.png "35 right")

- **Neun Punkte** (Module): öffnet den Modulwechsler mit Räume, Erstellen, Planung, Mein Journal, Kommentare, Album, Whiteboards, Sternenkarte, KI-Zugang, Governance, Konto und, für die Administration, Administration.
- **Startseite**, **Zurück** und **Vorwärts**.
  Eine über einen Link geöffnete Seite beginnt oben; **Zurück** und **Vorwärts** führen an die Stelle der vorherigen Seite zurück, an der man war, und eine Seite, die nach einer Änderung oder mit einem Eintrag daneben neu gezeichnet wird, bleibt an ihrer Stelle.
- Das **Logo**, das ebenfalls zur Startseite führt.
- Das **Suchfeld**.
- **+ Neu**: erstellt eine Seite oder einen Eintrag am aktuellen Ort.
- **Heute**: die eigene Tagesnotiz von heute (Alt+Shift+D); siehe *Tagesnotizen*. Auf einem schmalen Bildschirm steht es als **Mein Journal** im Modulwechsler.
- Die **Glocke**: die Benachrichtigungen, mit der Anzahl ungelesener.
- **DE** und **EN**: die Sprache der Oberfläche.
  Lässt sich etwas nicht ausführen, sagt die Oberfläche in Ihrer Sprache, um welche Art von Fehler es sich handelt — nicht angenommen, nicht erlaubt, nicht gefunden — und fügt die Angabe des Servers an; diese ist englisch und nennt Personen mit ihrem Benutzernamen.
  Eine Rückfrage der Oberfläche — vor dem Löschen, vor dem Entziehen eines Rechts, für eine Zeile Text — öffnet sich als eigenes kleines Fenster: seine Schaltfläche heisst nach dem, was sie tut — **Löschen**, **Sperren**, **Umbenennen** — und ist rot, wo sich das nicht rückgängig machen lässt; die Schaltfläche oder **Enter** führt aus, **Abbrechen** oder die Escape-Taste lässt alles, wie es war.
  Was getippt und noch nicht abgeschickt ist — ein halb geschriebener Kommentar — bleibt stehen, wenn die Seite nach einer anderen Änderung neu gezeichnet wird, etwa nach dem Hinzufügen eines Labels.
- Den Umschalter für **hellen und dunklen Modus**.
- Den **Lesemodus** (Ctrl+Shift+F, F11): Die Seite füllt den Bildschirm; Esc beendet ihn.
- Das **Profilbild** oder die Initialen: öffnet das Kontomenü mit *Konto und Passwort*, *KI-Zugang*, *Handbuch*, *Administration* (nur für die Administration) und *Abmelden*.

Der Tab des Browsers nennt zuerst, was er zeigt, und dann die Instanz, zum Beispiel *Runbook – ACME*; so lassen sich mehrere Tabs derselben Instanz unterscheiden.

### Die Startseite {#start-page}

Die Startseite begrüsst mit dem Anzeigenamen (siehe *Das eigene Konto*), zeigt die Anzahl Seiten, Aufgaben und Bilder und bietet einen Schnellzugriff auf die Sternenkarte, die **Räume** (die Übersicht der eigenen Räume, auch über den Modulwechsler erreichbar), die eigenen Aufgaben unter **Planung**, Benachrichtigungen, das Album, die Whiteboards, den KI-Zugang und am Ende auf **Mein Journal** (die Tagesnotiz von heute, mit dem heutigen Datum) und gleich daneben **Meine Notizen** (die persönlichen Notizen).
Zeigt man mit der Maus auf eine Kachel, erscheint eine kurze Erklärung, was sie bietet.
Unter den Kacheln listet **Zuletzt erstellt oder geändert** die Einträge der eigenen Räume, die zuletzt erstellt oder geändert wurden, die neuesten zuerst: zehn Zeilen mit Titel, Typ, Raum und Zeitpunkt der Änderung, und mit **Mehr anzeigen** jeweils zehn weitere. Als Änderung zählen Inhalt, Felder, Status, Labels, Verschieben, Kommentare und Dateien; aufgeführt wird nur, was man lesen darf. Der Umschalter **Alle** | **Durch mich** beschränkt die Liste auf Einträge, die man selbst erstellt oder irgendwann geändert hat; die Wahl merkt sich der Browser.
Die Raumübersicht zeigt die eigenen Räume als Kacheln oder als Liste; ein Stern markiert einen Raum als Favorit. Eine Kachel oder Zeile lässt sich vor oder hinter eine andere ziehen, um die Räume in eine eigene Reihenfolge zu bringen; mit Ctrl+Shift und einer Pfeiltaste rückt der fokussierte Raum um einen Platz. Auf einem Touch-Bildschirm zeigt **Anordnen** an jedem Raum zwei Pfeile, die ihn um einen Platz verschieben; **Reihenfolge zurücksetzen** kehrt zur Reihenfolge zurück, in der die Räume kommen. Die Reihenfolge wird mit dem eigenen Konto gespeichert, gilt auf jedem Gerät, und jede Auswahl eines Raums folgt ihr. Favoriten bleiben zuerst, ein Raum rückt also unter den Favoriten oder unter den übrigen. Gibt es noch keine Räume, findet die Administration auf der Startseite die ersten Schritte: einen Raum erstellen, mit den Vorlagen Typen hinzufügen (Seite, Aufgabe, Entscheidung, Tagesnotiz) und Personen eine Rolle geben.

Wo die Administration es erlaubt, beantragt jede Person, die keine Räume erstellen darf, mit **Raum beantragen** in der Raumübersicht einen Raum: einen vorgeschlagenen Schlüssel aus Grossbuchstaben und Ziffern, einen Namen und wofür der Raum dient, dann **Antrag senden**. Über jeden Antrag entscheidet die Administration; sie kann einen anderen Schlüssel wählen. Ein genehmigter Antrag erstellt den Raum und gibt Ihnen darin die Raumadministration, sodass Sie Ihrem Team die Rollen selbst vergeben. Unter dem Formular stehen Ihre Anträge mit dem, was aus ihnen wurde: wartend (**Zurückziehen** nimmt einen Antrag zurück), genehmigt mit einem Link zum Raum, abgelehnt mit der Begründung der Administration oder zurückgezogen. Standardmässig warten höchstens drei Ihrer Anträge gleichzeitig.
Genehmigt oder lehnt die Administration Ihren Antrag ab, erfahren Sie es in Ihren Benachrichtigungen, mit einem Link zum Raum oder zu Ihren Anträgen; haben Sie einen Nachrichtenkanal festgelegt, bringt die Zusammenfassung es auch dorthin.

![Die Kacheln der Startseite](img/de/home.png)

Jede Kachel trägt das Symbol ihres Moduls, dasselbe wie hinter den neun Punkten:

![](img/icons/starmap.png "5 left")

**Sternenkarte**: die eigenen Räume als Karte der Zusammenhänge.

![](img/icons/spaces.png "5 left")

**Räume**: die Übersicht der eigenen Räume.

![](img/icons/tasks.png "5 left")

**Planung**: offene Arbeit in den eigenen Räumen.

![](img/icons/notes.png "5 left")

**Benachrichtigungen**: was sich an Beobachtetem geändert hat.

![](img/icons/conversations.png "5 left")

**Unterhaltungen**: Ihre Direktnachrichten.

![](img/icons/album.png "5 left")

**Album**: Bilder, Zeichnungen und Videos.

![](img/icons/whiteboards.png "5 left")

**Whiteboards**: gemeinsam und live zeichnen.

![](img/icons/mcp.png "5 left")

**KI-Zugang**: einen KI-Assistenten verbinden.

![](img/icons/today.png "5 left")

**Mein Journal**: die Tagesnotiz von heute.

![](img/icons/my-notes.png "5 left")

**Meine Notizen**: die persönlichen Notizen.

## Seiten und Einträge

### Eine Seite oder einen Eintrag erstellen

Man wählt **+ Neu** in der oberen Leiste oder **Neue Seite** in einem Raum. Die Erstellungsansicht fragt nach Raum, Typ und Titel und legt den neuen Eintrag unterhalb der Seite an, von der man kam. Hat diese Seite einen Text, zeigt **und in dessen Text angezeigt, am Ende** den neuen Eintrag im selben Schritt auch dort an. Auf einer Seite erstellt **Neue Unterseite** eine Seite darunter. Hat ein Typ einen Starttext, beginnt ein neuer Eintrag damit; nummeriert der Typ Überschriften, beginnt der neue Eintrag mit nummerierten Überschriften. Im Starttext steht eine Zeile `[toc]` für ein Inhaltsverzeichnis und `[toc:2]` für eines bis zu Überschriften der Ebene 2; eine Zeile `[children]` steht für eine Unterseiten-Liste; `[children:3]` oder `[children:all]` legt deren Tiefe fest, und `[children:all without task, decision]` blendet zusätzlich Typen aus. Die eigenen Typen eines Raums werden nur angeboten, wenn dieser Raum gewählt ist.

### Einen Eintrag lesen

Ein Eintrag zeigt Titel, Schlüssel, Typ und Status sowie seinen Text. Die Seitenleiste **Zu diesem Eintrag** enthält die Angaben:

![Eine Seite mit ihrem Text, ihren Details und ihren Kommentaren](img/de/page.png)

- **Eigner und Details**: die Felder des Eintrags, bearbeitbar für alle mit Bearbeitungsrecht.
- **Status**: der aktuelle Status und die möglichen Übergänge (**Status ändern**).
- **Labels**, **Beziehungen** und **Dateien**.
- **Zugriff**: wer lesen und bearbeiten darf.
- **Verlauf**: jede Änderung des Eintrags.

Über dem Text stehen **Exportieren** und **Beobachten** zur Verfügung; die Kommentare folgen unter dem Text.

**Teilen** zeigt den Link des Eintrags, um ihn per Chat oder E-Mail weiterzugeben: **Link kopieren** kopiert ihn, **Per E-Mail senden** öffnet eine neue E-Mail mit dem Titel als Betreff und dem Link im Text, und **Teilen…** übergibt den Link, wo das Gerät es anbietet, einer App wie einem Messenger. Wo der Browser nicht kopieren kann, bleibt der Link markiert und wird mit Ctrl+C kopiert. Der Link öffnet den Eintrag nur für Personen, die ihn lesen dürfen; wer nicht angemeldet ist, meldet sich zuerst an, auch über Single Sign-on, und sieht danach den Eintrag. Er funktioniert weiter, wenn der Eintrag in einen anderen Raum verschoben wird.

Der Abschnitt **Zusammenhang** in der Seitenleiste zeigt, was zum Eintrag gehört, ohne in ihm zu stehen: unter **Verwiesen von** die Einträge, die ihn erwähnen, einbetten, verlinken oder mit ihm in Beziehung stehen, jeweils mit dem Satz, in dem die Erwähnung oder der Link steht; unter **Mit gleichen Labels** die Einträge mit seinen Labels, die mit den meisten gemeinsamen zuerst; und unter **In Tagesnotizen** die eigenen Tagesnotizen, die ihn nennen. Es erscheinen nur Einträge, die man lesen darf, und jede Liste zeigt ihre ersten Einträge.

Shift+Klick auf einen Link zu einem anderen Eintrag, oder **Daneben** bei einem Eintrag des Zusammenhangs, öffnet diesen Eintrag in einem Bereich neben dem aktuellen: Man liest ihn dort und bearbeitet seinen Text mit **Bearbeiten**, wenn man darf. Die Adresse behält den Eintrag daneben, so lässt sich das Paar teilen und kommt mit **Zurück** wieder. **Für sich öffnen** zeigt ihn als Seite; Esc oder das × schliesst den Bereich. Auf dem Telefon folgt der Bereich unter der Seite.

### Einen Text bearbeiten

Mit **Bearbeiten** wird der Text bearbeitet, mit **Fertig** abgeschlossen. Änderungen werden laufend gespeichert; die Statuszeile zeigt *Wird gespeichert…* und danach *Alle Änderungen gespeichert.* Die Werkzeugleiste bietet:

- die Blockart: Absatz, Überschrift 1 bis 3, Aufzählungspunkt, nummerierter Punkt, Aufgabe, Zitat, Codeblock sowie Info-, Hinweis-, Warn-, Tipp- und Fehlerbox;
- **Listenpunkt einrücken (Tab)** und **Listenpunkt eine Ebene höher (Shift+Tab)**: Eine Liste enthält Listen. Tab rückt einen Aufzählungspunkt, einen nummerierten Punkt oder eine Aufgabe eine Ebene unter den Punkt davor, Shift+Tab eine Ebene höher, bis zu sechs Ebenen; mehrere markierte Punkte rücken gemeinsam. Nummerierte Punkte zählen auf jeder Ebene für sich. Enter behält die Ebene, und Enter auf einem leeren Punkt rückt ihn eine Ebene höher. In einer Liste verlässt Tab den Text nicht. Listen behalten ihre Ebenen, wenn Markdown eingefügt oder importiert wird, und in den Exporten als PDF, Word und Markdown;
- Fett, Kursiv, Unterstreichen, Durchstreichen, Hervorheben, Code im Text und Ausrichtung;
- **Schriftfarbe** und **Grösse** für den Text eines Absatzes, einer Überschrift, eines Listenpunkts, einer Aufgabe, eines Zitats oder einer Box: den markierten Text oder das, was man am Cursor als Nächstes tippt; ein Codeblock behält Farbe und Grösse des Textes;
- **Link** (Ctrl+K): eine Webadresse oder eine Seite bzw. Aufgabe, gesucht nach ihrem Titel;
- **Erwähnen** (@): eine Person oder einen Eintrag;
- Slash-Befehle (/): Ein Schrägstrich am Zeilenanfang oder nach einem Leerzeichen listet die Blockarten und alles, was **Einfügen…** anbietet; die danach getippten Buchstaben schränken die Liste ein, auch nach den eigenen Namen des Editors wie `/table`, `/toc` oder `/h2`. Pfeiltasten wählen, Enter oder Tab übernimmt den Eintrag, Esc lässt den Schrägstrich als Text stehen. Was eingefügt wird, tritt an die Stelle der leeren Zeile, in die der Schrägstrich getippt wurde. Passt nichts, bleibt der Schrägstrich Text;
- **Überschriften nummerieren** (1.1): nummeriert die Überschriften des ganzen Texts nach ihrer Ebene (siehe unten);
- **Rückgängig** und **Wiederholen**.

Auf einem Telefon bleibt die Leiste einzeilig: Man wischt sie seitwärts, um ihre übrigen Schaltflächen zu erreichen.

**Überschriften nummerieren** nummeriert jede Überschrift nach ihrer Ebene: 1, 1.1, 1.1.1.
Die Nummern folgen den Überschriften, wenn sie hinzukommen, verschoben oder entfernt werden; nichts muss von Hand nummeriert werden.
Die höchste Überschriftenebene, die der Text verwendet, zählt als erste, sodass ein Text, der mit Überschrift 2 beginnt, seine Überschriften der Ebene 2 mit 1, 2, 3 nummeriert; eine übersprungene Ebene zählt als 0, etwa in 1.0.1, und Überschriften ohne Text werden nicht gezählt.
Das Inhaltsverzeichnis zeigt dieselben Nummern, ebenso das Word-Dokument, die als PDF gedruckte Seite und der Markdown-Export.
Die Überschriften eines Eintrags, dessen Inhalt allein eingebettet ist, zählen wie die des Texts und erhalten seine Nummern; ein vollständig eingebetteter Eintrag behält seine eigenen.
Ein erneuter Klick auf die Schaltfläche entfernt die Nummern aus dem Text und aus dem Inhaltsverzeichnis.
Ein Typ kann festlegen, dass seine neuen Einträge nummeriert beginnen (siehe *Typen* unter Administration); jeder Eintrag kann dies weiterhin ausschalten, und bereits angelegte Einträge behalten ihre eigene Einstellung.
Die Einstellung gehört zum Text und wird sofort für alle gespeichert, die ihn lesen; der Verlauf hält sie als Version des Texts fest.
Überschriften in einem geschützten Abschnitt, den man nicht lesen darf, sind nicht sichtbar und werden bei den Nummern nicht mitgezählt.

Eingefügtes Markdown wird zu formatiertem Text; eine Tabelle behält die Formatierung ihrer Zellen. Ctrl+Shift+V fügt stattdessen reinen Text ein.

Hat kein Eintrag den Titel, den man nach @ oder als Adresse eines Links tippt, bietet die Liste *«Titel» erstellen als …* an. Der Dialog **Erstellen und erwähnen** fragt nach dem Typ (dem Seitentyp des Raums, wenn man keinen anderen wählt) und dem Raum (dem Raum des bearbeiteten Texts, wenn man keinen anderen wählt); eine Seite im selben Raum kommt unter die bearbeitete Seite und ist wie diese geschützt; aus einer Tagesnotiz kommt sie zuoberst in den Raum. Der neue Eintrag wird dort erwähnt, wo man getippt hat. Typen mit Pflichtfeldern erstellt man stattdessen mit **+ Neu**. Darf man in einem Raum nichts erstellen oder ist der Speicher fast voll, sagt es der Dialog, und es wird nichts erstellt.

### Inhalte einfügen

Das Menü **Einfügen…** fügt Blöcke nach dem Cursor ein:

- **Tabelle**, **Trennlinie**, **Inhaltsverzeichnis**, **Bildverzeichnis**, **Tabellenverzeichnis** und **Unterseiten**;
- **Bild**, **Video**, **Zeichnung**, ein Bild **Aus dem Album** oder ein **Kopiertes Bild**;
- **Tondatei** und **Ton aufnehmen**: ein Ton, der im Text abgespielt wird (siehe unten);
- **Eintrag einbetten…**: zeigt einen anderen Eintrag vollständig im Text;
- **Inhalt eines Eintrags einbetten…**: zeigt nur den Text des anderen Eintrags, ohne Titel, Typ, Status und Felder, sodass er sich wie ein Teil des eigenen Textes liest;
- **Neue Aufgabe…** (wird unter der Seite angelegt und als Link oder vollständig gezeigt) und **Aufgabenliste…** (alle Aufgaben mit einem Label oder das Ergebnis einer Abfrage);
- **Ansicht von Einträgen…**: die Einträge eines Typs als Tabelle, Galerie oder Liste, gruppiert nach einem Feld (siehe *Ansichten von Einträgen*);
- **Foliensatz…**: die Bilder eines Album-Ordners als Folien, die man im Text durchblättert und von dort präsentiert (siehe *Foliensatz in einem Text*);
- **Sternenkarte…**: eine Sternenkarte im Text, eingegrenzt nach Wahl (siehe *Sternenkarte im Text*);
- **Suchfeld…**: eine Suche im Text, eingegrenzt auf einen Raum oder auf eine Seite und ihre Unterseiten sowie auf ein Label und einen Typ (siehe *Suchfeld im Text*);
- **Markdown einfügen…** und **Markdown-Datei aus einem Repository…** (sofern eingeschaltet);
- BPMN-Diagramme sowie Prozesse, Formulare, Entscheidungen, Startformulare und Architekturskizzen einer Prozess-Engine (siehe *Prozess-Engines*).

Bilder lassen sich links oder rechts mit Text daneben oder zentriert platzieren und durch Ziehen in der Grösse ändern; eine Bildunterschrift nummeriert sie im Bildverzeichnis.

**Inhaltsverzeichnis** fragt zuerst, wie tief es die Überschriften listet: unter **Tiefe** **Nur Überschrift 1**, **Überschriften 1 bis 2** oder **Überschriften 1 bis 3 (alle)**. Beim Bearbeiten steht dieselbe Wahl am Inhaltsverzeichnis selbst und ändert es jederzeit. Die Exporte nach Word, PDF und Markdown listen dieselben Überschriften.

Ein eingebetteter Eintrag zeigt entweder **Den ganzen Eintrag** oder **Nur den Inhalt**; beim Bearbeiten wechselt die Wahl **Zeigt** an der Einbettung zwischen beiden, und eine schmale Zeile nennt den Eintrag, dessen Inhalt gezeigt wird. Lesende sehen den Inhalt dann genau so, als wäre er direkt in der Seite geschrieben: ohne Rahmen und Namen, mit denselben Abständen und Schriften, und Inhaltsverzeichnis, Bildverzeichnis und Tabellenverzeichnis der Seite zählen seine Überschriften, Bilder und Tabellen wie die eigenen. Der Inhalt bleibt der des anderen Eintrags: Er ist immer aktuell, lässt sich nicht an Ort und Stelle bearbeiten und zeigt allen nur, was sie lesen dürfen. Wer den Eintrag nicht lesen darf, sieht wie bei einer vollständigen Einbettung, dass dort ein Eintrag verborgen ist. Die Exporte schreiben den Inhalt ebenso allein.

**Unterseiten** listet die Seiten unter der Seite auf, jede verlinkt, in der Reihenfolge des Seitenbaums und nur jene, die man lesen darf. Die Liste fragt zuerst, wie tief sie reicht: unter **Tiefe** **1 Ebene** (Standard), **2 Ebenen** bis **5 Ebenen** oder **Alle Ebenen**; unter **Gezeigte Typen** ist jeder Typ des Raums angekreuzt, und ein nicht angekreuzter Typ wird ausgeblendet. Beim Bearbeiten steht dieselbe Wahl neben dem Titel und ändert sie jederzeit. Jede tiefere Seite steht eingerückt unter ihrer übergeordneten Seite. Daneben zeigt **Typen** *alle* oder welche Typen die Liste ausblendet; ein Klick öffnet für jeden Typ des Raums ein Kästchen, und wer eines abwählt, blendet dessen Einträge aus, etwa die Aufgaben unter einer Projektseite. Die Seiten unter einem ausgeblendeten Eintrag rücken an dessen Stelle und Ebene, sodass eine Seite unter einer Aufgabe weiterhin erscheint; sie nennt den Eintrag, unter dem sie steht, etwa *(unter Sitzung)*. Eine sehr lange Liste zeigt nur ihre ersten Seiten, die oberen Ebenen vollständig, und weist darauf hin, dass es weitere gibt. Exporte nach Word, PDF und Markdown listen die Seiten bis zur selben Tiefe auf.

Ein Ton wird im Text mit dem Player des Browsers und einer Beschriftung abgespielt, etwa eine Aufnahme, die man in eine Seite, einen Task oder die Tagesnotiz unter **Heute** spricht. **Tondatei** lädt eine Datei hoch (WebM, Ogg, M4A, MP3 oder WAV); **Ton aufnehmen** öffnet ein Fenster, das sofort aufnimmt, **Beenden und anhängen** setzt die Aufnahme an der Stelle des Cursors in den Text, **Abbrechen** verwirft sie. Die Aufnahme ist zugleich eine Datei des Eintrags. **Entfernen** nimmt den Ton aus dem Text. Spielt ihn keine andere Stelle im Text ab, fragt der Editor, ob auch die Datei gelöscht werden soll, damit keine Aufnahme unbemerkt zurückbleibt: **Entfernen und Datei löschen** vernichtet sie und lässt sich nicht rückgängig machen, **Entfernen, Datei behalten** lässt sie bei den Dateien des Eintrags, **Abbrechen** lässt den Ton im Text. Ein Word-Dokument nennt den Ton, eine als PDF gedruckte Seite spielt ihn ab, und Markdown verlinkt ihn mit seinem Namen. Nichts wird transkribiert.

### Tabellen

Eine Tabelle wird direkt bearbeitet. Ein Klick in eine Zelle öffnet sie zum Schreiben; Text, der nicht hineinpasst, bricht innerhalb der Zelle um. Tab und Shift+Tab wechseln zur nächsten und zur vorherigen Zelle, Enter zur Zelle darunter; Escape verlässt die Zelle, die gewählt bleibt, ein zweites Escape die Tabelle.

- *Formatieren:* Die Tasten des Textes wirken auch in einer Zelle (Ctrl+B, Ctrl+I, Ctrl+U und die übrigen), ebenso die Schaltflächen über der Tabelle; **Link** (Ctrl+K) verlinkt den markierten Text mit einer Webadresse. **Schriftfarbe** färbt Text in einem der acht Farbtöne, **Grösse** macht ihn **Klein**, **Gross** oder **Grösser**; beides wirkt auf den markierten Text der Zelle, die bearbeitet wird, auf ihren ganzen Text, wenn nichts markiert ist, oder auf jede gewählte Zelle. Word- und PDF-Export behalten Farbe und Grösse; Markdown kennt beides nicht.
- *Zellen wählen:* Mit der Maus über Zellen ziehen, oder eine Zelle anklicken und dann mit gedrückter Shift-Taste eine weitere: Die Zellen dazwischen sind gewählt. Neben *Wählen:* erweitern **Zeile** und **Spalte** die Wahl auf die ganzen Zeilen oder Spalten der gewählten Zellen, **Alle** wählt jede Zelle; ein Klick mit Shift behält danach ganze Zeilen oder Spalten bei. Die Schaltflächen formatieren jede gewählte Zelle ganz, und die Zellen bleiben gewählt, sodass Schrift, Füllung und Rand nacheinander wirken. Entf leert die gewählten Zellen, Escape gibt sie frei.
- *Wählen mit der Tastatur:* Shift und eine Pfeiltaste am Rand des Zelltextes, oder die Pfeiltasten nach Escape, wählen Zellen: eine Pfeiltaste die Zelle daneben, Shift und eine Pfeiltaste das Rechteck bis dorthin. Shift+Leertaste wählt die ganzen Zeilen der gewählten Zellen, Ctrl+Leertaste ihre ganzen Spalten, Ctrl+A alle Zellen. Enter oder F2 bearbeitet die zuletzt gewählte Zelle. Ein Bildschirmleser sagt an, welche Zellen gewählt sind: eine Zelle mit Zeile, Spalte und Text, mehrere Zellen mit ihrer Anzahl und ihren Ecken, ganze Zeilen oder Spalten mit ihren Nummern.
- *Farben:* **Füllung** füllt die gewählten Zellen, **Rand** färbt ihre Ränder, jeweils in einem von acht Farbtönen; **Keine** entfernt die Farbe. Die Farbtöne sind im hellen und im dunklen Design gut lesbar.
- *Grössen:* Den rechten Rand einer Zelle ziehen, um ihre Spalte breiter oder schmaler zu machen, den unteren Rand, um ihre Zeile höher zu machen. Eine Tabelle, die breiter als der Text ist, lässt sich seitwärts scrollen. **Grössen zurücksetzen** überlässt die Grössen wieder dem Text.
- *Zeilen und Spalten:* **+ Zeile** fügt unter der gewählten Zelle eine Zeile ein, **+ Spalte** rechts davon eine Spalte; **− Zeile** und **− Spalte** entfernen die Zeile bzw. Spalte der gewählten Zelle.
- *Kopieren:* Eine Tabelle oder eine Passage mit Tabellen markieren und kopieren, beim Lesen oder beim Bearbeiten. In einen Text eingefügt, behält sie ihre Formatierung, Farben und Grössen; ein Teil einer Tabelle behält Text und Formatierung seiner Zellen. Eine Tabelle aus einer Tabellenkalkulation, einer Textverarbeitung oder einer Webseite wird ebenfalls zur Tabelle, mit fettem, kursivem, unterstrichenem und durchgestrichenem Text, Links und Spaltenbreiten; verbundene Zellen werden in einzelne Zellen aufgeteilt, Farben entfallen. In ein anderes Programm eingefügt, kommt eine kopierte Tabelle als Tabelle an.
- *Zellen kopieren:* Ctrl+C kopiert die gewählten Zellen mit Formatierung, Farben und Grössen, Ctrl+X kopiert und leert sie. Ctrl+V fügt Zellen ab der gewählten Zelle ein, oder ab der Zelle, die gerade bearbeitet wird; die Tabelle wächst um die Zeilen und Spalten, die sie brauchen. Zellen aus einer Tabellenkalkulation werden ebenso eingefügt. In den Text eingefügt, werden kopierte Zellen zu einer eigenen Tabelle.

Formatierung, Farben und Grössen bleiben im Word- und PDF-Export erhalten; ein Markdown-Export behält die Formatierung.

### Labels, Beziehungen und Dateien

**Labels** sind kurze Begriffe, die Einträge über Räume hinweg gruppieren, etwa `release-2` oder `security`. Man fügt sie in der Seitenleiste hinzu; ein Klick auf ein Label listet alle Einträge damit auf und bietet es **Als Board** an. Ein Label kann eine Seite haben, die es beschreibt (siehe *Seiten von Labels und Sammlungen*).

**Beziehungen** verknüpfen einen Eintrag mit einem anderen unter einem benannten Typ, zum Beispiel *blocks* oder *depends on*: Beziehung und Schlüssel des anderen Eintrags eingeben und **Verknüpfen** wählen. Links und Erwähnungen im Text erscheinen ebenfalls als Beziehungen.

**Dateien** werden mit **Dateien hochladen** angehängt. Wer den Eintrag bearbeiten darf, benennt eine Datei in der Liste mit **Umbenennen** um: Alle Versionen erhalten den neuen Namen, der Dateityp bleibt. Bilder und Zeichnungen aller Einträge erscheinen zudem im Album.

Wer den Eintrag bearbeiten darf, nimmt mit **Ton aufnehmen** auch Ton in seine Dateien auf: Der Browser fragt einmal nach dem Mikrofon, die Aufnahme läuft mit angezeigter Zeit, **Beenden und anhängen** fügt sie als *Aufnahme <Datum> <Uhrzeit>* den Dateien hinzu, **Verwerfen** verwirft sie. Eine Aufnahme endet nach 30 Minuten von selbst und wird angehängt. Wer die Seite während der Aufnahme verlässt, verwirft sie. Die Schaltfläche erscheint nur, wo der Browser aufnehmen kann; dafür muss die Adresse mit `https://` beginnen (oder `localhost` sein). Tondateien – Aufnahmen, MP3, WAV, M4A und Ogg – werden in der Dateiliste abgespielt; sie erscheinen nicht im Album, und nichts wird transkribiert.

### PDF-Dateien lesen

Eine PDF-Datei eines Eintrags öffnet sich im PDF-Leser mit **Lesen** in der Dateiliste oder mit einem Klick auf einen Link zu ihr im Text des Eintrags. Der Leser zeigt die Seiten mit ihrem Text, der sich markieren und kopieren lässt. Die Leiste darüber blättert von Seite zu Seite, vergrössert und verkleinert oder passt auf **Seitenbreite** an, durchsucht das Dokument (Enter für den nächsten Treffer) und bietet **Herunterladen**. Seitlich zeigt *Seiten* kleine Bilder der Seiten, *Inhalt* das Inhaltsverzeichnis des Dokuments, falls es eines hat, und *Markierungen* die darin gesetzten Markierungen. Die Adresse nennt die Seite, sodass ein Link andere zur selben Seite führt.

Wer den Eintrag kommentieren darf, markiert Text: Man wählt ihn auf einer Seite aus und wählt dann eine Farbe, um ihn sofort zu markieren, oder **Mit Notiz markieren**, wählt eine Farbe, schreibt die Notiz und wählt **Markierung speichern**. Eine Markierung ist ein Kommentar zum Eintrag: Sie erscheint unter den Kommentaren des Eintrags mit Datei, Seite und Zitat, und **Im PDF zeigen** führt zu ihr. Markierungen werden in der Liste des Lesers wie in den Kommentaren beantwortet, erledigt und gelöscht; **In den Kommentaren öffnen** führt zum Eintrag. Wird eine neuere Version der Datei hochgeladen, zeigt der Leser die neueste Version und findet jede Markierung an ihrem Text wieder; eine Markierung, deren Text nicht mehr in der Datei steht, sagt das. **Als Markdown exportieren** speichert die Markierungen mit Zitat, Seite und Notiz. Ein PDF mit Markierungen bleibt in seinem Eintrag: Es lässt sich nicht in einen anderen verschieben.
### Felder eines Eintrags

Die Felder eines Eintrags stehen in der Spalte an der Seite und werden gespeichert, sobald sie sich ändern. Neben Text, Zahlen, Datum, Personen und Listen kann ein Feld sein:

- **Eintrag**: ein Verweis auf einen anderen Eintrag, gewählt durch Eintippen einiger Buchstaben seines Schlüssels oder Titels. Er wird mit Schlüssel und Titel angezeigt und zählt als Beziehung: Der andere Eintrag führt ihn unter seinen Beziehungen, die Sternenkarte und die Auswirkungen zeigen ihn, und der andere Eintrag lässt sich nicht löschen, solange auf ihn verwiesen wird. Ein Eintrag, den man nicht lesen darf, wird nicht angezeigt.
- **Mehrere aus einer Liste**: beliebige Werte des Felds, angekreuzt.
- **Bewertung**: ein bis fünf Sterne.
- **Datei**: eine der eigenen Dateien des Eintrags, etwa ein Titelbild, als kleines Bild gezeigt. Zuerst die Datei hochladen, dann wählen.

### Verschieben, kopieren und löschen

- **Verschieben …** setzt eine Seite mit ihren Unterseiten unter eine andere Seite oder auf die oberste Ebene des Raums. Innerhalb eines Raums ändern **Nach oben** und **Nach unten** die Reihenfolge.
- **Typ ändern …** macht aus einem Eintrag einen Eintrag eines anderen Typs, etwa aus einer Aufgabe eine Entscheidung. Er bleibt derselbe Eintrag, mit Schlüssel, Ort, Text, Dateien, Kommentaren, Labels und Verlauf. Vor dem Wechsel steht, was erhalten bleibt und was verloren geht: Ein Wert bleibt, wenn der neue Typ ein Feld gleichen Namens und gleicher Art hat, das ihn annimmt. Pflichtfelder des neuen Typs werden abgefragt. Der Zustand bleibt. Kennt der neue Typ ihn nicht, wird der Wechsel abgelehnt: Der Eintrag muss zuerst in einen Zustand, den beide Typen kennen. Ein Eintrag ohne Zustand beginnt im ersten Zustand des neuen Typs. Weblinks, Tagesnotizen, Seiten von Labels, Ordner und Sammlungen des Albums sowie Aufgaben einer Prozess-Engine behalten ihren Typ.
- **Kopieren …** kopiert eine Seite, auf Wunsch **Mit Unterseiten**.
  Angeboten wird es, wem das Erstellen in einem Raum erlaubt ist; ebenso braucht das Kommentieren einer Stelle das Recht, den Eintrag zu bearbeiten, **Neue Aufgabe** in der Planung und **+ Neu** in der Kopfzeile einen Raum, in dem man erstellen darf, und der Import von Notizen die Administration des Raums. Was man nicht darf, wird nicht angeboten.
- **In den Papierkorb** entfernt einen Eintrag aus der Ansicht. Das ist nur möglich, wenn kein anderer Eintrag ausserhalb seines Teilbaums auf ihn verweist. Aus dem Papierkorb lässt er sich mit **Wiederherstellen** zurückholen oder mit **Endgültig löschen** vernichten; das lässt sich nicht rückgängig machen.
  Was in den Papierkorb gelegt wurde, steht im Raum unter **Papierkorb**, das Neueste zuerst, mit dem, der es hineingelegt hat, dem Zeitpunkt und der Zahl der Einträge, die mitgingen; **Wiederherstellen** und **Endgültig löschen** stehen auch dort. Der Papierkorb sagt auch, wie lange er Einträge aufbewahrt: bis sie jemand endgültig löscht, oder — wenn die Administration eine Frist gesetzt hat — bis zu dem Tag, der bei jedem Eintrag steht; danach werden sie von selbst endgültig entfernt. In seinen letzten Tagen ist ein Eintrag mit **wird bald entfernt** markiert, und die Seite des Raums sagt, wie viele Einträge innert dieser Tage entfernt werden. Die Administratoren eines Raums legen unter **Papierkorb dieses Raums** fest, wie lange er Einträge aufbewahrt: **so lange wie die Site**, **für eine eigene Frist** von mindestens sieben Tagen oder **bis sie jemand endgültig löscht**.

### Verlauf und Versionen

Der **Verlauf** listet jede Änderung eines Eintrags mit Person und Zeitpunkt auf. Jede Änderung ist in der eigenen Sprache benannt, und die Liste lässt sich nach der Art der Änderung und nach der Person eingrenzen. Eine Fassung des Textes zeigt ihre **Änderungen**; **Diese Fassung wiederherstellen** holt einen früheren Text als neue Version zurück. Durch das Wiederherstellen geht nichts verloren.

### Notizen importieren

Raumadministratorinnen und Raumadministratoren holen anderswo geschriebene Notizen mit **Notizen importieren** in den Ansichten des Raums in ihren Raum; die Administration findet dasselbe Formular unter **Administration → Import**. Hochgeladen wird ein ZIP-Archiv mit einem der folgenden Inhalte:

- ein Ordner mit Markdown-Notizen, etwa ein Obsidian-Vault, so wie er ist gezippt, oder der Markdown-Export einer beliebigen Notiz-App, die Markdown-Dateien mit Front Matter schreibt;
- ein Notion-Workspace-Export im Format *Markdown & CSV*.

Was der Import daraus macht:

- jeder Ordner mit Notizen wird zu einer Seite, jede Notiz zu einer Seite unter der Seite ihres Ordners; eine Notiz mit dem Namen des Ordners, `index.md` oder `README.md` ist der eigene Text der Ordnerseite;
- der Titel ist der `title` des Front Matter, sonst die erste Überschrift, sonst der Dateiname; in einem Notion-Export fällt die ID am Ende jedes Namens weg und bezeichnet die Seite;
- Links zwischen Notizen — `[[Notiz]]`, `[[Notiz|Text]]`, `[[Notiz#Überschrift]]` und relative Markdown-Links — werden zu Erwähnungen der importierten Seiten; eine mit `![[Notiz]]` eingebettete Notiz wird ebenfalls zur Erwähnung;
- Bilder im Archiv (`![[bild.png]]` oder ein relativer Bildlink) werden angehängt und angezeigt; Bilder im Web bleiben Links;
- `tags` im Front Matter und Inline-`#tags` werden zu Labels (ein Tag `a/b` wird zum Label `a.b`); ein Front-Matter-Schlüssel mit dem Namen eines Felds des **Typ der Seiten** füllt dieses Feld, ein `status`, den der Workflow des Typs kennt, setzt den Zustand, und alles Übrige bleibt in einer kleinen Tabelle oben auf der Seite erhalten;
- jede Datenbank eines Notion-Exports (eine CSV-Datei) wird zu einer Seite, die ihre Zeilen auflistet, und jede Zeile zu einem Eintrag des **Typ der Zeilen von Datenbanken**, dessen Felder die Spalten nach ihrem Namen füllen.

Beginnen Sie immer mit dem **Probelauf**: Er schreibt nichts und listet auf, wie viele Seiten erstellt oder geändert würden und was sich nicht umwandeln lässt, etwa ein Link auf eine Notiz, die das Archiv nicht enthält, oder ein eingebettetes PDF. **Importieren** schreibt dann die Seiten.

Der **Name des Imports** bezeichnet ihn. Importieren Sie ein neueres Archiv unter demselben Namen, um Änderungen zu übernehmen: Nichts wird doppelt erstellt, eine Seite, deren Notiz sich nicht geändert hat, behält, was hier darin geschrieben wurde, eine geänderte Notiz ersetzt den Text ihrer Seite (der Verlauf behält den alten), Labels kommen nur hinzu, und eine Seite, deren Notiz nicht mehr im Archiv liegt, bleibt erhalten und wird nie gelöscht.

### Markierungen importieren

Die Administration kann unter **Administration → Konnektoren** einen Konnektor der Art Readwise einrichten. Er liest Ihre Markierungen aus Readwise nach seinem Zeitplan, wie jeder Konnektor zuerst mit einem Probelauf: Jedes Buch und jeder Artikel wird zu einem Eintrag des gewählten Typs mit Titel, Autorin oder Autor, Quelladresse und Cover, Labels aus seinen Tags und seinen Markierungen als Zitate mit ihren Notizen und Fundstellen. Ein Lauf liest nur, was sich seit dem letzten geändert hat. Die Markierungen stehen über einer Linie im Text des Eintrags; was Sie unter diese Linie schreiben, bleibt erhalten, wenn die Markierungen aktualisiert werden.
## Weblinks und Erfassen

### Einen Weblink speichern

Eine Seite aus dem Web lässt sich als eigener Eintrag aufbewahren, als *Weblink*: ihre Adresse und was die Seite über sich selbst sagt, etwa Website, Beschreibung, Autorin oder Autor und Erscheinungstag, in seinen Feldern; ihr Bild als Datei; und Ihre eigenen Notizen in seinem Text, wo Kommentare und persönliche Notizen wie auf jeder Seite funktionieren.

Fügen Sie beim Bearbeiten eines Textes eine Adresse auf einer eigenen Zeile ein. Die Blase unter dem Link bietet **Als Weblink-Eintrag speichern** an: Der Eintrag kommt unter die Seite, an der Sie schreiben, oder in einen anderen Raum, und die Zeile mit der Adresse wird zu einer Karte der Seite mit Bild, Titel, Website und Beschreibung. Ein Weblink-Eintrag zeigt dieselbe Karte zuoberst, ebenso jeder Text, der ihn einbettet.

Liest Ihr Server Webseiten (das entscheidet eine Administratorin oder ein Administrator), werden die Felder und das Bild eines Weblinks aus der Seite gefüllt. Auf dem Weblink-Eintrag bringt **Seite neu lesen** sie auf den neuesten Stand und behält ein früheres Bild als frühere Version; **Text der Seite übernehmen** fügt den Haupttext der Seite unter dem Text des Eintrags an, um ihn zu kommentieren und mit persönlichen Notizen zu versehen. Ohne dies behält ein Weblink seine Adresse, und Sie füllen seine Felder selbst aus.

### Von überall erfassen

**Erfassen** speichert eine Seite aus dem Web, ein Zitat oder einen Gedanken, wo immer Sie gerade sind. Es öffnet sich:

- unter **Neu** mit der Karte **Erfassen**;
- von jeder Seite im Web aus mit dem Lesezeichen, das unter **Konto und Passwort** im Kontomenü angeboten wird: Ziehen Sie die Schaltfläche **Erfassen** in die Lesezeichen Ihres Browsers, oder verwenden Sie **Lesezeichen kopieren**. Auf einer Seite öffnet es die Erfassung mit dem Titel der Seite, ihrer Adresse und dem markierten Text;
- auf dem Telefon, indem Sie eine Seite oder einen Text mit Orbithek teilen, sobald Sie es über das Menü des Browsers als App installiert haben.

Die Erfassung zeigt Titel, Adresse und Text, die Sie ändern können, und fragt, wo sie gespeichert werden: als **Weblink** (wenn es eine Adresse gibt), in die **heutige Tagesnotiz** (im Raum, den Sie für Ihre Tagesnotizen gewählt haben), als **neuer Eintrag** eines Typs und in einem Raum Ihrer Wahl oder als **Ergänzung eines Eintrags**, den Sie über die Suche finden. Der Text wird zu Zitaten, die Adresse folgt als ihre Quelle. Gespeichert wird erst mit **Speichern**. Wer sich zuerst anmelden muss, verliert das Geteilte nicht.

## Zusammenarbeiten

### Kommentare {#comments}

Jeder Eintrag hat an seinem Ende Kommentare. Man schreibt einen Kommentar, erwähnt Personen mit @Name und nutzt **Antworten** und **Erledigt**; erledigte Diskussionen bleiben unter *Erledigt* sichtbar und lassen sich wieder öffnen. Für einen Kommentar zu einer Textstelle markiert man Text innerhalb eines Blocks und wählt **Kommentieren**; der Kommentar zeigt die Stelle, und **Diesen Text auf der Seite zeigen** führt zu ihr zurück.
Auch Bilder und Folien lassen sich kommentieren, als Ganzes oder in einem Bereich (siehe *Mit Bildern arbeiten*); unter den Kommentaren des Eintrags erscheinen sie mit einem kleinen Bild.

Das Modul **Kommentare** sammelt Kommentare zu beobachteten Einträgen, die eigenen und jene mit Erwähnungen (*Alle*, *Abonniert*, *Meine*, *Erwähnungen*).

### Beobachten und Benachrichtigungen

**Beobachten** auf einer Seite oder in einem Raum meldet, was dort geschieht: neue Unterseiten, Bearbeitungen, Änderungen von Status und Feldern, Kommentare, Labels und Dateien. Die Glocke in der oberen Leiste führt zu den **Benachrichtigungen**, filterbar nach *Erwähnungen*, *Kommentare* und *Änderungen* oder *Nur ungelesene*. Gemeldet wird auch, wenn jemand einen erwähnt, eine Freigabe-Anfrage beantwortet oder eine selbst gespeicherte Seite wegen schützenswerter Daten eingeschränkt wurde. Unter **Konto und Passwort** legt man die Nachrichtenkanäle fest, etwa eine E-Mail-Adresse.
Gemeldet wird ebenso, wenn die Administration über Ihren Raumantrag entscheidet (siehe *Die Startseite*).

### Persönliche Notizen {#notes}

Beim Lesen markiert man eine Stelle und wählt **Notiz**, um eine Notiz dazu anzulegen, die nur man selbst sieht. **Meine Notizen** auf der Startseite listet alle eigenen Notizen mit den zugehörigen Stellen auf.

### Tagesnotizen

Eine Tagesnotiz ist eine eigene Seite für einen Tag: Nur man selbst liest und bearbeitet sie. **Heute** in der oberen Leiste, **Mein Journal** auf der Startseite und im Modulwechsler, Alt+Shift+D oder die Befehlspalette öffnet die Notiz von heute; sie wird beim ersten Öffnen erstellt, im **Raum für Tagesnotizen**, den man einmal wählt, unter den Räumen, in denen man Seiten erstellen darf. Solange kein Raum gewählt ist, steht die Auswahl an der Stelle der Notiz; später ändert man den Raum in der Spalte an der Seite, die sich mit ihrem Pfeil ein- und ausklappen lässt. Bestehende Notizen bleiben, wo sie sind.

Der Text der Notiz wird an Ort und Stelle bearbeitet. **Vorheriger Tag** und **Nächster Tag** wechseln den Tag, und der Monat daneben markiert die Tage mit Notiz; ein Tag ohne Notiz bietet **Notiz für diesen Tag beginnen** an. Neben der Notiz zeigt **Benachrichtigungen** die neuesten Benachrichtigungen, die ungelesenen hervorgehoben, ohne sie als gelesen zu markieren, und führt zu allen; **Im Kalender an diesem Tag** zeigt die Einträge, deren Daten auf diesen Tag fallen, und **An diesem Tag erstellt oder geändert** die lesbaren Einträge, die an diesem Tag erstellt oder zuletzt geändert wurden. **Als Seite öffnen** zeigt die Notiz als Eintrag, mit Kommentaren, Verlauf und Feldern. Tagesnotizen tragen das Label `daily-note`; eine Abfrage nach diesem Label listet sie alle.

### Direktnachrichten {#conversations}

**Unterhaltungen** im Modulwechsler und auf der Startseite listet Ihre Unterhaltungen mit anderen Personen, ausserhalb aller Räume, die zuletzt aktive zuerst; nur die Beteiligten lesen eine Unterhaltung; Administratoren lesen sie nicht.
**Neue Unterhaltung** findet Personen nach einem Teil ihres Benutzernamens; **Unterhaltung öffnen** öffnet die Unterhaltung mit genau diesen Personen oder die, die Sie mit ihnen schon haben.
Eine Unterhaltung zeigt einen Tag auf einmal, zuerst den neuesten; die Liste über den Nachrichten wählt einen anderen Tag.
Schreiben Sie im Feld unten und drücken Sie Enter oder **Senden**; Umschalt+Enter beginnt eine neue Zeile.
Die Büroklammer neben dem Feld verweist auf eine Seite, eine Aufgabe, ein Album, ein Bild oder ein Whiteboard: **Auf Inhalt verweisen** sucht, was Sie lesen dürfen, nach einem Teil des Titels, des Schlüssels oder des Dateinamens, und was Sie wählen, wird dort in die Nachricht geschrieben, wo der Cursor steht.
Die Verweise einer noch nicht gesendeten Nachricht stehen unter dem Feld, jeder mit seinem ×, um ihn wieder herauszunehmen.
In der Unterhaltung zeigt ein Verweis, was er nennt, und öffnet es: ein Bild mit seinem Vorschaubild, ein Whiteboard als Whiteboard, ein Album als seinen Ordner.
Jede Person sieht nur, was sie lesen darf; was jemand nicht lesen darf oder was nicht mehr besteht, erscheint für diese Person als *nicht verfügbar*, ohne seinen Namen.
Ihre eigenen Nachrichten bieten **Bearbeiten** und **Löschen**; eine gelöschte Nachricht bleibt ohne Text an ihrer Stelle.
Das + unter einer Nachricht fügt eine Reaktion hinzu; eine gegebene Reaktion nehmen Sie zurück, indem Sie sie nochmals wählen.
Solange die Seite offen ist, erscheinen neue Nachrichten von selbst.
Ungelesene Nachrichten werden für Sie allein gezählt und bleiben auch nach dem Neuladen und auf anderen Geräten erhalten: die Liste nennt bei jeder Unterhaltung, wie viele Nachrichten Sie noch nicht gelesen haben, die Kachel **Unterhaltungen** auf der Startseite, wie viele Nachrichten neu sind, und der Modulwechsler, wie viele Unterhaltungen ungelesene Nachrichten enthalten.
Eine geöffnete Unterhaltung gilt als gelesen, solange die Seite sichtbar ist, auch wenn dabei neue Nachrichten eintreffen; **Als ungelesen markieren** über den Nachrichten macht die neueste Nachricht einer anderen Person wieder ungelesen und kehrt zur Liste zurück; haben nur Sie geschrieben, bleibt die Unterhaltung ohne Zählung ungelesen, bis Sie sie öffnen, und **Gelesen** oder **Ungelesen** neben einer Unterhaltung in der Liste markiert sie, ohne sie zu öffnen.
Jede neue Nachricht erscheint zudem sofort unter der Glocke, mit dem Namen der Person, die geschrieben hat, und führt zur Unterhaltung; ist sie dort gelesen, zählt sie unter der Glocke nicht mehr als ungelesen.
Die Suche oben findet auch die Nachrichten Ihrer Unterhaltungen, für Sie allein, und führt zur gefundenen Nachricht in ihrer Unterhaltung, wie unter *Suche* beschrieben.

Inhaber der Systemrolle **Einsicht** finden **Einsicht** im Modulwechsler.
Dort lesen sie eine Unterhaltung, an der sie nicht beteiligt sind, nur mit Begründung, die bei jeder Suche und jeder Einsicht im Ereignisprotokoll und im Audit-Trail festgehalten wird; die Beteiligten werden nicht benachrichtigt.
Sie finden die Unterhaltungen einer Person; **Einsehen** zeigt eine an, **Sperren** nimmt sie von den Aufbewahrungsregeln aus, **Freigeben** hebt die Sperre auf.

### Gleichzeitig bearbeiten

Mehrere Personen können einen Text gleichzeitig bearbeiten. Jeder Block, an dem jemand arbeitet, ist für die anderen gesperrt; die Zeile über dem Text nennt, wer gerade im Text ist und wer welchen Block bearbeitet. Bricht die Verbindung ab, stellt der Editor sie selbständig wieder her.
Neben der Glocke zeigen runde Symbole mit Bild oder Initialen, wer sonst gerade im Text ist: zuerst, blau umrandet, wer ihn bearbeitet, danach, grau umrandet, wer ihn liest. Fährt man mit der Maus darüber, erscheint der Name.

## Informationen finden

### Suche {#search}

Man gibt Wörter aus Titel, Text oder Kommentar oder einen Schlüssel wie `PLAT-12` in das Suchfeld ein. Während der Eingabe erscheinen Vorschläge; **Enter** zeigt alle Treffer, geordnet nach Relevanz (ein bis fünf Sterne). Die Suche findet nur, was man lesen darf.
Gross- und Kleinschreibung und Akzente spielen keine Rolle: `zurich` findet *Zürich*, `cafe` findet *Café*, und `strasse` findet auch die Schreibweise mit Eszett.
Die Suche findet auch die Nachrichten der eigenen Direktnachrichten, und nur die eigenen: in den Vorschlägen stehen sie unter **Unterhaltungen**, in den Treffern als *Unterhaltung mit …* mit dem Tag; wählt man einen, öffnet sich die Unterhaltung an diesem Tag, die gefundene Nachricht hervorgehoben.

Ein Wort eines Benutzernamens findet auch die Einträge, die diese Person erstellt oder geändert hat: nur Benutzernamen, nie E-Mail-Adressen oder Anzeigenamen.
Unter **Personen** nennen die Vorschläge die Personen, die Einträge erstellt oder geändert haben, die man lesen darf, mit deren Anzahl; wählt man eine, erscheint als Abfrage, was diese Person erstellt oder geändert hat, das zuletzt Geänderte zuerst (`contributor = "…"`).

### Suchfeld im Text {#searchblock}

Beim Bearbeiten fügt **Einfügen…** → **Suchfeld…** eine Suche in den Text ein.
Der Dialog legt fest, wo sie sucht (**Suchen in**):

- **Raum**: alle Einträge eines Raums, standardmässig **Raum dieses Eintrags**;
- **Seite**: nur die Seite;
- **Seite und Unterseiten**: die Seite und alle Ebenen darunter;
- **Nur Unterseiten**: alle Ebenen unter der Seite, ohne die Seite selbst.

Bei den letzten drei nennt **Seite** die Seite über ihren Schlüssel oder ein Wort ihres Titels; bleibt das Feld leer, gilt die Seite, auf der das Suchfeld steht, sodass eine verschobene oder kopierte Seite ihre Suche mitnimmt.
**Label** grenzt die Treffer auf die Einträge mit einem Label ein, vorgeschlagen aus den verwendeten Labels, und **Typ** auf die Einträge eines Typs; **Jedes Label** und **Alle Typen** lassen sie weg.
**Suchfeld einfügen** fügt es ein, und **Suchfeld ändern…** ändert es später.
Eine Zeile über dem Feld nennt, was es durchsucht.

Lesende geben Wörter ein und wählen **Suchen** oder Enter; die Treffer erscheinen unter dem Feld, die besten zuerst, und ein Klick öffnet einen Treffer.
Lesende können beim Lesen einen anderen Bereich wählen; ihre Wahl wird nicht gespeichert, und das Feld beginnt wieder wie gewählt.
Label und Typ grenzen jeden Bereich ein, den Lesende wählen, und Lesende ändern sie nicht.
Das Feld findet nur, was die lesende Person lesen darf; eine Seite, die sie nicht lesen darf, wird als solche genannt.
Exporte nennen das Feld, statt zu suchen.

### Befehlspalette

Ctrl+K (ausser beim Bearbeiten eines Texts, wo Ctrl+K einen Link einfügt) oder Ctrl+Shift+P öffnet die **Befehlspalette**. Man tippt einen Teil eines Titels, eines Schlüssels oder eines Befehls: Sie findet Einträge, bietet unter **Zuletzt geöffnet** die zuletzt geöffneten Einträge an (in diesem Browser gemerkt) und **Befehle** wie einen neuen Eintrag, die Tagesnotiz von heute, ein Modul oder einen Raum, die Abfrage, den Kalender, die helle oder dunkle Darstellung, den Lesemodus und das Handbuch. Die getippten Buchstaben müssen nur in ihrer Reihenfolge vorkommen, so findet `tvh` die *Tagesnotiz von heute*. Pfeiltasten wählen, Enter öffnet, Esc schliesst.

Die Palette bietet zudem für jeden Typ, den man am aktuellen Ort erstellen darf, einen Befehl wie *Neu: task*, der das Formular des Typs öffnet.
Tippt man `Typ: Titel`, zum Beispiel `task: Papier bestellen`, bietet sie unter **Erstellen** an, den Eintrag sofort zu erstellen: im angezeigten Raum, sonst im ersten Raum, in dem man erstellen darf, unter dem angezeigten Eintrag, wenn der Typ einen Text hat, wie ein aus einer Erwähnung erstellter Eintrag.
Der Anfang eines Typnamens genügt, wenn nur ein Typ so beginnt; ein Typ, der mehr als einen Titel verlangt, öffnet sein Formular mit dem Titel ausgefüllt.

Alt+Shift+N öffnet die Palette zum Erstellen überall, auch beim Bearbeiten eines Texts: Sie listet die Typen, und ein Titel allein, ohne Typ, erstellt eine Seite.

### Abfragen {#queries}

Eine **Abfrage** wählt Einträge nach ihren Feldern aus. Man öffnet sie aus den Suchergebnissen (**Stattdessen die Felder der Einträge abfragen**). Bedingungen werden mit AND, OR und NOT verbunden; Klammern fassen sie zusammen:

- Vergleiche mit `=`, `!=`, `<`, `<=`, `>`, `>=`; `~` findet jedes Wort eines Werts; `IN (a, b)` ist einer aus einer Liste.
- `IS EMPTY` und `IS NOT EMPTY` finden Einträge ohne bzw. mit Wert.
- Ein Datum schreibt man `2026-10-01`; `-7d`, `2w`, `+12h` und `-1y` zählen ab jetzt; `now()`, `startOfWeek()` und ähnliche Funktionen stehen zur Verfügung.
- `currentUser()` steht für die eigene Person; `creator` ist, wer einen Eintrag erstellt hat, `contributor` jede Person, die ihn erstellt oder geändert hat, etwa `contributor = currentUser()`.
- Ein Eintragsfeld nimmt den Schlüssel eines Eintrags, etwa `epic = PLAT-3`; `platforms = web` findet Einträge, die *web* unter mehreren Werten haben; eine Bewertung vergleicht wie eine Zahl, etwa `rating >= 4`.
- `ORDER BY` sortiert, `ASC` oder `DESC`.

Beispiele:

```
type = task AND assignee = currentUser() AND finished = false ORDER BY due
updated >= -7d ORDER BY updated DESC
text ~ "release" AND label IN (web, security)
```

Ctrl+Enter führt eine Abfrage aus. Die Ergebnisse lassen sich als CSV exportieren.

### Ansichten eines Raums

Ein Raum bietet mehrere Ansichten: seinen Seitenbaum, **Alle Einträge**, ein **Board** je Typ mit Workflow, **Ansichten** seiner Einträge, den **Kalender**, die **Roadmap** und, je nach Rolle, **Governance** und **Linkprüfung**. **Beobachten** in einem Raum meldet alles, was darin geschieht.

Der Seitenbaum steht links neben den Ansichten. Seinen rechten Rand zieht man mit der Maus oder dem Finger, um ihn breiter oder schmaler zu machen; mit dem Rand gewählt, ändern ihn auch die Pfeiltasten, mit Shift in grösseren Schritten, und Pos1 und Ende machen ihn so schmal oder so breit wie möglich. Ein Doppelklick auf den Rand stellt die übliche Breite wieder her. Die Breite gilt in diesem Browser für jede Seite, höchstens die halbe Fensterbreite.

### Ansichten von Einträgen

**Ansichten** in einem Raum, oder **Ansicht eines Typs…** daneben, zeigt die Einträge, die Sie lesen dürfen, als **Tabelle**, als **Galerie** von Karten oder als **Liste** kompakter Zeilen. Wählen Sie den **Raum** (oder alle Räume), den **Typ** und nach Wunsch eine **Abfrage** in der Abfragesprache, dann **Anwenden**. **Gruppieren nach** ordnet die Einträge unter Überschriften mit ihrer Anzahl: nach Status, nach Label oder nach einem Feld mit einer Auswahl, einer Person oder ja und nein; ein Klick auf eine Überschrift klappt die Gruppe zu. **Sortierung** ordnet sie nach einer Spalte, ebenso ein Klick auf eine Spaltenüberschrift, ein zweiter Klick umgekehrt. **Spalten** wählt, was die Tabelle zeigt; die Karten einer Galerie zeigen das erste Bild des Texts oder die Datei eines Dateifelds, mit dem Titel und den gewählten Feldern.

Wo Sie einen Eintrag bearbeiten dürfen, ändert der Stift neben einer Zelle sie direkt: den Titel, ein Feld oder den Status, über einen Übergang des Workflows. Die Adresse hält die ganze Ansicht fest, so zeigt ein Link sie anderen, so weit sie die Einträge lesen dürfen.

In einem Text fügt **Einfügen…** → **Ansicht von Einträgen…** eine solche Ansicht ein; **Ansicht ändern…** ändert sie beim Bearbeiten, und **Als Ansicht öffnen** zeigt sie auf einer eigenen Seite. Alle sehen nur die Einträge, die sie lesen dürfen.

### Seiten von Labels und Sammlungen

Ein Label kann eine Seite haben, die sagt, worum es geht. In der Liste der Einträge eines Labels erstellt **Dieses Label beschreiben** diese Seite, vom Typ *topic*, in einem Raum Ihrer Wahl; danach zeigt die Liste des Labels sie oben mit **Seite lesen**. Haben mehrere Räume eine Seite zum selben Label, sehen Sie die älteste, die Sie lesen dürfen.

Die Seite eines Labels zeigt die Einträge mit ihrem Label als Ansicht: **Tabelle**, **Galerie** oder **Liste**, gruppiert und sortiert nach Wahl. Mit **Von Hand festgelegte Reihenfolge** zieht, wer die Seite bearbeiten darf, einen Eintrag vor einen anderen oder verschiebt ihn mit den Pfeilen (Alt+↑ und Alt+↓); später hinzugekommene Einträge folgen nach den geordneten, und Einträge, die Sie nicht lesen dürfen, behalten ihren Platz, ohne gezeigt zu werden. **Von Hand festgelegte Reihenfolge vergessen** listet sie wieder in der Reihenfolge ihrer Erstellung. Eine solche Seite mit ihrer Reihenfolge ist eine Sammlung: **Zu Sammlung hinzufügen…** bei einem Eintrag gibt ihm das Label einer Seite Ihrer Wahl.

## Aufgaben

### Die Aufgabenliste {#tasks}

Das Modul **Planung** listet die offene Arbeit in den eigenen Räumen auf: Einträge vom Typ *task* sowie jedes Typs mit Workflow und einem Feld *assignee* oder *due*. Die Reiter zeigen **Mir zugewiesen**, **Nicht zugewiesen** und **Alle offenen**; Filter schränken nach Raum, Status, Person, Fälligkeit und Labels ein. **Mir zuweisen** weist eine Aufgabe sich selbst zu, **Zurückgeben** gibt sie frei. Überfällige Aufgaben sind markiert. Eine Fälligkeit steht als Datum in der eigenen Sprache; ein Zeitpunkt wird in jeder Ansicht gleich geschrieben, auf die Minute genau.

![Die Aufgabenliste unter Planung](img/de/tasks.png)

Der vorgefertigte Typ *task* hat neben dem Datum *due* ein Datum *start*. Eine neue Aufgabe beginnt heute: Beim Erstellen wird ihr Startdatum mit dem aktuellen Tag vorbelegt, den man im Formular ändern oder leeren kann. Dasselbe gilt für jedes Datumsfeld, dessen Name einen Beginn bezeichnet (*start*, *begin*, *kickoff* und ähnliche); eine im Kalender erstellte Aufgabe übernimmt den dort gewählten Tag. Kalender und Roadmap zeigen eine Aufgabe mit beiden Daten als Balken vom Beginn bis zur Fälligkeit. Ein Startdatum ist keine Frist: Auf einem Kanban wird ein vergangenes Startdatum nicht als überfällig markiert. Bereits angelegte Typen erhalten das Feld, wenn eine Administratorin oder ein Administrator auf der Startseite die neuen Felder der vorgefertigten Typen hinzufügt.

### Boards und Kanbans {#boards}

Ein **Board** zeigt die Einträge eines Typs in einem Raum als Spalten ihrer Workflow-Status. Das Ziehen einer Karte in eine andere Spalte führt den Übergang des Workflows aus.

Ein **Kanban** fasst die Aufgaben eines Themas zusammen: Unter *Planung → Kanbans* wählt man **Neues Kanban**, gibt einen Namen, den Typ der Karten und optional ein Label an. Jede Karte darauf trägt das Label. In den **Board-Einstellungen** wählt man:

- die **Spalten**: Status-Spalten führen eine Karte durch den Workflow, eigene Spalten behalten ihren Status;
- eine **Höchstzahl** Karten je Spalte, die eine überfüllte Spalte markiert;
- die Felder **Auf den Karten angezeigt**, die **Farbe der Karten** nach einem Auswahlfeld und **Swimlanes** nach einem Personen- oder Auswahlfeld.

Karten werden mit **Neue Karte** hinzugefügt, für ihre Details geöffnet und mit **Vom Kanban nehmen** entfernt. **Boards nach Label** zeigt die Aufgaben jedes Labels als Board, ohne ein Kanban anzulegen.

### Roadmap und Gantt-Diagramm {#roadmap}

Die **Roadmap** zeigt Einträge mit Datumsfeldern auf einer Zeitachse: als **Roadmap nach Label** in Bahnen oder als **Gantt-Diagramm** mit einer Zeile je Eintrag. Man wählt Raum, Typen, die Felder **Beginn** und **Ende**, die Labels und den **Massstab** (Wochen, Monate, Quartale). Einträge, die auf unerledigte Einträge warten, sind markiert.

**Ab Monat** und **Bis Monat** beschränken das Diagramm auf einen Zeitraum, etwa ein Jahr. Die Achse beginnt oder endet dann dort; Einträge, die ganz ausserhalb liegen, werden weggelassen und unter dem Diagramm gezählt. Ein Balken, der über den Zeitraum hinausreicht, etwa eine jahresübergreifende Aufgabe, wird am Rand abgeschnitten und läuft dort aus, damit er nicht zu enden scheint; sein Tooltip nennt weiterhin seine eigenen Daten. **Ganzen Zeitraum zeigen** hebt die Beschränkung wieder auf.

**Exportieren** speichert das Diagramm als Bild, als **PNG** oder **JPEG**, mit allen Zeilen und der ganzen Zeitachse, auch dem, was ausserhalb des sichtbaren Bereichs liegt. Das Bild zeigt, was man sieht, im aktuellen Erscheinungsbild, und ist nach der Ansicht und dem Tag benannt, etwa *Gantt-Diagramm PLAT 2026-11-12.png*. Ein Diagramm, das für ein Bild zu gross ist, das der Browser zeichnen kann, wird mit einem Hinweis abgelehnt; man schränkt es nach Labels, Typ oder Raum ein oder wählt einen gröberen Massstab.

### Kalender {#calendar}

Der **Kalender** zeigt Einträge mit Datumsfeldern als **Monat**, **Woche** oder **Agenda**. **Filter** wählt Raum, Typ, Zuständigkeit, Status, Wörter des Textes und Labels; ein Satz über dem Kalender beschreibt, was gezeigt wird. Unter **Erweitert** wählt man die Datumsfelder und eine zusätzliche Abfrage.

![Der Kalender](img/de/calendar.png)

- Wo man bearbeiten darf, zieht man einen Eintrag auf einen anderen Tag oder verschiebt ihn mit Shift und einer Pfeiltaste. In der Wochenansicht behält eine auf eine andere Stunde verschobene Besprechung ihre Dauer.
- Ein wiederkehrender Eintrag fragt, ob **Nur dieses Vorkommen** oder **Die ganze Serie** verschoben wird; die Taste Entf sagt ein Vorkommen ab.
- Wo man in einem Raum bearbeiten darf, erstellt ein Doppelklick auf einen Tag oder in der Wochenansicht auf eine Stunde dort einen neuen Eintrag; **Neuer Eintrag** tut dasselbe für heute. Der Dialog fragt nach Typ, Raum, Titel und den Feldern, die der Typ verlangt, und füllt das Datum aus der angeklickten Stelle aus. **Erstellen** bleibt im Kalender mit dem neuen Eintrag im Fokus; **Erstellen und öffnen** öffnet ihn.
- **Ansicht speichern…** legt eine Ansicht unter einem Namen ab. Sind Kalender-Feeds eingeschaltet, liefert **Abonnieren (iCal)** eine Adresse für ein Kalenderprogramm. Wer diese Adresse kennt, sieht die Einträge ohne Anmeldung; **Neue Adresse** und **Feed beenden** ziehen sie zurück.
- Erlaubt es die Administration, zeigt **Andere Kalender** die eigenen Kalender anderer Dienste neben denen von Orbithek: iCalendar-Adressen, Google-Konten und CalDAV-Konten wie Apple iCloud. Sie werden nur lesend und nur der eigenen Person gezeigt.

## Album und Bilder {#album}

### Ansichten des Albums

Das **Album** zeigt die Bilder und Zeichnungen aller Seiten und Aufgaben, die man lesen darf. Ruht die Maus zwei bis drei Sekunden auf einem Bild, erscheint es grösser neben seiner Karte; die Vorschau verschwindet, sobald der Zeiger das Bild verlässt, und ein Klick öffnet das Bild wie bisher. Man wählt in der Spalte links unter **Bibliothek**, wie es sie zeigt:

- **Alle Bilder**: die Bilder aller Ordner, zuoberst die Ordner jedes Raums; eine **Sammlung** trägt Bilder mit bestimmten Labels aus allen Räumen zusammen;
- **Zeitachse**: nach dem Monat der Aufnahme;
- **Favoriten**: die mit dem Stern markierten Bilder;
- **An diesem Tag**: Bilder, die an diesem Tag in früheren Jahren aufgenommen wurden;
- **Karte**: die Aufnahmeorte;
- **Orte**: die Orte, an denen Bilder aufgenommen wurden, nach Ländern;
- **Duplikate**: Bilder, die dieselbe Datei sind oder gleich aussehen (siehe *Duplikate*);
- **Ausgeblendet**: die Bilder, die man ausgeblendet hat (siehe unten).

Ein ausgeblendetes Bild erscheint nicht mehr in der eigenen **Zeitachse**, unter **An diesem Tag**, auf der **Karte**, unter **Orte** und unter **Personen**, bleibt aber in seinem Ordner, in Sammlungen und unter den Favoriten, und das Album aller anderen bleibt unverändert. Man blendet ein Bild mit **Ausblenden** in der Ansicht aus, oder mehrere zugleich unter **Mehrere auswählen**; **Wieder einblenden** holt es zurück. Ein ausgeblendetes Bild trägt auf seiner Karte den Chip *Ausgeblendet*.
Ein ganzer Ordner wird gleich ausgeblendet: Im Ordner hält **Ordner ausblenden** ihn, alle Ordner darunter und alle ihre Bilder aus diesen Ansichten fern; Ordner und Bilder tragen den Chip *Ausgeblendet*, ein mit dem Ordner ausgeblendetes Bild sagt *Mit dem Ordner ausgeblendet*, und **Ordner wieder einblenden**, im Ordner oder in der Liste **Ausgeblendete Ordner** oben in der Ansicht **Ausgeblendet**, holt sie zurück. **Ausblenden** steht zudem im Menü der Karte jedes Bildes.

### Bilder Personen ohne Konto zeigen

Wo die Administration es eingeschaltet hat, zeigt, wer einen Ordner oder eine Sammlung bearbeiten darf, deren Bilder Personen ohne Konto: **Links…** im Ordner listet seine Links und erstellt einen neuen. Man gibt der Seite eine Überschrift, sagt, nach wie vielen Tagen der Link endet (30, höchstens 365), ob die Dateien der Bilder heruntergeladen werden dürfen, und wenn gewünscht ein Passwort mit mindestens 6 Zeichen, das man auf einem anderen Weg weitergibt als den Link. Die Adresse des Links wird einmal angezeigt, beim Erstellen: Man kopiert sie und gibt sie weiter.

Wer die Adresse öffnet, sieht die Bilder so, wie man sie selbst liest, und sonst nichts: keine Namen, Orte, Labels, Personen oder Notizen, nie ein geschütztes Bild, und von einem Video nur sein Bild. Die Bilder werden neu erzeugt, und heruntergeladene Dateien tragen weder Ort noch Kamera. Die Seite folgt dem Ordner, wie er sich ändert. Ein Link endet an seinem Tag, mit **Link beenden**, wenn der Ordner in den Papierkorb geht und wenn das eigene Konto gelöscht wird; darf man den Ordner nicht mehr lesen, zeigt der Link nichts. Andere, die den Ordner bearbeiten dürfen, sehen seine Links; die Administration listet und beendet jeden Link unter Administration.

**Orte** nennt zu jedem Bild den Ort, an dem es aufgenommen wurde, gruppiert die Orte nach Ländern und zeigt, wie viele Bilder jeder enthält; ein Klick auf einen Ort zeigt seine Bilder, **Alle Orte** führt zurück. Die Namen stammen aus einer Liste der Orte der Welt, die Orbithek selbst mitbringt (GeoNames), so dass kein Aufnahmeort zur Benennung irgendwohin gesendet wird; ein Bild fern von jedem Ort wird gezählt, aber nicht benannt. Ein Aufnahmeort, den die hochladende Person für sich behält, nennt für niemanden sonst einen Ort. Die Suche findet Bilder auch nach dem Namen ihres Orts oder ihrer Region, und die Ansicht nennt den Ort neben dem Aufnahmeort.
Grössere Orte und Regionen werden auf Deutsch, Englisch, Französisch oder Italienisch benannt, je nach Sprache, in der man Orbithek liest, und die Suche findet sie unter ihren Namen in allen vier Sprachen. Unter jedem Land stehen die Orte nach Regionen; der Name einer Region zeigt die Bilder all ihrer Orte. Der Quellenhinweis darunter nennt den Stand der Ortsliste. Auch eine Sammlung sammelt nach Ort: In ihrer Regel wählt man die **Orte**, mit oder ohne Labels.

Man sucht nach Name, Label, Schlüssel oder Titel und schränkt nach Art, Raum und Label ein. Die Suche nimmt auch ein Datum und findet die Bilder, die dann aufgenommen wurden, oder, wenn ein Bild keine Zeit nennt, dann hinzugefügt wurden: ein Jahr (*2026*), einen Monat (*11.2026*, *2026-11*, *November 2026*), einen Tag (*10.11.2026*, *2026-11-10*, *10. November 2026*) oder einen Tag oder Monat ohne Jahr (*10.11.*, *November*), der in jedem Jahr gefunden wird.

Unter der Bibliothek zeigt die Spalte die **Ordner** als Baum: jeden Raum, darunter seine Ordner und Sammlungen. Ein Klick auf einen Ordner öffnet ihn, aus jeder Ansicht; der Pfeil davor zeigt die Ordner darunter. Der offene Ordner ist im Baum geöffnet, der die Ordner und Sammlungen direkt darunter zeigt; über den Bildern erscheinen sie nicht noch einmal als Kacheln. Das Feld **Ordner oder Sammlung suchen** findet einen Ordner nach seinem Namen und zeigt ihn mit den Ordnern darüber. Auf einem schmalen Bildschirm öffnet **Bibliothek und Ordner** die Spalte.

Über den Bildern steht der Pfad zum offenen Ordner mit der Zahl der Bilder, und am Ende derselben Zeile, was man dort tut: **N Bilder präsentieren**, **Hinzufügen**, **Mehrere auswählen** und das Menü **Ordner und Sammlung** (⋯) mit **Neuer Ordner**, **Neue Sammlung**, **Ordner verschieben**, **Ordner ausblenden** und **Ordner in den Papierkorb**, in einer Sammlung **Regel ändern** und **Sammlung in den Papierkorb**. Darunter folgen die Suche und die Filter mit der Reihenfolge, dann die Bilder.

### Hochladen und importieren

Bilder werden dort hinzugefügt, wo man gerade ist, in der Ansicht **Ordner**:

- *In einem Ordner* wählt man **Hinzufügen** und dort **Bilder hochladen**, legt Bilder und ZIP-Archive auf dem Album ab oder fügt ein Bild mit Strg+V ein, etwa ein Bildschirmfoto. Ein leerer Ordner zeigt dafür eine grosse Fläche. **Aus dem Album hinzufügen…** holt Bilder, die schon im Album sind, in den Ordner: Mit **Kopieren** bleibt das Original, wo es ist; mit **Verschieben** wandert das Bild mit seinen Versionen, ausser man darf es nicht ändern oder ein Text zeigt es. Das Album merkt sich die Wahl.
- *In einer Sammlung* gelten dieselben Wege. Eine Sammlung hält keine eigenen Dateien; das Album fragt deshalb, in welchem Ordner die neuen Bilder abgelegt werden, oder legt einen **Neuer Ordner…** an. Die Sammlung merkt sich den Ordner für alle, die Bilder hinzufügen, und schlägt ihn beim nächsten Mal vor; ändern kann ihn nur, wer die Sammlung bearbeiten darf. Jedes Bild erhält die Labels der Sammlung und erscheint so in ihr. **Aus dem Album hinzufügen…** gibt Bildern, die schon im Album sind, die Labels der Sammlung, ohne sie zu kopieren.
- *Ganz oben* im Album fragt das Hochladen, Ablegen oder Einfügen ebenfalls nach dem Ordner, der sich danach öffnet.

Eine PowerPoint-Präsentation wird zu einem Ordner von Folien mit ihren Notizen (siehe *Eine PowerPoint-Präsentation importieren*). Aus Foto-Apps exportierte Bilder werden im Browser entpackt. Sofern eingeschaltet, kommen Fotos auch **Aus Google Fotos** oder **Aus geteiltem iCloud-Album**. HEIC-Fotos werden nicht übernommen; sie sind vorher als JPEG zu exportieren. Videos aus Google Fotos und geteilten iCloud-Alben kommen ebenfalls, mit dem Bild, das der Dienst von ihnen hat, als Vorschaubild.

Der **Ort beim Import** eines Ordners bestimmt, was mit dem Aufnahmeort eines Fotos geschieht: **Für alle behalten**, **Nur für mich** oder **Aus der Datei entfernen**. Pro Bild lässt sich der Ort später nur für sich behalten oder allen zeigen.

Nennt ein Bild keinen oder einen falschen Ort, setzt ihn, wer das Bild bearbeiten darf, von Hand als **Ort**: im Betrachter oder für mehrere ausgewählte Bilder auf einmal. Die Eingabe eines Namens wie *Zermatt* schlägt Orte vor, sofern die Administration die Vorschläge nicht ausgeschaltet hat; **Auf der Karte wählen** setzt den Ort mit einem Klick auf die Karte. **Ort entfernen** löscht ihn.

Nennt ein Bild keine oder eine falsche Aufnahmezeit, etwa ein Scan oder ein Foto einer Kamera mit falsch gestellter Uhr, setzt sie, wer das Bild bearbeiten darf, von Hand als **Aufnahmezeit**. Im Betrachter werden Datum und Uhrzeit sowie, falls bekannt, die **Abweichung von UTC** eingegeben und mit **Zeit setzen** übernommen; **Zurück zur Zeit der Datei** stellt die Zeit wieder her, welche die Datei selbst nennt. Für mehrere ausgewählte Bilder bietet **Zeit setzen…** die Wahl **Setzen auf**, die allen dieselbe Zeit gibt, und **Verschieben um**, die jedes Bild um dieselben Tage, Stunden und Minuten später oder früher legt; Bilder ohne Zeit werden nicht verschoben. Das Album, die Zeitachse und *An diesem Tag* verwenden danach die von Hand gesetzte Zeit, und jeder Download, jedes ZIP-Archiv und jede Kopie trägt sie in den EXIF-Daten des Bildes, während die gespeicherte Datei unverändert bleibt. Ein Video behält in seiner Datei die eigene Zeit.

Ein Bild oder eine Zeichnung, die auf der Seite oder auf dem Kopf steht, dreht, wer das Bild bearbeiten darf.
Im Betrachter drehen **Nach links drehen** und **Nach rechts drehen** das Bild um eine Vierteldrehung; für mehrere ausgewählte Bilder drehen dieselben Schaltflächen alle, wobei Videos und Bilder eines Datei-Shares bleiben, wie sie sind.
Das Album, seine Vorschaubilder und Präsentationen zeigen das Bild danach gedreht, die darauf gefundenen Gesichter drehen sich mit, und jeder Download, jedes ZIP-Archiv und jede Kopie eines JPEG, PNG oder WebP trägt die Drehung in den EXIF-Daten des Bildes, während die gespeicherte Datei unverändert bleibt; die Angaben nennen *von Hand gedreht*.
Zurückgedreht, wie die Datei steht, gilt das Bild nicht mehr als von Hand gedreht.
Der Zeicheneditor zeigt eine Zeichnung so, wie sie gezeichnet wurde, und eine daraus gespeicherte neue Version steht wie gezeichnet.

Wer ein JPEG-, PNG- oder WebP-Bild bearbeiten darf, bearbeitet es in der Ansicht mit **Bearbeiten…**: Man zieht den Rahmen oder seine Ecken, um das Bild zuzuschneiden, frei oder im gewählten **Seitenverhältnis** (**Original**, 1:1, 4:3, 3:2, 16:9), dreht es mit **Nach links drehen** und **Nach rechts drehen**, spiegelt es mit **Horizontal spiegeln** und **Vertikal spiegeln** richtet es mit **Geraderichten** um bis zu 45 Grad in jede Richtung gerade, wobei der Rahmen so weit schrumpft, dass keine leere Ecke bleibt, wählt einen **Stil** (**Warm**, **Kühl**, **Lebhaft**, **Verblasst**, **Schwarzweiss**, **Sepia**) und ändert **Helligkeit**, **Kontrast**, **Sättigung** und **Wärme**; **Zurücksetzen** macht alles rückgängig. Mit der Tastatur verschieben die Pfeiltasten den Rahmen, Umschalt mit einer Pfeiltaste ändert seine Grösse.
**Als neue Version speichern** speichert das bearbeitete Bild als neue Version des Bildes: Das Bild, wie es war, bleibt als ältere Version erhalten, und die neue behält Aufnahmezeit, Aufnahmeort und Kamera, als von Hand gesetzt, weil der Browser nichts davon in die Datei schreibt. Die auf dem Bild gefundenen Gesichter wandern samt Namen mit; was der Zuschnitt wegschneidet, entfällt, und wo die Erkennung eingeschaltet ist, werden die verschobenen Gesichter erneut gesucht. Ein Aufnahmeort, den die hochladende Person für sich behält, bleibt nur privat, wenn sie selbst das Bild bearbeitet; alle anderen speichern die neue Version ohne ihn. Ein Bild über 16 Megapixel wird ganz gespeichert, wo der Browser es zeichnen kann, sonst mit 16 Megapixeln, dem Höchsten, was die Browser von Telefonen zeichnen; der Editor sagt es. Zeichnungen bearbeitet man im Zeicheneditor; Videos, GIFs und Bilder einer Dateifreigabe werden hier nicht bearbeitet.

### Videos

Videos kommen auf denselben Wegen ins Album wie Bilder: hochgeladen, abgelegt, eingefügt, in einem ZIP-Archiv oder aus Google Fotos und geteilten iCloud-Alben, als MP4, WebM oder MOV (iPhone), je bis 2 GB, sofern die Administration keine andere Grenze gesetzt hat. Das Album behandelt sie danach wie Bilder: in Ordnern und Sammlungen, in der Zeitachse und auf der Karte, als Favoriten und Erinnerungen, mit Labels, Umbenennen, Verschieben, Löschen und dem ZIP-Download.

- Beim Hochladen nimmt der Browser ein Bild aus dem Video; das Album zeigt es auf der Karte zusammen mit der Dauer des Videos. Ein Video, das der Browser nicht abspielen kann, behält stattdessen ein Symbol.
- Aufnahmezeit und -ort, Dauer und Kamera werden aus dem Video selbst gelesen; **Ort beim Import** wirkt wie bei Fotos.
- Ein Klick spielt das Video im Betrachter ab. Ob ein MOV-Video abspielt, hängt vom Browser ab: Safari spielt es ab, andere Browser oft nur, wenn es als H.264 statt HEVC aufgenommen wurde. Sonst wählt man **Herunterladen**.
- Der Filter **Videos** zeigt nur Videos. Als PNG oder JPEG werden sie nicht exportiert.
- Beim Präsentieren ist ein Video eine Folie: Es zeigt sein Vorschaubild, bis die Leertaste oder ein Klick es startet, im Präsentationsfenster und nur dort mit Ton. Die Leertaste hält es wieder an; die Pfeiltasten gehen weiter. Es lässt sich nicht vergrössern und nicht mit dem Laserpointer zeigen.

### Duplikate

Bevor Bilder und Videos hochgeladen, abgelegt oder eingefügt werden, prüft der Browser, ob sie schon im Album sind, in allen Ordnern, die man lesen darf:

- **Dieselbe Datei**: ein Bild mit genau demselben Inhalt;
- **Sieht gleich aus**: dasselbe Bild erneut gespeichert, kleiner, in einem anderen Format oder ohne seinen Ort. Die Proportionen müssen gleich sein; ein anders zugeschnittenes Bild ist kein Duplikat.

Doppelt gewählte Dateien zählen ebenfalls. Werden Duplikate gefunden, listet ein Dialog jede Datei mit den Bildern, denen sie entspricht, und deren Ordnern. Angekreuzte Dateien werden übersprungen: **Angekreuzte überspringen** fügt die übrigen hinzu, **Alle hinzufügen** fügt alles hinzu, **Abbrechen** fügt nichts hinzu. Videos werden nur als Dateien verglichen. Kopien, die mit **Aus dem Album hinzufügen…** entstanden sind, sind keine Duplikate ihres Originals. Die Prüfung setzt eine sichere Verbindung (HTTPS) voraus; ohne sie werden Dateien ungeprüft hinzugefügt.

Die Ansicht **Duplikate** zeigt Gruppen von Bildern, die dieselbe Datei sind oder gleich aussehen, die neueste Gruppe zuerst, soweit der Raumfilter sie einschränkt. Dort wählt man Bilder aus und löscht sie wie in jeder Ansicht. **Duplikate löschen…** löscht sie nach einer Warnung alle auf einmal: Von jeder Menge derselben Datei bleibt ein Bild, eines, das ein Text zeigt oder das man nicht ändern darf, sonst das grösste, sonst das älteste. Kreuzt man das Feld an, werden auch Bilder gelöscht, die nur gleich aussehen, sodass von jeder Gruppe ein Bild bleibt. Gelöschte Bilder lassen sich nicht wiederherstellen. Bilder, die vor dieser Prüfung hinzugefügt wurden, werden verglichen, sobald das Album zu ihnen kommt: Die Ansicht nennt, wie viele noch warten, und vergleicht bei jedem Öffnen weitere.

### Gesichter und Personen

Öffnet man ein Bild, das man bearbeiten darf, sucht der Browser darauf nach Gesichtern; **Gesichter finden** im Betrachter sucht erneut. Unter **Personen auf dem Bild** hat jedes Gesicht ein Feld für den Namen: einen Namen eintippen oder einen der bereits vergebenen wählen. **Entfernen** nimmt ein Gesicht weg. Wer das Bild lesen darf, sieht die Namen und einen Rahmen um jedes Gesicht.

Die Ansicht **Personen** listet alle benannten Personen mit ihrem Gesicht und der Zahl der Bilder, die sie zeigen; ein Klick öffnet das Album dieser Person, das sich auch als Folien präsentieren lässt. **Gesichter in allen Bildern finden** sucht auf jedem angezeigten Bild nach Gesichtern, das man bearbeiten darf und das noch nie durchsucht oder, bei eingeschalteter Wiedererkennung, noch nicht erkannt wurde. Auch auf hochgeladenen Bildern wird nach dem Hochladen nach Gesichtern gesucht.

Gesichter werden im eigenen Browser gefunden; nichts wird anderswohin gesendet. Hat die Administration **Gesichter wiedererkennen** eingeschaltet, berechnet der Browser zu jedem Gesicht zusätzlich Zahlenwerte, mit denen das Album für ein Gesicht, das bereits benannten Gesichtern ähnelt, einen Namen vorschlägt, etwa *Ada?*. Diese Werte sind biometrische Daten: Man schaltet das nur ein, wenn die abgebildeten Personen einverstanden sind. Beim Ausschalten werden sie alle gelöscht; die Namen bleiben. Bilder, die vor dem Einschalten durchsucht wurden, werden erst erkannt, wenn sie erneut durchsucht werden: Nach dem Einschalten weist die Administration auf **Gesichter in allen Bildern finden** hin, und ein im Betrachter geöffnetes Bild wird von selbst erneut durchsucht.

Ist die Wiedererkennung eingeschaltet, zeigt das Album einer Person zusätzlich **Ist das Ada?**: Gesichter auf anderen Bildern, die man bearbeiten darf und die Ada mehr ähneln als allen anderen benannten Personen, die ähnlichsten zuerst. Man klickt die Gesichter an, die Ada zeigen, oder wählt **Alle wählen** und klickt die falschen wieder ab, dann **Gewählte bestätigen**. Nicht gewählte Gesichter bleiben unbenannt und werden später erneut vorgeschlagen. Vorgeschlagen werden nur Bilder, deren Gesichter bei eingeschalteter Wiedererkennung gesucht wurden.

### Ordner, die einen Fileshare zeigen

Ein Administrator kann einen Album-Ordner an einen Fileshare binden: ein Verzeichnis des Servers, etwa einen eingebundenen Samba-Share, oder einen S3-Bucket.
Der Ordner zeigt dann die Bilder des Shares und liest ihn nach einem Zeitplan neu.
Darunter enthält für jedes Verzeichnis des Shares ein eigener Ordner dessen Bilder; diese Ordner folgen dem Share und werden nicht von Hand erstellt, verschoben oder gelöscht, und ein von Hand geänderter Titel wird zurückgesetzt.
Der Share bleibt massgebend: Das Wiki behält von jedem Bild eine Vorschau, das Original bleibt, wo es liegt.

Ein solches Bild ist mit **Auf einem Fileshare** markiert.
**Original öffnen** öffnet es dort, wo es liegt, mit dem eigenen Zugriff auf den Share; der Share entscheidet, ob es sich öffnet.
Man versieht es mit Labels, benennt die Personen darauf, setzt Ort und Zeit und markiert es als Favorit wie jedes Bild.
Man benennt es nicht um, verschiebt oder löscht es nicht und fügt einem solchen Ordner keine Bilder hinzu: Man ändert die Dateien auf dem Share, und das nächste Lesen folgt.
Eine auf dem Share verschobene Datei behält, was auf ihr gesetzt wurde, solange ihr Inhalt gleich bleibt.
Eine vom Share verschwundene Datei verschwindet aus dem Album; kommt sie innert 30 Tagen zurück, kehrt sie mit ihren Labels und Namen zurück.
Wer ein solches Bild kopiert oder exportiert, erhält seine Vorschau.
Ein RAW einer Kamera zeigt als Vorschau das Bild, das die Kamera darin eingebettet hat, ein WebP sein Bild.
Ein Bild in einem Format, von dem der Server kein Bild zeigt, etwa HEIC eines Telefons, hat statt einer Vorschau ein Symbol; es bietet nur **Original öffnen** an, ebenso ein Video eines Shares.
Erlaubt ein Administrator einem S3-Share signierte Links, öffnet **Original öffnen** das Original über einen Link, den der Server für 15 Minuten signiert, unabhängig von den Berechtigungen des Shares.

### Einen Ordner verschieben

**Ordner verschieben** in einem offenen Ordner verschiebt ihn mit seinen Ordnern, Bildern und Videos in einen anderen Ordner oder auf die oberste Ebene eines Raums. Den Ort unter **Verschieben nach…** wählen und **Verschieben** klicken; der Pfad führt danach zum Ordner an seinem neuen Ort. Ein Ordner lässt sich auch auf einen Ordner im Baum oder auf einen übergeordneten Ordner im Pfad ziehen; auf **Alle Bilder** gezogen, kommt er auf die oberste Ebene seines Raums. Wird der Ordner in einen anderen Raum verschoben, fragt das Album zuerst nach: Danach entscheidet dieser Raum, wer ihn sehen und ändern darf. Verschieben darf einen Ordner nur, wer ihn und alles darin ändern und am Ziel etwas erstellen darf; in sich selbst oder einen Ordner darunter lässt er sich nicht verschieben.

### Einen Ordner in den Papierkorb verschieben

**Ordner in den Papierkorb** in einem offenen Ordner verschiebt ihn mit seinen Ordnern, Bildern und Videos in den Papierkorb, nachdem gesagt wurde, wie viel mitgeht. Seine Seite stellt ihn mit **Wiederherstellen** wieder her. Ein Ordner wird nicht verschoben, solange etwas ausserhalb, etwa eine Seite, noch verwendet, was darin ist; das Album nennt es.

**Sammlung in den Papierkorb** in einer offenen Sammlung verschiebt nur die Sammlung in den Papierkorb. Ihre Bilder und Videos bleiben, wo sie sind, mit ihren Labels; ihre Seite stellt sie mit **Wiederherstellen** wieder her.

### Eine PowerPoint-Präsentation importieren

Eine Präsentation wird zu einem Ordner von Folien, bereit zum Präsentieren mit ihren Foliennotizen. Im Album den Ordner öffnen, in den die Präsentation gehört, **Bilder hochladen** wählen und die *.pptx*-Datei wählen – oder sie einfach auf dem Ordner ablegen.

Im offenen Ordner entsteht ein Ordner mit dem Namen der Präsentation und öffnet sich. Jede Folie wird zu einem Bild, benannt nach ihrer Stelle und ihrem Titel, etwa *03 Unsere Ziele.png*, sodass das Album die Reihenfolge der Folien behält; die Notizen der Folie werden zu den Foliennotizen des Bildes. Ausgeblendete Folien werden weggelassen, wie eine Bildschirmpräsentation sie weglässt.

Eine Präsentationsdatei enthält keine Bilder ihrer Folien, deshalb zeichnet der Browser jede Folie selbst: Hintergründe, Text mit Aufzählungszeichen und Nummerierung, Formen, Bilder, Tabellen, SmartArt und Diagramme, in den Farben und Schriften der Präsentation. Diagramme werden aus den Werten gezeichnet, welche die Präsentation für sie speichert: Säulen und Balken, Linien, Flächen, Kreise, Ringe, Punkt-, Netz- und Wasserfalldiagramme, mit ihren Titeln, Legenden, Achsen und Datenbeschriftungen. Das Ergebnis kommt dem Original nahe, ist aber nicht immer gleich: Eine Schrift, die auf dem Computer fehlt, wird durch eine ähnliche ersetzt, sodass Zeilen anders umbrechen können, und Effekte wie Schatten fehlen. Ein Wasserfalldiagramm erscheint ohne seine Legende, deren Wörter von PowerPoint stammen, nicht aus der Präsentation. Andere Diagrammarten (etwa Blasen-, Kurs-, Treemap- oder Trichterdiagramme), eingebettete Objekte und Bilder in Formaten, die der Browser nicht anzeigen kann (etwa EMF), erscheinen als graue Flächen; das Album nennt dann, wie viele Folien sie enthalten.

Für exakte Folien exportiert man sie zuerst aus PowerPoint: **Datei › Exportieren › Dateityp ändern › PNG** (oder JPEG), **Alle Folien**. Dann die *.pptx*-Datei zusammen mit all diesen Bildern wählen oder zusammen mit einem ZIP-Archiv davon. Das Album übernimmt dann die Bilder, statt zu zeichnen, und ordnet sie den Folien über die Zahlen in ihren Namen zu, etwa *Folie1.PNG* oder *Slide1.PNG*. Passen sie nicht, wird nichts übernommen und das Album nennt, wie viele Folien und Bilder es gefunden hat.

Nur die Bilder und die Notizen gelangen auf den Server, nicht die Präsentationsdatei. Animationen, Übergänge, Videos und die Kommentare der Präsentation werden nicht übernommen; *.ppt*-Dateien älterer Versionen sind zuerst als *.pptx* zu speichern.

### Mit Bildern arbeiten

Ein Klick öffnet ein Bild mit seinen Angaben: Zeitpunkt und Ort der Aufnahme, Kamera, Belichtung, Labels und der zugehörige Eintrag. Das Menü (⋯) neben dem Namen auf der Karte eines Bildes bietet:

- **Umbenennen**: gibt dem Bild einen anderen Namen (siehe *Bilder und Dateien umbenennen*);
- **Kopieren**: um es mit Ctrl+V in eine Seite einzufügen; die Kopie kennt ihr Original und meldet, wenn es sich geändert hat;
- **Exportieren**: PNG, JPEG oder bei Zeichnungen SVG;
- **Einfügen** in die gerade bearbeitete Seite, **Löschen** und ältere Versionen.

Neben einem geöffneten Bild listet **Kommentare** die Kommentare zum Bild mit ihren Antworten.
Wer den Eintrag des Bildes bearbeiten darf, kommentiert das ganze Bild oder wählt zuerst **Bereich markieren** und zieht über das Bild; Escape bricht das Markieren ab.
Ein Bereich erscheint auf dem Bild mit der Nummer des Kommentars, und ein Klick darauf zeigt den Kommentar.
**Antworten**, **Erledigt** und **Löschen** funktionieren wie bei jedem Kommentar (siehe *Kommentare*), und Erwähnungen mit @Name benachrichtigen die Person.
Während man @ und den Anfang eines Namens tippt, werden Personen vorgeschlagen; die genannte Person erfährt es unter **Benachrichtigungen**, deren Link den Eintrag mit dem Kommentar öffnet.
Im Album zeigt eine Sprechblase mit einer Zahl am Fuss eines Bildes, wie viele Kommentare dazu noch offen sind.
Ein Bereich, der auf einer früheren Version des Bildes markiert wurde, wird auf einer neueren nicht gezeichnet; der Kommentar weist darauf hin.

**Mehrere auswählen** wählt viele Bilder auf einmal aus, um Labels hinzuzufügen, Favoriten zu markieren, sie in einen Ordner zu verschieben, sie mit **Als ZIP herunterladen** herunterzuladen oder sie mit **Löschen** auf einmal zu löschen; **Alle angezeigten auswählen** wählt alle gezeigten Bilder. Unter **Mehr** stehen Ausblenden, Ort, Zeit und Drehen.

In den Ordnern verschiebt oder kopiert man ein Bild, indem man es auf einen Ordner zieht: auf einen Ordner im Baum links oder auf einen übergeordneten Ordner im Pfad oben. Beim Loslassen bietet ein Menü **Hierher verschieben** und **Hierher kopieren** an; Escape lässt das Bild, wo es ist. Wer beim Loslassen Strg oder Alt gedrückt hält, kopiert ohne Menü, mit Umschalt verschiebt man ohne Menü. Ein ausgewähltes Bild nimmt alle ausgewählten Bilder mit. Ein verschobenes Bild bleibt dasselbe Bild: Alle Versionen, Labels, Elementnotizen, der Ort und die Favoriten-Markierungen gehen mit, und Kopien in Seiten finden ihr Original weiterhin. Ein Bild, das man nicht ändern darf, das ein Text zeigt oder das geschützt ist, und ein Bild oder eine Zeichnung mit Kommentaren bleiben, wo sie sind; das Album nennt sie mit dem Grund. Ohne Maus wählt man die Bilder aus und nutzt **In Ordner verschieben…**, das sie auf dieselbe Weise verschiebt.

### Bilder und Dateien umbenennen

Wer ein Bild bearbeiten darf, benennt es im Album um: das Menü **…** der Karte öffnen und **Umbenennen** wählen. Der Name auf der Karte wird zum Eingabefeld. **Enter** oder ein Klick daneben speichert; **Escape** behält den bisherigen Namen. In der Dateiliste einer Seite tut **Umbenennen** neben **Löschen** dasselbe für jede Art von Datei, auch für Dokumente und Videos.

- Man tippt nur den Namen: Der Dateityp bleibt. Eine Zeichnung bleibt eine Zeichnung, und aus *IMG_0042.JPG* wird mit *See* der Name *See.JPG*.
- Alle Versionen der Datei erhalten den neuen Namen, auch die älteren Versionen einer Zeichnung.
- Kopien des Bildes in anderen Seiten behalten ihren Namen, ebenso die Bildunterschriften in einem Text.
- Wird eine Zeichnung neu gezeichnet, behält die neue Version den Namen.

### Bilder präsentieren

Das Album präsentiert die Bilder, die es gerade zeigt, als Folien: einen Ordner oder eine Sammlung öffnen, nach Wunsch mit der Suche oder einem Label eingrenzen und **N Bilder präsentieren** wählen. Die Folien eines Ordners oder einer Sammlung folgen seiner Reihenfolge der Folien (siehe *Folien von Hand ordnen*); noch nicht eingereihte Bilder folgen danach, nach Namen, Zahlen nach ihrem Wert, also *2 Plan* vor *10 Ausblick*.

Der Klick öffnet ein zweites Fenster, das **Präsentationsfenster**, für den Projektor oder einen zweiten Bildschirm. Das Fenster des Albums wird zum **Referentenfenster**. Es zeigt die aktuelle und die nächste Folie, die Foliennotizen, die Zeit seit dem Start und die Uhrzeit sowie eine Leiste aller Folien; ein Klick auf eine Folie in der Leiste springt dorthin. Hat der Browser das zweite Fenster blockiert, Pop-ups für diese Seite erlauben und **Präsentationsfenster** wählen. Im Präsentationsfenster füllt **Vollbild** oder **F** den Bildschirm.

Beide Fenster gehorchen denselben Tasten und Schaltflächen:

| Was | Wie |
|---|---|
| Nächste oder vorherige Folie | Pfeiltasten, Bild auf/ab, Leertaste, die Schaltflächen; ein Klick ins Präsentationsfenster blättert weiter |
| Erste oder letzte Folie | Pos1, Ende |
| Zoom | + und −, die Schaltflächen oder das Mausrad dort, wohin es zeigt; eine vergrösserte Folie mit der Maus verschieben; **0** oder ein Doppelklick zeigt die ganze Folie |
| Laserpointer | **L** oder **Laser**, dann mit der Maus zeigen; der rote Punkt erscheint in beiden Fenstern |
| Schwarzer Bildschirm | **B** oder **Schwarz**, nochmals für die Folie |

Präsentations-Fernbedienungen, die Bild auf und Bild ab senden, funktionieren ebenfalls. **Beenden** schliesst das Präsentationsfenster und kehrt ins Album zurück.

**Foliennotizen** gehören zu einem Bild; auf seiner Karte im Album heissen sie Elementnotizen. Man schreibt sie dort mit **Elementnotizen hinzufügen** oder im Referentenfenster mit **Notizen bearbeiten**. Wer das Bild bearbeiten darf, schreibt sie; wer das Bild sieht, liest sie. Die Notizen bleiben bei allen Versionen einer Zeichnung erhalten.
Unter den Notizen listet das Referentenfenster die Kommentare zur Folie und nimmt neue zur ganzen Folie entgegen; Bereiche markiert man im Album (siehe *Mit Bildern arbeiten*).

Beide Fenster müssen im selben Browser auf demselben Computer laufen. Personen an anderen Orten folgen über Bildschirmfreigabe.

### Foliensatz in einem Text

Beim Bearbeiten fügt **Einfügen…** → **Foliensatz…** die Bilder eines Album-Ordners oder einer Sammlung als Foliensatz in den Text ein. Der Dialog bietet unter **Album-Ordner oder Sammlung** die Ordner, die man lesen darf, zeigt die ersten Folien zur Kontrolle und nimmt eine **Beschriftung**. **Foliensatz einfügen** kopiert die Folien in der Reihenfolge des Ordners und mit ihren Sprechernotizen in den Eintrag; eine Zeile im Editor zeigt, wie weit das Kopieren ist. Eine Präsentationsdatei (.pptx) wird zuerst im Album in einen Ordner importiert (siehe *Eine PowerPoint-Präsentation importieren*).

Der Foliensatz hält die Folien so fest, wie sie beim Speichern waren: Spätere Änderungen im Album ändern ihn nicht, und jede frühere Version des Textes zeigt die Folien, die sie damals zeigte. Haben sich die Folien im Ordner geändert, sagt der Foliensatz das; beim Bearbeiten kopiert **Aus dem Ordner aktualisieren** sie neu. **Foliensatz ändern…** wählt einen anderen Ordner oder ändert nur die Beschriftung. Die Sprechernotizen der festgehaltenen Folien ändert, wer den Text bearbeiten darf, etwa im Referentenfenster.

Beim Lesen zeigt der Foliensatz die aktuelle Folie, darunter eine Leiste aller Folien. Man blättert mit **Vorherige Folie** und **Nächste Folie** (‹ und ›), mit einem Klick in die Leiste oder, nachdem man in die Folie geklickt hat, mit den Pfeiltasten, Bild auf/ab, Leertaste, Pos1 und Ende. **Vollbild** zeigt die Folie allein. **Präsentieren** öffnet das Referentenfenster mit den Foliennotizen und das Präsentationsfenster für den Projektor, wie im Album (siehe *Bilder präsentieren*); **Beenden** kehrt zum Text zurück.

Die Folien sind Dateien des Eintrags: Sie gelten mit den Rechten des Textes, ein geschützter Foliensatz schützt seine Folien, und der Ordner im Album darf gelöscht werden, ohne dass der Text seine Folien verliert. Die Kopien erscheinen nicht im Album, auch ältere Kopien nach einer Aktualisierung nicht; sie stehen unter den Dateien des Eintrags. Ein Foliensatz, der vor dieser Änderung eingefügt wurde, zeigt den Ordner, wie er jetzt ist, und hält seine Folien beim nächsten Bearbeiten fest. Exporte nennen den Foliensatz mit seiner Beschriftung und der Zahl seiner Folien, statt die Folien zu zeigen.

### Folien von Hand ordnen

Ein Ordner oder eine Sammlung behält eine eigene Reihenfolge der Folien, für alle gleich, die ihn lesen. Ein geöffneter Ordner oder eine Sammlung zeigt die Bilder unter **Reihenfolge der Folien** in der Reihenfolge, in der sie präsentiert werden; das ist die Standardansicht. **Neueste zuerst** zeigt sie stattdessen nach Datum, und dieser Browser behält die Wahl. Wer den Ordner oder die Sammlung bearbeiten darf, zieht ein Bild auf ein anderes: Auf dessen linke Hälfte fallen gelassen, kommt es davor, auf die rechte Hälfte danach. Ausgewählte Bilder werden gemeinsam verschoben. Ohne Maus bietet das Menü eines Bildes **Eine Stelle nach vorne** und **Eine Stelle nach hinten**.

Im Referentenfenster werden die Folien der Leiste ebenso gezogen; die Reihenfolge wird sofort gespeichert, und das Präsentationsfenster folgt.

Später hinzugefügte Bilder folgen nach den eingereihten, nach Namen; eine neue Version einer Zeichnung behält ihren Platz. **Nach Namen ordnen** verwirft die von Hand gesetzte Reihenfolge. Um ein Bild hinter das letzte gezeigte zu setzen, während weitere folgen, zuerst **Mehr anzeigen** wählen.

## Zeichnungen und Whiteboards {#whiteboards}

### Zeichnungen

**Einfügen… → Zeichnung** erstellt eine Zeichnung im Text. Der Zeichnungseditor bietet Paletten für ArchiMate, BPMN, Netzwerk- und IT-Symbole. Eine Zeichnung wird als Bild ihrer Seite gespeichert, mit allen Versionen.

### Live-Whiteboards

Jede Zeichnung lässt sich mit **Als Whiteboard öffnen** öffnen: Bis zu 20 Personen und KI-Agenten zeichnen gleichzeitig darauf, wobei jedes Element gesperrt ist, solange jemand daran arbeitet. Ein Whiteboard bietet farbige Notizen (**Notiz**), eine **Abstimmung** mit einer Anzahl Stimmen pro Person (das Ergebnis wird als Kommentar festgehalten), einen **Timer** und **Präsentieren**, dem die anderen Bild für Bild folgen. Kommentare lassen sich an einzelne Elemente setzen. Das Modul **Whiteboards** listet die Whiteboards in Verwendung und die Zeichnungen auf, die man öffnen kann; **Neues Whiteboard** erstellt eines.

Solange Personen an einem Whiteboard arbeiten, lässt sich die Zeichnung nicht allein bearbeiten; die Seite bietet stattdessen den Beitritt an.

**Prozess** setzt ein BPMN-Modell oder einen Prozess einer Prozess-Engine auf ein Whiteboard wie auf eine Zeichnung; alle auf dem Whiteboard sehen es sofort.

## Karten der Zusammenhänge {#starmap}

### Sternenkarte eines Raums

Die **Sternenkarte** zeichnet die Einträge, Bilder und gemeinsamen Labels eines Raums als Karte: Einträge zeigen die Symbole des Seitenbaums, ein Blatt für eine Seite und eine abgehakte Box für eine Aufgabe, gestapelt, wenn Einträge darunter auf der Karte stehen, und nach Typ eingefärbt; eine erledigte Aufgabe ist grün gefüllt, und Grün bleibt ihr vorbehalten; Quadrate für Bilder, Rauten für Labels, gestrichelte Ränder für Einträge anderer Räume. Linien zeigen Seitenbaum, Beziehungen, Erwähnungen, Einbettungen und Kopien. Ziehen verschiebt die Karte, ein gezogener Knoten nimmt seine Nachbarn mit; das Mausrad zoomt. Wählt man einen Knoten, erscheinen seine Angaben. Ein Doppelklick auf einen Knoten (oder Umschalt+Enter) zeigt nur ihn mit seiner Nachbarschaft bis zu einer gewählten **Tiefe** (**Vertiefen**); Escape geht einen Schritt zurück.

Die Filter, die Angaben des gewählten Knotens und die Liste der Auswirkungen stehen in einer Spalte rechts der Karte, auf einem schmalen Bildschirm darüber.
Ein gezogener Knoten bleibt, wo man ihn ablegt, und leuchtet, bis man ihn löst: **Diesen Knoten lösen** in seinen Angaben oder **Lösen** auf der Karte für alle.
**Einpassen** zeigt alles Sichtbare, abgelegte Knoten eingeschlossen; **Vergrössern** und **Verkleinern** (+ und −) zoomen.
**Auf der Karte suchen** findet Einträge auch über den Benutzernamen der Personen, die sie erstellt oder geändert haben, und die Angaben eines Eintrags nennen, wer ihn erstellt und wer ihn geändert hat.

Unter **Anzeigen** blendet **Erledigte Aufgaben** die erledigten Aufgaben mit ihren Linien aus, sodass die offene Arbeit hervortritt; der Schalter erscheint, solange die Karte eine erledigte Aufgabe zeigt.

Die Sternenkarte öffnet mit **Alle Räume**: Die Karte zeigt die Einträge aller Räume, die man lesen darf, mit Baum, Beziehungen und gemeinsamen Labels. Auch ihre Fotos und Zeichnungen stehen darauf, jedes mit der Seite oder Aufgabe verbunden, die es enthält, eine Kopie mit ihrem Original; zuerst kommen jene, die ein Text zeigt, damit ein grosses Album sie nicht verdrängt. Sind es mehr, als eine Karte zeigt, steht jede Wolke für die Einträge eines Typs in einem Raum, so gross wie ihre Anzahl und in der Farbe ihres Raums (bei mehr als sechs Räumen wiederholen sich die Farben); die Wolken eines Raums liegen beieinander, ohne einander zu überdecken, und eine gestrichelte Umrandung in seiner Farbe fasst sie zusammen; die Räume halten Abstand zueinander, sodass sich ihre Umrandungen nicht überschneiden, und Linien zählen die Verbindungen zwischen ihnen; **Karte des Raums öffnen** oder ein Doppelklick (oder Umschalt+Enter) führt von einer Wolke zur Karte ihres Raums, und die Legende erklärt die Wolken, solange die Karte welche zeigt; wählt man in der Raumauswahl einen Raum, zeigt die Karte nur ihn. **Label in allen Räumen zeigen** grenzt die Karte auf die Einträge ein, die ein Label tragen, in allen Räumen, und auf die Bilder, die es als Album-Label tragen, jedes mit der Seite oder Aufgabe, die es enthält; vorgeschlagen werden die verwendeten Labels von Einträgen und Bildern. Auf beiden Karten verbindet die Raute eines Labels auch die Bilder, die es als Album-Label tragen.

### Auswirkungen

Aus den Angaben eines Knotens zeigt **Auswirkungen**, was von einem Eintrag oder Bild abhängt (**Betroffen**) oder wovon er abhängt (**Abhängig von**), bis zu einer gewählten Tiefe. Die Liste ordnet die erreichten Einträge nach Abstand. Das ist vor dem Ändern oder Löschen von etwas Zentralem nützlich.

### Sternenkarte im Text

Beim Bearbeiten fügt **Einfügen…** → **Sternenkarte…** eine Sternenkarte in den Text ein. Der Dialog legt fest, wie die Karte beginnt: der Raum (**Raum dieses Eintrags**, **Alle Räume** oder ein bestimmter Raum), was sie **Zeigt** (die ganze Karte oder das Umfeld dieses Eintrags bis Tiefe 1 bis 3), **Nur Einträge und Bilder mit dem Label**, ein Suchtext, die anzuzeigenden Typen (**Diese Typen zeigen**, anfangs alle angekreuzt) und ob erledigte Aufgaben, Labels, Einträge anderer Räume und Bilder angezeigt werden (**Zeigen**); angezeigt wird, was angekreuzt ist, wie in den Filtern der Karte; **Karte zeigen** fügt sie ein, und **Sternenkarte ändern…** ändert sie später.
Eine Zeile über der Karte nennt, wie sie eingegrenzt ist. Lesende sehen nur, was sie lesen dürfen, und können beim Lesen die Suche, die **Filter** und die Tiefe ändern; davon wird nichts gespeichert, und der Text beginnt wieder wie gewählt. Zeigt die Karte das Umfeld dieses Eintrags, ist der Eintrag selbst immer sichtbar, auch wenn sein Typ nicht angekreuzt ist. Ein Klick auf einen Eintrag öffnet ihn, ein Bild öffnet seinen Eintrag, ein Label seine Seite und eine Wolke die Karte ihres Raums. Die Seite scrollt an der Karte vorbei; Ctrl und das Mausrad zoomen sie. Die **Legende** ist unter der Karte eingeklappt. Exporte nennen die Karte, statt sie zu zeichnen.

### Sternenkarte der Labels

Der Reiter **Labels** zeigt jedes Label als Stern: Je grösser der Stern, desto mehr Einträge tragen es; Linien verbinden Labels, die gemeinsam vorkommen. Man filtert nach Labels, mit oder ohne verbundene Labels, und nach einer Mindestanzahl. **Als Liste** zeigt dasselbe als Tabelle.

## Inhalte schützen

### Einen Eintrag einschränken

Unter **Zugriff** wählt, wer einen Eintrag bearbeiten darf, **Für Personen oder Gruppen schützen**: für **Lesen und Bearbeiten** oder für **Nur Bearbeiten** (alle im Raum lesen weiterhin). **Nur ich darf lesen und bearbeiten** ist der kurze Weg. Eine Einschränkung gilt auch für die Unterseiten und gewährt nie mehr als die Raumrolle. **Einschränkung aufheben** öffnet den Eintrag wieder für den Raum.

### Textstellen und Blöcke schützen

Einzelne Wörter, Absätze oder ganze Blöcke (eine Überschrift mit ihrem Abschnitt, ein Bild, eine Tabelle) lassen sich schützen: beim Bearbeiten markieren, **Schützen** wählen und die Personen und Gruppen nennen, die sie lesen dürfen. Alle anderen sehen einen Platzhalter, der nennt, wer entscheidet. Eine geschützte Stelle lässt sich für weitere Personen freigeben (**Leser ändern**), entschützen oder endgültig löschen.

Lesen dürfen Personen mit Konto und Gruppen mit mindestens einem Mitglied, das ein Konto hat;
andere Namen werden abgelehnt.
Ein Leser, der niemanden erreicht — vor dieser Prüfung genannt oder eine Gruppe, deren letztes Mitglied gegangen ist —, erscheint in der Leserliste als *erreicht niemanden* und ist unter **Leser ändern** als *Erreicht niemanden* markiert;
man entfernt ihn vor dem Speichern.

### Freigabe beantragen

Ein Klick auf eine verborgene Stelle oder einen verborgenen Block erklärt sie und bietet **Freigabe beantragen** an. Der Antrag wird zur Aufgabe für die verantwortliche Person der Seite oder für die Person, die den Inhalt geschützt hat; er erscheint in deren Aufgabenliste. **Freigeben** oder **Ablehnen** beantwortet ihn, und die antragstellende Person wird benachrichtigt.

### Schützenswerte Daten und Datenschutz

Speichert jemand ein Passwort, einen Schlüssel oder eine Kontonummer, schränkt Orbithek den Eintrag sofort auf die speichernde Person ein und teilt ihr dies mit. Hat die Administration Datenschutz-Regelwerke aktiviert, werden Inhalte, die auf besonders schützenswerte Personendaten hinweisen, als Entwurf gehalten, den nur Personen mit Bearbeitungsrecht lesen, bis eine zweite Person sie freigibt.

## Exportieren und drucken

**Exportieren** auf einer Seite bietet:

- **PDF (drucken)** und **Word (.docx)**, jeweils auch **mit Unterseiten (Handbuch)**;
- **Markdown mit Bildern (.zip)**, auch mit Unterseiten;
- jede Tabelle des Textes als **CSV**.

Hat der Typ der Seite eine Word-Vorlage, verwendet der Word-Export sie. Listen von Einträgen und Abfrageergebnisse lassen sich als CSV exportieren.

## Prozess-Engines {#process-engines}

Hat die Administration eine Prozess-Engine angebunden, kann ein Text deren Prozesse als BPMN-Diagramme zeigen, mit einer Operations-Sicht der Zählungen, sowie ihre Formulare, Entscheidungen und Architekturskizzen und Startformulare, die beim Absenden einen Prozess starten.

![Die Prozess-Engines unter Administration](img/de/engines.png)

![Eine Engine: ihre ID, ihr Name und ihre Adresse](img/de/engine-form.png)

![Diesen Server mit der Engine verbinden](img/de/engine-connect.png)

Administratoren finden auf der Seite einer Engine **Signaturschlüssel dieses Servers**: das Dokument, mit dem sich dieser Server bei Engines ausweist, und **Signaturschlüssel ersetzen** für einen Schlüssel, der in andere Hände gelangt sein könnte. Der Schlüssel gilt für alle Engines; jede Engine muss das Dokument neu lesen, bevor sie Anfragen dieses Servers annimmt.

Tasks einer Engine können als verknüpfte Aufgaben in einem Raum erscheinen. Unter **Konto und Passwort → Verbundene Engines** verbindet man das eigene Konto mit einer Engine; danach übernimmt man einen Task, gibt ihn zurück und schliesst ihn mit seinem Formular direkt in Orbithek ab (**Übernehmen**, **Zurückgeben**, **Abschliessen…**). Titel und Felder einer verknüpften Aufgabe gehören der Engine; sie endet, wenn die Engine sie beendet. Wo eine Regel der Administration es vorsieht (**Wer den Task hält, kommt in**), nennt ein Feld der Aufgabe, wer sie hält: das Konto, das als diese Person mit der Engine verbunden ist.

## KI-Assistenten {#ai}

**KI-Zugang** erklärt, wie ein KI-Assistent über das Model Context Protocol (MCP) Seiten liest, durchsucht und schreibt, stets mit genau den eigenen Rechten:

- Für Assistenten auf dem eigenen Rechner erstellt man ein Token (**Lesen und Schreiben** oder **Nur lesen**) und kopiert die vorbereiteten Einstellungen für den eigenen Client.
- Gehostete Assistenten wie Claude registriert die Administration einmal; danach genehmigt jede Person den Assistenten bei der ersten Nutzung und kann die Genehmigung später widerrufen.

Ein Assistent kann eine Seite oder Aufgabe mit allem darunter verschieben, zum Beispiel in die eigene Tagesnotiz, überall dorthin, wohin man sie selbst verschieben dürfte; dabei kann sich ändern, wer sie liest, da die Einschränkungen und Rollen des neuen Orts gelten. Löschen, Einschränkungen und Administration stehen Assistenten bewusst nicht zur Verfügung.

## Das eigene Konto {#account}

**Konto und Passwort** im Kontomenü enthält:

- das **Profilbild**, das neben dem Namen erscheint;
- der **Anzeigename**, mit dem man angesprochen wird, etwa in der Begrüssung auf der Startseite; bleibt er leer, wird der Benutzername verwendet;
  meldet man sich über Single Sign-on an, wird der Name, den die Anmeldung der Organisation übermittelt, einmalig als Anzeigename übernommen, sofern man selbst noch nie einen festgelegt hat;
- die **Sprache** der Oberfläche;
- die **Darstellung**: wie das System, hell, dunkel oder *Cockpit*;
- **Passwort ändern**;
- **API-Token** für Skripte und Werkzeuge, jeweils mit Ablaufdatum; ein Token wird nur einmal angezeigt und lässt sich widerrufen; das Erstellen fragt erneut nach dem Passwort;
- **Nachrichtenkanäle**: eine E-Mail-Adresse und Webhooks für Benachrichtigungen; eine andere E-Mail-Adresse fragt erneut nach dem Passwort, weil ein Zurücksetzen des Passworts dorthin geschickt wird;
- **Verbundene Engines**.

## Governance

Das Modul **Governance** zeigt für jeden Raum, in dem man eine Rolle hat, die Befunde, die Aufmerksamkeit brauchen:

- **Schützenswerte Daten**: Einträge, die Passwörter, Schlüssel oder Kontonummern zu enthalten scheinen;
- **Unverändert** seit einem Jahr (oder einer gewählten Anzahl Tage);
- **Unplausibel**: formale Widersprüche, etwa ein Ende vor dem Beginn;
- **Personendaten**, die besonders schützenswert sind, sofern Datenschutz-Regelwerke aktiv sind;
- **Wiederprüfung**: Einträge, deren Typ eine periodische Prüfung verlangt; **Als geprüft markieren** bestätigt sie.

Wer einen Eintrag zuletzt geändert hat, gilt als verantwortlich und sieht die eigenen offenen Befunde in den Benachrichtigungen.

## Administration {#administration}

Die Administration findet unter **Administration**:

- **Kontoanträge**, **Benutzer und Systemrollen**, **Gruppen** und **Raumrolle vergeben**;
  Unter **Kontoanträge** legt die Administration auch fest, ob eine erste Anmeldung über Single Sign-on ein Konto ohne Rollen anlegt.
  Ausgeschaltet melden sich damit nur Personen an, deren Konto beim Anbieter bereits mit einem Konto hier verknüpft ist; vor dem Einrichten von Single Sign-on ausschalten, wenn es nur bekannten Personen offenstehen soll;
- **Räume**: Räume erstellen, ihre Einstellungen öffnen, einen Raum in den Papierkorb legen und wiederherstellen oder endgültig löschen;
  Unter **Räume** entscheidet die Administration auch über die Raumanträge: **Genehmigen** fragt nach Schlüssel, Name und Rolle der antragstellenden Person und erstellt dann den Raum; **Ablehnen** fragt nach einer Begründung, die die antragstellende Person liest. Ob Raumanträge angenommen werden, wird unter **Kontoanträge** neben den Kontoanträgen festgelegt; solange Anträge warten, zeigt der Konto-Knopf einen Punkt.
  Ein neuer Antrag erscheint auch in den Benachrichtigungen der Administration, mit einem Link zur Administration, und erreicht ihre Nachrichtenkanäle über die Zusammenfassung.
- **Typen**: Typen in einem Formular anlegen und ändern — Name, Text, Felder mit ihrer Art und ihren Optionen, Workflow mit Status und Übergängen (oder einfach *offen → erledigt*), Starttext und **Überschriften neuer Einträge nummerieren** — für die ganze Installation oder für einen Raum; der Typ als JSON bleibt unter **Erweitert**. Typen entstehen auch aus den Vorlagen;
- **Backup** (auch zeitgesteuert in ein Verzeichnis, per WebDAV, S3, FTPS oder SFTP) und **Speicher**;
- **Papierkorb: Aufbewahrungsfrist**: Ohne Einstellung bewahrt der Papierkorb alles auf. Mit einer Frist von mindestens sieben Tagen und eingeschaltetem **Überfällige Einträge jeden Tag um 04:00 Uhr (Serverzeit) endgültig entfernen** entfernt der Server jede Nacht, was länger im Papierkorb eines Raums liegt, mit allem, was mitverschoben wurde; das lässt sich nicht rückgängig machen. Die Karte zeigt, wie viele Einträge der Papierkorb enthält und wie viele jetzt entfernt würden, und **Überfällige Einträge jetzt entfernen** startet einen Lauf sofort. Räume im Papierkorb werden nicht berührt, und ein Raum, dessen Administratoren eine eigene Frist oder keine festgelegt haben, hält sich an diese;
- **Direktnachrichten**: wie viele Tage Unterhaltungen ihre Nachrichten behalten und wie lange eine Unterhaltung erhalten bleibt, wenn keiner ihrer Beteiligten mehr ein Konto hat; 0 behält sie. Jede Nacht um 05:00 (Serverzeit) entfernt der Server endgültig, was älter ist, ausser durch eine Einsicht gesperrte Unterhaltungen; der Abschnitt nennt, was die gespeicherten Regeln jetzt entfernen würden, und **Jetzt entfernen** entfernt es. Die Systemrolle **Einsicht** wird unter **Benutzer und Systemrollen** neben den anderen vergeben;
- **Kalender anderer Dienste**, **Album: ältere Versionen**, **Fileshares**, **Konnektoren** und **Prozess-Engines**.
  Unter **Fileshares** wird ein Album-Ordner an ein vom Betrieb freigegebenes Verzeichnis oder an einen S3-Bucket gebunden und sofort (**Jetzt lesen**, **Probelauf**) oder nach Zeitplan gelesen.
  Wer den Ordner lesen darf, sieht jedes Bild, das der Server auf dem Share lesen kann; ein Lauf, der mehr als die Hälfte der Bilder eines Shares zurückziehen würde, zieht keines zurück bis **Rückzug bestätigen**.
  **Originale über signierte Links öffnen** lässt die Leserinnen und Leser des Ordners eines S3-Shares dessen Originale über Links öffnen, die der Server für 15 Minuten signiert;
  Unter **Konnektoren** liest ein Atlassian-Import eine Cloud-Site oder, mit **Ausgabe** auf **Data Center oder Server (nur Bereiche)**, die Bereiche einer Site, die die Organisation selbst betreibt, angemeldet mit einem persönlichen Zugriffstoken; das Formular nennt die Variablen der Umgebung des Servers, die die Zugangsdaten enthalten;
- **Erscheinungsbild (Corporate Design)**: Logo, Farben, Hintergrund, Schriften und ein fertiges Theme, darunter *Capacity*, ein ruhiges Erscheinungsbild für Notizen in Hell und Dunkel;
- **Word-Vorlagen**, **Datenschutz-Regelwerke**, **Import** und das **Audit-Protokoll**.

Die Raumadministration verwaltet Mitglieder und Rollen ihres Raums unter den **Einstellungen** des Raums. Dort legt sie unter **Eintragstypen dieses Raums** mit demselben Formular auch die eigenen Typen des Raums an, ändert und entfernt sie oder beginnt mit einer Vorlage. Entfernt wird ein Typ erst, wenn kein Eintrag und kein Kanban ihn nutzt.

Eine Rolle geht nur an eine Person mit Konto oder an eine Gruppe mit mindestens einem Mitglied;
alles andere wird mit einer Meldung abgelehnt.
Eine Rolle, die niemanden erreicht — vor dieser Prüfung vergeben oder an eine Gruppe, deren letztes Mitglied gegangen ist —, ist in der Liste als **Unbekannt** oder **Keine Mitglieder** markiert;
sie lässt sich nicht ändern, nur entziehen.

Mitglieder von Gruppen und Inhaber von Systemrollen sind Konten;
eine Gruppe gilt nur dann als Gruppe mit Mitgliedern, wenn eines davon ein Konto hat.

Unter **Gruppen** erscheint ein Mitglied, das ohne Konto gespeichert wurde, mit seiner ID und der Markierung **Kein Konto**, eine Gruppe aus nur solchen Mitgliedern mit **Erreicht niemanden**;
man entfernt sie mit ×.
Systemrollen, die von IDs ohne Konto gehalten werden, stehen unter **Benutzer und Systemrollen** als **Systemrollen ohne Konto**, mit einer Schaltfläche zum Entziehen jeder Rolle;
ein solcher Inhaber zählt nicht als letzte Administratorin oder letzter Administrator.
Das Entziehen einer Systemrolle, das Entfernen einer Person aus einer Gruppe und das Widerrufen der Freigabe eines Assistenten fragen vorher nach, wie das Entziehen einer Raumrolle.

Unter **Benutzer und Systemrollen** beendet **Sperren** die Sitzungen eines Kontos sofort und verhindert jede Anmeldung — mit Passwort, Single Sign-on, API-Token oder verbundenen Assistenten — bis **Reaktivieren**;
das Konto behält seine Rollen, Token und Einstellungen und ist als **Gesperrt** markiert.
**Löschen** entfernt ein Konto endgültig, nachdem sein Benutzername nochmals eingegeben wurde:
Rollen in Räumen, Gruppenmitgliedschaften, Systemrollen, Anmeldungen, Token, Freigaben für Assistenten, Verbindungen zu Prozess-Engines, Kalender anderer Dienste und persönliche Einstellungen gehen, und der Benutzername ist für ein neues Konto frei.
Inhalte und Verlauf bleiben und nennen es als **Gelöschtes Konto**.
Beides wird weder für das eigene Konto noch für die letzte Administratorin oder den letzten Administrator angeboten, die sich anmelden können;
eine gesperrte Administratorin oder ein gesperrter Administrator zählt nicht.
Frühere Einträge des Kontenjournals und Sicherungen enthalten weiterhin, was sie enthielten, bis sie ersetzt werden.

## Konnektoren {#connectors}

Konnektoren halten Räume mit externen Quellen aktuell. Sie werden unter **Administration → Konnektoren** von der Administration eingerichtet; jede Quelle ist ein eigener Konnektor, höchstens 20 je Installation. Das Fragezeichen neben der Überschrift eines Konnektors öffnet den Abschnitt dieses Kapitels zu seiner Art.

### Einen Konnektor einrichten {#connectors-setup}

1. Mit **Neuer Konnektor** und der gewünschten Art (in Klammern auf der Schaltfläche) beginnen. Die Vorlage der Art füllt die Einstellungen vor.
2. Eine **Kennung** vergeben: Kleinbuchstaben, Ziffern, Punkte und Bindestriche, höchstens 40 Zeichen. Sie nennt die Quelle in der Herkunft jedes Eintrags und lässt sich später nicht ändern.
3. Einen **Name** wählen, unter dem der Konnektor in der Liste erscheint.
4. Den **Raum des Katalogs** wählen, in den der Konnektor schreibt. Ohne Raum lässt er sich weder ausführen noch automatisch abgleichen (ausser beim Atlassian-Import, der seine Räume selbst bestimmt).
5. Die Quelle einstellen, wie es die Art verlangt (siehe die folgenden Abschnitte).
6. Unter **Was der Konnektor schreibt** den **Typ der Einträge** wählen und dessen Felder den Werten der Quelle zuordnen.
7. Optional eine Person unter **Beobachtet neue Seiten** wählen und unter **Abgleich alle … Stunden** das Intervall festlegen (1 bis 744 Stunden).
8. **Speichern**, dann **Probelauf**. Erst wenn der Bericht des Probelaufs stimmt, **Jetzt abgleichen** oder **Automatisch abgleichen** einschalten.

Zugangsdaten werden nie in den Einstellungen gespeichert. Braucht eine Quelle ein Token, setzt der Betrieb es in der Umgebung des Servers, in einer Variable `OT_CONNECTOR_<KENNUNG>_TOKEN`; die Kennung steht darin in Grossbuchstaben, jedes andere Zeichen als Ziffern und Buchstaben als `_`. Der Konnektor `opendata.swiss` liest also `OT_CONNECTOR_OPENDATA_SWISS_TOKEN`. Die Seite des Konnektors zeigt den Namen der Variable und ob sie gesetzt ist, nie ihren Wert.

Ein Konnektor erreicht nur Adressen im öffentlichen Internet. Für Quellen im eigenen Netz des Servers muss der Betrieb `OT_CONNECTOR_ALLOW_PRIVATE=on` setzen.

### Abgleich, Probelauf und Bericht {#connectors-runs}

- Der Server prüft alle zehn Minuten, welche Konnektoren mit **Automatisch abgleichen** fällig sind, und führt sie aus. Ein Konnektor läuft nie zweimal gleichzeitig; verschiedene Konnektoren laufen unabhängig.
- Ein **Probelauf** liest die Quelle und berichtet, was ein Abgleich schreiben würde, ohne etwas zu ändern. **Jetzt abgleichen** führt einen Abgleich sofort aus, auch wenn der Zeitplan ausgeschaltet ist.
- Der Bericht jedes Laufs nennt die gelesenen Datensätze und Einträge, was neu, geändert, unverändert und zurückgezogen ist, einige Beispiele mit Link und die **Probleme des Laufs**, etwa Werte, die nicht zu einem Feld passen. Die letzten zehn Läufe bleiben bis zum nächsten Neustart des Servers sichtbar.
- Ein Eintrag, den die Quelle nicht mehr führt, erhält das Label «withdrawn»; er wird nicht gelöscht. Liefert die Quelle weit weniger Einträge, als der Raum enthält, zieht der Lauf nichts zurück, damit eine gestörte Quelle den Raum nicht leert.
- Die Seiten eines Konnektors werden bei jedem Lauf aus der Quelle neu geschrieben. Anmerkungen gehören deshalb in Kommentare; diese bleiben erhalten. Felder, die keinem Wert der Quelle zugeordnet sind, behalten, was Personen gesetzt haben.
- **Konnektor entfernen** löscht nur die Einstellungen; seine Einträge bleiben im Raum. Ein laufender Konnektor lässt sich nicht entfernen.

Ein Lauf, der nichts schreibt, nennt den Grund im Bericht, etwa wenn die Quelle Datensätze findet, aber keiner davon ein Format der Liste hat, oder wenn ein Herausgeber der Quelle unbekannt ist. Bei einem Fehlschlag steht die Meldung der Quelle in der Zusammenfassung des Laufs.

### Typ und Felder {#connectors-fields}

Jeder Eintrag der Quelle wird ein Eintrag des gewählten Typs. Der Typ braucht einen Text, und jedes Pflichtfeld muss einem Wert der Quelle zugeordnet sein. In der Tabelle unter **Was der Konnektor schreibt** wählt man für jedes Feld einen **Wert der Quelle** oder lässt es leer (—). Ein Wert, der nicht zum Feld passt, wird im Bericht gemeldet und ausgelassen. Hat der Konnektor Einträge geschrieben, lässt sich der Typ nicht mehr ändern.

### Offene Daten aus einem CKAN-Portal {#connectors-ckan}

Die Vorlage *opendata.swiss* liest ein CKAN-Portal. Jeder Datensatz mit mindestens einer Ressource in einem Format, das als Schnittstelle gilt, wird eine Seite, verlinkt mit dem Datensatz im Portal.

- **Formate, die als Schnittstelle gelten**: durch Komma getrennt; die Vorgabe ist API, WMS, WFS, WCS, WMTS und SPARQL. Downloads wie CSV gehören nicht dazu. **Formate der Quelle anzeigen** fragt das Portal nach seinen Formaten mit der Zahl der Datensätze; angekreuzte Formate werden in die Liste übernommen.
- **Nur diese Herausgeber (optional)**: die Kürzel der Herausgeber, wie sie in ihrer Adresse im Portal stehen, etwa `bundesamt-fur-statistik-bfs`, nicht ihr ausgeschriebener Name. Leer übernimmt alle.
- **Sprache der Seiten**: die Texte der Quelle in dieser Sprache, wo vorhanden.
- Unter **Quelle** stehen die **CKAN-API** und die **Adresse der Datensätze im Portal**; für ein anderes CKAN-Portal als opendata.swiss werden beide angepasst.

### Eine beliebige JSON-Quelle {#connectors-json}

Die Vorlage *JSON* liest eine Liste aus einer Schnittstelle, die mit JSON antwortet.

- **Adresse der Liste**: die Adresse, die die Liste liefert. Ist ein Token gesetzt, wird es als Bearer-Token mitgesendet.
- Die Pfade nennen Schlüssel und Listenpositionen, durch Punkte verbunden, etwa `result.items` oder `data.0.rows`. **Pfad zur Liste in der Antwort** leer bedeutet: Die Antwort selbst ist die Liste. **Pfad zur Kennung eines Eintrags** und **Pfad zum Titel eines Eintrags** sind Pflicht; Adresse und Text eines Eintrags sind optional.
- **Lesen einer langen Liste**: über die Adresse der nächsten Seite in der Antwort, über eine Seitenzahl oder über einen Offset in der Adresse. Der Konnektor hört immer bei einer Seite auf, die nichts Neues bringt, und nach 500 Seiten; nennt die Antwort die Anzahl aller Einträge nicht, auch bei einer leeren oder kürzeren Seite.
- **Nur Geändertes lesen (optional)**: Mit einem Parameter fragt jeder Lauf nur nach dem seit dem letzten Lauf Geänderten. Ein solcher Lauf zieht nichts zurück; das tut ein vollständiger Lauf, mindestens alle so vielen Tage oder mit **Jetzt vollständig abgleichen**.
- **Weitere Werte, je Zeile als Name = Pfad**, etwa `owner = contact.name`. Sie erscheinen als Tabelle auf jeder Seite und stehen in der Zuordnung der Felder zur Wahl.

### Aus einer API-Beschreibung (OpenAPI) {#connectors-openapi}

Die Vorlage *OpenAPI* ist eine JSON-Quelle, deren Einstellungen aus einer API-Beschreibung nach OpenAPI 3 oder Swagger 2.0 (JSON oder YAML) übernommen werden.

1. Die **Adresse der Beschreibung** eintragen und **Listen anzeigen** wählen.
2. Eine der angebotenen Listen wählen. Sie füllt Adresse, Pfade, Blättern und weitere Werte vor; Operationen, die sich nicht eignen, werden mit Begründung aufgeführt.
3. Die übernommenen Einstellungen prüfen, bei Bedarf anpassen und speichern.

Der Konnektor liest danach die API selbst, nicht mehr die Beschreibung. Alles Weitere gilt wie bei einer JSON-Quelle.

### Ein Ordner eines Git-Repositorys {#connectors-git}

Die Vorlage *Git* spiegelt einen Ordner oder eine Datei eines Repositorys als Baum von Seiten.

- **Adresse des Ordners oder der Datei**: so, wie der Host sie im Browser zeigt, mit Branch, Tag oder Commit, etwa `https://github.com/owner/repository/tree/main/docs`. Einem Branch wird gefolgt, ein Commit bleibt fest. Gelesen werden GitHub, GitLab, Bitbucket, Gitea und Forgejo, auch auf eigenen Servern.
- Jede Markdown-Datei wird eine Seite unter der Seite ihres Ordners; `README.md`, `index.md` oder `_index.md` ist der Text der Ordnerseite. Links zwischen den Dateien führen zu ihren Seiten, Bilder werden angehängt.
- Eine Seite wird nur neu geschrieben, wenn sich ihre Datei ändert; hat sich der Commit seit dem letzten Lauf nicht geändert, liest der Lauf nichts weiter. Hier bearbeiteter Text bleibt bis zur nächsten Änderung der Datei und steht danach in der Versionsgeschichte.
- Ohne Token werden nur öffentliche Repositories gelesen; ein Token erhöht zudem das Anfragelimit des Hosts. Die Vorlage gleicht stündlich ab.

### Markierungen eines Lesedienstes importieren {#connectors-highlights}

Die Vorlage *Readwise* liest die Markierungen eines Kontos über die Export-API des Dienstes; die Wirkung für Leserinnen und Leser beschreibt der Abschnitt *Markierungen importieren*.

- **Adresse des Dienstes**: die Adresse, unter der die Export-API antwortet; Vorgabe `https://readwise.io`.
- Das Token des Kontos setzt der Betrieb in der Variable, die die Seite des Konnektors nennt. Ohne Token liest der Konnektor nichts.
- **Vollständiger Lauf alle … Tage**: Ein gewöhnlicher Lauf liest nur Geändertes und bemerkt nicht, wenn ein Buch beim Dienst entfernt wurde; ein vollständiger Lauf kennzeichnet es als zurückgezogen. **Jetzt vollständig abgleichen** startet einen sofort.

### Import aus Atlassian Cloud {#connectors-atlassian}

Die Vorlage *Atlassian Cloud* übernimmt Bereiche und Projekte einer Atlassian-Cloud-Site wie der Import und hält sie aktuell. Sie hat keinen eigenen Raum, Typ oder Feldzuordnung: Jeder Bereich und jedes Projekt wird ein Raum mit demselben Schlüssel.

- **Adresse der Site**, **Zu übernehmende Bereiche (Schlüssel)** und **Zu übernehmende Projekte (Schlüssel)**, durch Komma getrennt.
- Konten werden von Hand zugeordnet, je Zeile Konto-ID und lokaler Benutzername, weil die Quelle E-Mail-Adressen verbirgt. Ein nicht zugeordnetes Konto wird ein Platzhalter, sodass eine Einschränkung nie mehr Personen zulässt als in der Quelle.
- Gruppen werden je Zeile einer lokalen Gruppe (`@name`) zugeordnet; Rollen in jedem übernommenen Raum je Zeile als `Benutzername=Rolle` oder `@Gruppe=Rolle` vergeben (viewer, editor, space-admin). Ein Lauf ergänzt Rollen nur, er senkt oder entzieht nie eine.
- Zugangsdaten: der Betrieb setzt `OT_CONNECTOR_<KENNUNG>_EMAIL` auf die E-Mail-Adresse eines Kontos und `OT_CONNECTOR_<KENNUNG>_TOKEN` auf dessen API-Token.
- Solange der Konnektor abgleicht, liest man die übernommenen Einträge nur, da jeder Lauf Änderungen überschreiben würde. **Umstellen** beendet den Abgleich: Die Einträge werden gewöhnliche Einträge, und der Zeitplan wird ausgeschaltet. Ein späterer Lauf würde sie wieder übernehmen.
- Alte Links funktionieren weiter, solange unter der Adresse der alten Site etwas antwortet: Der Betrieb lässt sie auf einen Webserver zeigen, der Links mit einer Seiten-ID an `/go/confluence/<Host>/<Seiten-ID>` weitergibt (die Regeln stehen im Leitfaden zu den Konnektoren). Wer einem solchen Link folgt, kommt zur übernommenen Seite, nötigenfalls nach der Anmeldung, sofern er sie lesen darf; sonst sagt die Seite **Ein alter Link**, dass er hier zu nichts führt, und bietet die Suche an. Ob es eine Seite gibt, die man nicht lesen darf, verrät sie nie.

## Tastenkürzel

| Tasten | Aktion |
| --- | --- |
| Ctrl+B, Ctrl+I, Ctrl+U | Fett, kursiv, unterstreichen |
| Ctrl+Shift+X, Ctrl+Shift+H | Durchstreichen, hervorheben |
| Ctrl+Shift+L, E, R, J | Linksbündig, zentriert, rechtsbündig, Blocksatz |
| Ctrl+K | Link einfügen oder bearbeiten; ausserhalb eines Texts die Befehlspalette öffnen |
| Ctrl+Shift+P | Befehlspalette öffnen |
| Alt+Shift+D | Tagesnotiz von heute öffnen |
| Shift+Klick | Verlinkten Eintrag neben dem aktuellen öffnen; Esc schliesst ihn |
| @ | Person oder Eintrag erwähnen |
| / | In einem Text: Blockarten und Einfügen (Slash-Befehle) |
| Alt+Shift+N | Eintrag erstellen: die Palette zum Erstellen; `Typ: Titel` erstellt sofort |
| Ctrl+Z, Ctrl+Y | Rückgängig, wiederholen |
| Ctrl+Shift+V | Als reinen Text einfügen |
| Ctrl+Enter | Abfrage ausführen |
| Ctrl+Shift+F, F11 | Lesemodus; Esc beendet ihn |
| Shift+Pfeil | Kalendereintrag verschieben |

Auf einem Mac verwendet man Cmd statt Ctrl.

## Hilfe erhalten

Fehlt eine hier beschriebene Funktion, ist sie möglicherweise auf dem Server ausgeschaltet oder die eigene Rolle erlaubt sie nicht; in diesem Fall wendet man sich an die Raumadministration oder an die Administration der Installation. Die Startseite zeigt die verwendete Version von Orbithek.

Ein «?» neben einer Überschrift öffnet dieses Handbuch beim Kapitel über diese Stelle.
