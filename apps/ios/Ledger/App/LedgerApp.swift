import LedgerKit
import SwiftUI

@main
struct LedgerApp: App {
    @State private var model = AppModel()

    var body: some Scene {
        WindowGroup {
            RootView()
                .environment(model)
                .preferredColorScheme(.dark)
                .task {
                    #if DEBUG
                        if ProcessInfo.processInfo.arguments.contains("--demo") {
                            model.seedDemo()
                            return
                        }
                    #endif
                    await model.start()
                }
        }
    }
}
