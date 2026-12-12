### Fixed

- Decode images in the color space of their window's screen on macOS, off the main thread, so Core Animation no longer converts each one on the main thread as it commits: a grid of 120 thumbnails commits in under a millisecond instead of 13 to 30 ms.
