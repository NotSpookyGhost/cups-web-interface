# macOS on-demand field-test installer

Use the committed [1.0.2 installer](../../CUPS-Web-UI-1.0.2-Restart-Test-Unsigned.pkg) for the no-Terminal workflow in the repository README. It installs the app in Applications; the installer itself can be carried on a USB drive.

- Package identifier: `app.bytedev.cups-webui.field-test`
- Install target: `/Applications/CUPS Web UI.app`
- Package version: 1.0.2 (unsigned and unnotarized)
- SHA-256: `53731845635067bf2715b9dbfe7880f36d100b60458922604c977eda666f2056`
- Included server: upstream [commit 0cb42ce](https://github.com/PaperCutSoftware/cups-web-interface/commit/0cb42ce5580216c5dd3a53980e8565936a7d6dc2), binary SHA-256 `4ca7104596c154ce83e7e23f3b7b3dca8fcea6b9cc22ce834db9783b146cfd84`
- Included launcher: [Launcher.c](Launcher.c), cross-compiled for Intel and Apple Silicon; universal launcher SHA-256 `0a5f63ac3c13428e3b840a87781cc0f758f682f72fe1ca7330cfcca1b8efe088`

The AppKit launcher starts the bundled server as a child when opened, then signals that child to stop on app Quit or during macOS shutdown/restart. It does not wait for browser clients. The tested package has no installer scripts or LaunchAgent. Saved defaults belong to the CUPS queue, not to its editor.

Harley confirmed that the Mac restart succeeded while version 1.0.2 was running. That does not replace validation on additional supported Macs or Developer ID signing and notarization for wider rollout. The older `build.sh` and `Launcher.swift` files on this branch build an earlier 1.0.1 draft and do **not** reproduce this package.
