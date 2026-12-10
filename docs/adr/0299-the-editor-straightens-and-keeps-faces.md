# ADR-0299: The picture editor straightens, offers looks, keeps faces and saves large pictures whole

- **Status:** Accepted
- **Implementation:** Partial
- **Date:** 2026-12-10
- **Deciders:** Requested on 2026-12-10 by a contributor who asked that the open questions of the album's records be settled; for ADR-0294 they chose straightening, looks, faces that move with a cut, and large pictures saved whole where the browser can draw them. Drafted for the maintainer's decision. Accepted on 2026-12-10 at the requester's request, together with every other record still proposed then.
## Context and problem statement

ADR-0294 edits a picture in the browser and saves it as a new version.
It left open whether the editor should also straighten by degrees, apply looks or draw on a picture; whether an edit should be offered for several pictures at once; whether faces should move with a cut instead of being searched again; and whether a picture larger than 16 megapixels should be saved whole where the browser can draw it.
Every edited version so far lost its named faces and, above 16 megapixels, its resolution, even on a desktop that could draw it.

## Decision drivers

- The decisions of ADR-0294 stand: drawn in the browser, saved as a new version, photo data taken over by the server as the editor sees it.
- A name given to a face is work a person did; it should not be lost to a cut.
- No new server code for images (ADR-0009); nothing new is recorded.

## Considered options

1. Straighten, looks, faces and size in the browser, as listed below; neither drawing nor editing several pictures at once.
2. Faces moved by the server from the edit's recipe.
3. Also editing several pictures at once with one recipe.

## Decision outcome

Chosen option: **1, in the browser**, because every part works with what the editor already draws, and the server needs nothing new.

- **Straighten.** A slider turns the picture by up to 45 degrees either way, by half degrees, about its centre, after its quarter turns and mirrors (`straightenMatrix`, `editMatrix`). The frame of the cut then stays within the largest box of the picture's proportions that the turned picture covers wholly (`straightenBounds`), so a straightened picture has no empty corners; thirds are drawn while straightening. A mirror turns the angle the other way, so a line set level stays level.
- **Looks.** Warmth joins brightness, contrast and saturation (red lifted and blue lowered, or the other way), and a tone, sepia. A look — Warm, Cool, Vivid, Faded, Black and white, Sepia — is a set of these values; moving a slider afterwards leaves the look. The editor's own pixel code applies them all, as before.
- **Faces move.** The faces found on the version edited are carried through the turn, mirror, straightening and cut (`moveFaces`) and set on the new version with their names (`PUT …/faces`, ADR-0194); a face of which less than half lies within the cut is left; what was computed to recognise a face is not carried, since its pixels changed, so where recognition is on the moved faces are searched again (ADR-0199). Setting them is done after the upload; should it fail, the new version stands without faces, as in ADR-0294.
- **Large pictures.** Above 16 megapixels the editor asks the browser whether it draws a canvas of the cut's full size (it draws a pixel in its far corner and reads it back); where it does, the picture is saved whole, else at 16 megapixels, and the editor says which.
- **Not done, decided:** drawing on a picture stays with the drawing editor (ADR-0053), which draws over any picture placed in a drawing; editing several pictures at once is not offered, since a cut and a straightening belong to each picture's content, while the quarter turns of chosen pictures (ADR-0231) already cover the edit that is the same for all.

### Consequences

- **Positive:** tilted horizons are levelled without empty corners; a few looks cover what people mostly want; named faces survive an edit; desktops keep full resolution.
- **Negative / trade-offs accepted:** a straightened picture loses its corners to the cut; a face's box is the box around its turned corners, a little larger than the face; recognition must search moved faces again; a phone still saves at most 16 megapixels.
- **Follow-ups / risks to watch:** a look that should be one's own default, or looks shared in a room, are not offered.

## Pros and cons of the options

### Option 1: in the browser

Strongest form: the editor already holds every transform and the faces it shows; carrying the faces is the same geometry as drawing the picture.

- Good: no server change; one place for the geometry, tested in Node.
- Bad: a second request to set the faces; a failure there loses them as before.

### Option 2: faces moved by the server

Strongest form: one request, and the server keeps the faces even when the browser fails after the upload.

- Good: atomic with the upload.
- Bad: the server would need the edit's recipe and the same geometry in Go, kept equal to the browser's; ADR-0294 decided against recipes on the server.

### Option 3: several pictures at once

Strongest form: a look applied to a whole series of photos of one evening saves many clicks.

- Good: fast for series.
- Bad: cuts and straightening differ per picture; a look alone would make many new versions in one go, each a new encoding, which is easier to regret than to want.

## Links

- adds to ADR-0294
- relates to ADR-0053, ADR-0194, ADR-0199, ADR-0231
