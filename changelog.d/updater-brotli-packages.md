### Added

- Release manifests list update packages compressed with Brotli (`encoding: br`, a `.br` URL, and the compressed file's `encoded_size` and `encoded_sha256` beside the decoded package's size and digest): `nsgo sign updates` and `nsgo sign feed` describe and check them, and the updater downloads and verifies the compressed file, then decodes it, bounded by the package's size, and verifies the package before installing it
