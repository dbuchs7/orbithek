# ADR-0294: Pictures are edited in the browser and saved as new versions

- **Status:** Accepted
- **Implementation:** Landed
- **Date:** 2026-12-03
- **Deciders:** Requested on 2026-12-03 by a contributor who asked that pictures can be cut, turned, mirrored and their colours changed in the album; accepted on 2026-12-03 at their request, as recorded; it landed with dbuchs7/orbithek#500. The open questions below were not settled with the acceptance.
- **Open question:** whether the editor should also straighten a picture by a few degrees, apply filters of a look, or draw on it; whether an edit should be offered for several chosen pictures at once; whether faces should be moved with a cut instead of being searched again; whether a picture larger than 16 megapixels should be saved whole where the browser can draw it.
- **Question checked:** 2026-12

## Context and problem statement

The album turns a picture by quarter turns without changing its file (ADR-0231), but cannot cut it, mirror it or change its colours.
People cut a photo to what matters, mirror a selfie, brighten a dark picture.
Today they download the picture, edit it in another program and upload it again, losing its photo data (time, place, camera), its place in the stack of versions (ADR-0103) and, when they forget it, the original.

The question: where is a picture edited, what becomes of the picture as it was, and what does the edited one know about itself?

## Decision drivers

- The file a person uploaded must not be lost: ADR-0103 keeps the versions of a file as one stack, and ADR-0198 and ADR-0231 never change a stored file.
- The product is one binary in pure Go (ADR-0009, ADR-0024); the standard library decodes JPEG and PNG but encodes no WebP.
- An edited picture should still sort by when it was taken and show where (ADR-0177), and a place its uploader keeps to themselves must not reach anyone else (ADR-0178).
- Whoever may change a picture may already replace it with a new version; editing gives no new right.

## Considered options

1. Edit in the browser and upload the result as a new version of the picture's stack; the server takes the photo data of the version edited.
2. Edit in the browser and send the server a recipe of the edit (cut, turn, mirror, colours), which it applies when it gives the picture out, the stored file unchanged, as a turn by hand is (ADR-0231).
3. Edit on the server: the browser sends the recipe, the server draws a new file and stores it as a new version.

## Decision outcome

Chosen option: **1, edited in the browser, saved as a new version**, because the browser draws every format it shows, the original stays as the older version, and the server learns nothing new but one flag.

- **In the browser.** The viewer offers **Edit…** to whoever may change a JPEG, PNG or WebP picture of an item, neither a drawing (edited in the drawing editor, ADR-0053), a video, a GIF (which may move) nor an entry of a file share (whose master is the share, ADR-0197). The editor (`assets/photoedit.js`, its parts without a browser in `assets/photoeditparts.js`, tested in Node) draws the picture from the file as given to the editor, which carries a turn by hand, so it stands as the album shows it. It cuts freely or in the proportions of the original, 1:1, 4:3, 3:2 or 16:9, by dragging the frame or its corners or with the arrow keys; turns by quarter turns; mirrors across and up and down; and changes brightness, contrast and saturation by its own pixel code, since not every browser's canvas applies filters. It saves in the picture's format, a browser that writes no WebP giving PNG under the matching name, and at most 16 megapixels, the most the browsers of phones draw.
- **A new version.** The result is uploaded as a new version of the version edited (`sourceItem`, `sourceAttachment`) with `edit=1`. The server refuses it unless it is a JPEG, PNG or WebP and a new version of such a picture of the same item (`checkEdit`); the right to change the item is checked as for every upload. The picture as it was stays as the older version, under the stack's rules for older versions (ADR-0104).
- **Its photo data.** The browser writes no EXIF. `Attachment.Edited`, never persisted, makes `Session.AddAttachment` take the photo data of the version edited **as the editor sees it** (`seenBy`) instead of the rules for copies: its time, place, camera and exposure, the size of the new file, no turn (the browser drew it upright) and no faces (a cut moves them). A time and a place it had are kept as set by hand (`TakenManual`, `PlaceManual`), so every file given out carries the time (ADR-0198) and the file's own place, which it has none of, is not given out (ADR-0181). A place its uploader keeps to themselves therefore stays private when the uploader edits, and is not taken over when anyone else does, who never saw it. No event, no field of the event log and no codec version is added: what is recorded is an ordinary new version with photo data.
- Not offered over MCP: an agent edits no pictures by hand.

### Consequences

- **Positive:** pictures are cut, mirrored and brightened where they are; the original is never lost; the edited version keeps its date and place on the timeline and map; the server stays pure Go and gains one flag.
- **Negative / trade-offs accepted:** the edited file is a new encoding: a JPEG loses a little each time it is saved again. The edit is drawn from the file as given to the editor: a place kept from them is not in it, and a version edited by someone other than the uploader loses that place. Faces are searched again. A picture larger than 16 megapixels is saved smaller. The facts of the edited version say its time was set by hand.
- **Follow-ups / risks to watch:** a version edited on a phone may be scaled down where a desktop would not need to be; should that bother, the limit can follow what the browser reports it can draw.

## Pros and cons of the options

### Option 1: in the browser, saved as a new version

Strongest form: the browser already decodes every format the album shows and draws pictures for exports and slides (ADR-0173, ADR-0186); a new version is the model's existing way to change a file without losing it.

- Good: no new server code for images; the original stays; works for every format the browser writes.
- Bad: a new encoding each time; the browser's limits on canvas size; photo data must be carried by the server.

### Option 2: a recipe applied when the picture is given out

Strongest form: the stored file never changes, as ADR-0198 and ADR-0231 hold; an edit is undone by removing its recipe; nothing is encoded twice until a file is given out, and every edit could be changed later.

- Good: lossless until given out; edits stay changeable; one file per picture.
- Bad: every thumbnail, download, archive, copy, export and presentation must apply the recipe, in pure Go, which encodes no WebP and would need colour, cut and mirror code of its own on every path that gives out a file; duplicates, fingerprints and faces would have to follow a recipe too. The gain over a new version, which keeps the original anyway, is small for that cost.

### Option 3: drawn on the server

Strongest form: one implementation, independent of the browser's limits, with the original's full resolution and its EXIF copied by the server.

- Good: no canvas limit; the server could keep the file's own EXIF.
- Bad: decoding and encoding large pictures on the server costs memory and time the budgets would have to bound (ADR-0015); no WebP encoder in the standard library; the preview in the browser must draw the same edit anyway, so the colour and cut code exists twice and must agree.

## Links

- adds to ADR-0103, ADR-0177
- relates to ADR-0178, ADR-0181, ADR-0198, ADR-0231
