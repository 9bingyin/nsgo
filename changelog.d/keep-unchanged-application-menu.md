### Changed

- Leave the application menu out of a commit when the platform already shows the same items, so an app that sets its menu again from an effect, for a change the menu doesn't show, no longer has macOS rebuild its whole menu bar: each rebuild took 4 to 7 ms of the main thread, on every step to the next photo of a photo viewer whose menu reads the current photo.
