import SwiftUI
import LedgerKit
import Inject

@main
struct LedgerApp: App {
    var body: some Scene {
        WindowGroup {
            RootView()
        }
    }
}

struct RootView: View {
    @ObserveInjection private var inject

    var body: some View {
        Text("Ledger \(LedgerKit.version)")
            .enableInjection()
    }
}
