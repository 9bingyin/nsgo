### Changed

- Read the app's name from its bundle's `InfoPlist.strings` once per language on macOS, instead of once for each title of the menu bar as it is built: a menu bar of about a hundred items spent 3 ms of the main thread on those reads every time an app set its menu.
