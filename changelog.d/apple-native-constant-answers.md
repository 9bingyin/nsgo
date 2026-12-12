### Changed

- Answer `isFlipped`, `acceptsFirstMouse:`, `mouseDownCanMoveWindow` and a container's `clipsToBounds` from native functions on macOS instead of Go callbacks. AppKit asks `isFlipped` of every view each time it converts a point or lays a view out, and resizing a window of a few hundred views spent about half its main thread in purego's reflection answering it.
