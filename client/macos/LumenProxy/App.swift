import SwiftUI

@main
struct LumenMacApp: App {
    @StateObject private var manager = ProxyManager()

    var body: some Scene {
        MenuBarExtra("Lumen", systemImage: manager.isRunning ? "bolt.circle.fill" : "bolt.slash.circle") {
            MacContentView()
                .environmentObject(manager)
                .frame(width: 320, height: 400)
        }
        .menuBarExtraStyle(.window)
    }
}
