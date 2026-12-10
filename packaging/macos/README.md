# macOS field-service installer

This optional wrapper leaves PaperCut's print queue code unchanged. The native
AppKit application owns one local server process. It handles the macOS Quit
request, asks that child to stop, and does not wait for active browser clients.
The installer does not start the server, edit queues, or install a login agent.

Run `bash packaging/macos/build.sh` from a checkout with macOS Xcode Command
Line Tools. The output is an unsigned test installer, not for customer rollout.

## Acceptance test on a Mac

1. Quit the previous test application and check that no other CUPS Web UI instance is running.
2. Install the 1.0.1 package from USB. Open CUPS Web UI from Applications.
3. Confirm the browser opens and shows queues. Don't change customer queues.
4. With the browser still open, select CUPS Web UI in the Dock, then choose Quit
   from its application menu. Confirm the browser no longer reaches port 6310.
5. Reopen the app and leave its browser open. Use Apple menu > Restart. The Mac
   must restart without a Force Quit prompt. Confirm the web UI doesn't auto-start
   and any previously saved queue defaults are still present.
6. Repeat on supported Intel and Apple Silicon test systems before deployment.
   Sign and notarize the installer for customer use.
