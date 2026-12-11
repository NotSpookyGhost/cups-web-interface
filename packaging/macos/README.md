# macOS field-service installer

The 1.0.3 installer embeds the tabbed Queue Defaults editor. It preserves the
existing CUPS settings API and uses the C launcher from 1.0.2. The native
AppKit application owns one local server process. It handles the macOS Quit
request, asks that child to stop, and does not wait for active browser clients.
The installer does not start the server, edit queues, or install a login agent.

Run `bash packaging/macos/build.sh` from a checkout with macOS Xcode Command
Line Tools, Node 24/npm and the Go version in go.mod. The output is an unsigned test installer, not for customer rollout.

## Acceptance test on a Mac

1. Quit the previous test application and check that no other CUPS Web UI instance is running.
2. Install the 1.0.3 package from USB. Open CUPS Web UI from Applications.
3. Confirm the browser opens and shows queues. Don't change customer queues.
4. With the browser still open, select CUPS Web UI in the Dock, then choose Quit
   from its application menu. Confirm the browser no longer reaches port 6310.
5. Reopen the app and leave its browser open. Use Apple menu > Restart. The Mac
   must restart without a Force Quit prompt. Confirm the web UI doesn't auto-start
   and any previously saved queue defaults are still present.
6. Repeat on supported Intel and Apple Silicon test systems before deployment.
   Sign and notarize the installer for customer use.

## Queue Defaults test on a spare queue

1. Choose **More options > Default Options**. Check the right queue is shown.
2. Change a paper default in Quick Setup, switch tabs, then select **Cancel**.
   Reopen Default Options and confirm the original value is still saved.
3. Change one supported default and select **Save Defaults**. The page returns
   to the list only when the value reads back correctly. Reopen and verify it.
4. Restore the original value using the same screen.

Run `cd web && node --test tests/queueDefaults.test.mjs` for option grouping,
search and changed-value tests.
