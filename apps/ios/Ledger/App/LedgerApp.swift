import SwiftUI
import LedgerKit

@main
struct LedgerApp: App {
    var body: some Scene {
        WindowGroup {
            Text("Ledger \(LedgerKit.version)")
        }
    }
}
