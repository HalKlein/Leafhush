# Changelog

## 0.1.3

- Replace 81 individual screen-pixel reads per sample with one reusable bitmap capture.
- Coalesce magnifier previews, redraw only the picker and avoid repeated show / monitor enumeration.
- Handle Escape as a queued system hotkey during picking, including quick presses while sampling.
- Discard stale previews and completions when canceling or reopening the picker.
- Keep the magnifier away from sampled pixels at screen edges and respect mixed-DPI displays.
- Add native cancellation, pixel-format, resource-cleanup and preview-queue regression checks.

## 0.1.2

- Reserve space between settings controls and overlay scrollbars across all settings tabs.
- Keep slider handles inside the scroll viewport and add breathing room at the bottom.
- Allow release builds in a separate output directory while an older app is running.

## 0.1.1

- Fix the conflict between reading-strip dragging and double-click hiding.
- Track dragging in screen coordinates and save the position on release.
- Add regression coverage for dragging, position locking, double clicks and canceled gestures.

## 0.1.0

- First Go rewrite using MyGo native UI and Lobe MyGo.
- TXT / EPUB library, recursive batch import and duplicate detection.
- Floating reader, per-book progress, automatic reading and global shortcuts.
- Passage search, metadata and cover editing, original file location.
- Eight interface languages, light / dark appearance and optional GitHub release checks.
