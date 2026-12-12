### Fixed

- Decode an image again one size at a time while its view grows or shrinks on Apple platforms, instead of starting a decode every frame a zoom passes the next size, which ran many full-size decodes at once and showed none until the zoom stopped.
