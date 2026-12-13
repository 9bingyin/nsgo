### Added

- `Input.CompositionBox` tells the platform where a field that draws over itself shows what an input method composes; Windows answers the input method's queries for the composition's place with that box, so its candidate and composition windows stay put as the composition changes (#4465 by @fanlusky).

### Fixed

- Keep an input method's candidate window still while `base/terminal` composes on Windows: the input method placed it under the composition as the view's hidden one-point input laid it out, after the text the input keeps, so the window sat past the cursor and moved with each key as the input scrolled; the scrolling also had the input method ask for the composition's place each frame, which kept some from committing on Space. The input is now wide enough never to scroll, lets the pointer through to the grid, and answers the input method with the cursor's cell, as Windows Terminal does (#4465 by @fanlusky).
