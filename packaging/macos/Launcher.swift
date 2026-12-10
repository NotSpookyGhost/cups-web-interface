import AppKit
import Foundation

@MainActor
final class Launcher: NSObject, NSApplicationDelegate {
    private var server: Process?
    private var timer: Timer?
    private var quitting = false
    private let url = URL(string: "http://127.0.0.1:6310")!

    func applicationDidFinishLaunching(_ notification: Notification) {
        let menu = NSMenu()
        let entry = NSMenuItem()
        let appMenu = NSMenu()
        appMenu.addItem(withTitle: "Open Web UI", action: #selector(openWebUI), keyEquivalent: "o").target = self
        appMenu.addItem(.separator())
        appMenu.addItem(withTitle: "Quit CUPS Web UI", action: #selector(NSApplication.terminate(_:)), keyEquivalent: "q").target = NSApp
        entry.submenu = appMenu
        menu.addItem(entry)
        NSApp.mainMenu = menu

        guard let binary = Bundle.main.url(forAuxiliaryExecutable: "cups-webui") else {
            fail("The bundled PaperCut executable is missing.")
            return
        }
        let child = Process()
        child.executableURL = binary
        child.arguments = CommandLine.arguments.contains("--mock") ? ["-mock", "-open"] : ["-open"]
        // The upstream program prints the session URL; do not log its token.
        child.standardOutput = FileHandle.nullDevice
        child.standardError = FileHandle.nullDevice
        do {
            try child.run()
            server = child
        } catch {
            fail("The bundled PaperCut executable couldn't start. " + error.localizedDescription)
            return
        }
        timer = Timer(timeInterval: 0.5, target: self, selector: #selector(checkServer), userInfo: nil, repeats: true)
        if let timer { RunLoop.main.add(timer, forMode: .common) }
    }

    @objc private func checkServer() {
        guard !quitting, let server, !server.isRunning else { return }
        fail("The local web server stopped. If another copy is running on port 6310, quit it and try again.")
    }

    @objc private func openWebUI() {
        guard server?.isRunning == true else { return }
        NSWorkspace.shared.open(url)
    }

    func applicationShouldHandleReopen(_ sender: NSApplication, hasVisibleWindows flag: Bool) -> Bool {
        openWebUI()
        return false
    }

    func applicationShouldTerminate(_ sender: NSApplication) -> NSApplication.TerminateReply {
        // Never hold up logout/restart waiting on HTTP clients to disconnect.
        // The upstream server closes its listener on SIGTERM and drains briefly.
        quitting = true
        timer?.invalidate()
        if let server, server.isRunning { server.terminate() }
        return .terminateNow
    }

    private func fail(_ message: String) {
        timer?.invalidate()
        let alert = NSAlert()
        alert.messageText = "CUPS Web UI could not run"
        alert.informativeText = message
        alert.runModal()
        NSApp.terminate(nil)
    }
}

let app = NSApplication.shared
app.setActivationPolicy(.regular)
let launcher = Launcher()
app.delegate = launcher
withExtendedLifetime(launcher) { app.run() }
